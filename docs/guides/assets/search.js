// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Search over the guides as you type. The same scoring as guides.go (Score), so typing gives the same results as
// pressing Enter, which asks the server (on the dashboard) or works without this script at all.
//
// The page has a form.help-search with data-index (the URL of the index JSON), data-none and data-count (words
// with {q} and {n}), an input, a list #help-results and the sections #help-sections, which hide while a search
// shows results.
(function () {
  'use strict';
  // Words people type for the same thing, in English, Hindi and Hinglish, and words that carry no meaning in a
  // search ("kaise", "how"). guides.go reads this same JSON (between the two marker comments), so the dashboard's
  // server search and this script agree.
  /* search-words */
  var WORDS = {
    "same": [
      ["pin", "पिन", "passcode"],
      ["forgot", "forgotten", "forget", "bhool", "bhul", "bhula", "bhule", "भूल", "भूले", "याद"],
      ["wifi", "wi", "वाईफ़ाई", "वाईफाई", "वाई", "internet", "इंटरनेट", "net", "नेट"],
      ["book", "kitab", "kitaab", "kitabe", "kitaabe", "kitabein", "किताब", "किताबें", "पुस्तक", "ncert"],
      ["time", "samay", "waqt", "समय", "limit", "सीमा", "hours", "घंटे", "minute", "मिनट"],
      ["screen", "स्क्रीन", "display"],
      ["black", "kala", "kaala", "kali", "kaali", "काली", "काला", "blank", "dark"],
      ["sound", "awaz", "awaaz", "आवाज़", "आवाज", "volume", "speaker", "headphones"],
      ["update", "अपडेट", "version", "वर्शन"],
      ["exam", "pariksha", "pariksa", "pareeksha", "परीक्षा"],
      ["phone", "mobile", "फ़ोन", "फोन"],
      ["hub", "class", "classroom", "कक्षा"],
      ["install", "इंस्टॉल", "app", "ऐप", "download"],
      ["child", "children", "bachcha", "bacha", "bachche", "bache", "बच्चा", "बच्चे", "बच्चों", "kid", "profile", "प्रोफ़ाइल"],
      ["link", "jod", "jodna", "jodo", "जोड़ें", "जोड़ना", "जोड़", "connect", "pair", "pairing"],
      ["block", "blocked", "rok", "roko", "रोक", "ब्लॉक", "site", "website", "साइट"],
      ["usb", "pendrive", "पेनड्राइव"],
      ["recovery", "reset", "रिकवरी", "रीसेट", "wipe", "erase", "मिटाएँ"],
      ["help", "madad", "मदद", "helpline", "हेल्पलाइन"],
      ["feedback", "shikayat", "शिकायत", "फ़ीडबैक", "complaint"],
      ["off", "band", "बंद", "shutdown", "shut"],
      ["keyboard", "कीबोर्ड", "typing", "टाइपिंग"],
      ["language", "bhasha", "भाषा", "hindi", "हिंदी", "हिन्दी"],
      ["slow", "dheema", "dheere", "hang", "stuck", "atak", "अटक", "धीमा"],
      ["teacher", "टीचर", "शिक्षक", "sir", "madam"],
      ["parent", "माता", "पिता", "mummy", "papa"]
    ],
    "skip": ["kaise", "kya", "kyu", "kyun", "hai", "hain", "ho", "gaya", "gayi", "gaye", "mera", "meri", "mere", "ka", "ki",
      "ke", "ko", "se", "me", "mein", "nahi", "nahin", "raha", "rahi", "rahe", "kare", "karein", "karen", "karna", "karu",
      "chal", "chalta", "the", "a", "an", "how", "do", "does", "i", "my", "to", "is", "of", "in", "what", "why", "can",
      "कैसे", "क्या", "है", "हैं", "मेरा", "मेरी", "मेरे", "का", "की", "के", "को", "से", "में", "नहीं", "गया", "गई", "रहा", "रही"]
  };
  /* end search-words */
  var word = /[\p{L}\p{M}\p{N}]+/gu;
  var hyph = /[\p{L}\p{M}\p{N}]+(?:-[\p{L}\p{M}\p{N}]+)+/gu;
  function tokens(s) { return (String(s).toLowerCase().match(word)) || []; }
  // A guide's words, plus each hyphenated word joined up, so "wifi" finds "Wi-Fi" (as docTokens in guides.go).
  function docTokens(s) {
    var out = tokens(s), m = String(s).toLowerCase().match(hyph) || [];
    for (var i = 0; i < m.length; i++) out.push(m[i].replace(/-/g, ''));
    return out;
  }
  function count(words, prefix) {
    var n = 0;
    for (var i = 0; i < words.length; i++) if (words[i].indexOf(prefix) === 0) n++;
    return n;
  }
  // Typos: a word of 4 letters or more may be one letter off (two from 7), against a guide word or its start.
  function near(a, b) {
    a = Array.from(a); b = Array.from(b);
    if (a.length < 4) return false;
    var max = a.length >= 7 ? 2 : 1;
    var cut = b.slice(0, a.length);
    return dist(a, b) <= max || (b.length > a.length && dist(a, cut) <= max);
  }
  // Edit distance with swapped neighbours counting as one (optimal string alignment), as osa in guides.go.
  function dist(a, b) {
    var d = [], i, j;
    for (i = 0; i <= a.length; i++) { d.push([i]); for (j = 1; j <= b.length; j++) d[i].push(i ? 0 : j); }
    for (i = 1; i <= a.length; i++) {
      for (j = 1; j <= b.length; j++) {
        var c = a[i - 1] === b[j - 1] ? 0 : 1;
        d[i][j] = Math.min(d[i - 1][j] + 1, d[i][j - 1] + 1, d[i - 1][j - 1] + c);
        if (i > 1 && j > 1 && a[i - 1] === b[j - 2] && a[i - 2] === b[j - 1]) d[i][j] = Math.min(d[i][j], d[i - 2][j - 2] + 1);
      }
    }
    return d[a.length][b.length];
  }
  function countNear(words, w) {
    var n = 0;
    for (var i = 0; i < words.length; i++) if (near(w, words[i])) n++;
    return n;
  }
  // query turns what was typed into words, each with the words that mean the same (as Query in guides.go).
  function query(raw) {
    var all = tokens(raw), kept = all.filter(function (w) { return WORDS.skip.indexOf(w) < 0; });
    if (!kept.length) kept = all;
    return kept.map(function (w) {
      var alts = [w];
      WORDS.same.forEach(function (g) {
        if (g.indexOf(w) >= 0) g.forEach(function (x) { if (alts.indexOf(x) < 0) alts.push(x); });
      });
      return alts;
    });
  }
  function wordScore(e, alts) {
    var s = 0, i;
    for (i = 0; i < alts.length && !s; i++) s = 6 * count(e._t, alts[i]) + 3 * count(e._s, alts[i]) + Math.min(count(e._b, alts[i]), 4);
    if (s) return 2 * s;
    s = 6 * countNear(e._t, alts[0]) + 3 * countNear(e._s, alts[0]) + Math.min(countNear(e._b, alts[0]), 4);
    return s; // a near match counts half
  }
  // score: every word must match. A search where no guide has every word falls back to the guides with the most.
  function score(e, q, some) {
    if (!e._t) { e._t = docTokens(e.title); e._s = docTokens(e.summary); e._b = docTokens(e.text); }
    var total = 0, found = 0;
    for (var i = 0; i < q.length; i++) {
      var s = wordScore(e, q[i]);
      if (s) { found++; total += s; } else if (!some) return 0;
    }
    return found ? found * 10000 + total : 0;
  }

  function start() {
    var form = document.querySelector('form.help-search');
    if (!form) return;
    var input = form.querySelector('input[type="search"]');
    var results = document.getElementById('help-results');
    var sections = document.getElementById('help-sections');
    var status = document.getElementById('help-status');
    var index = null;
    var timer = 0;

    function el(tag, cls, text) {
      var e = document.createElement(tag);
      if (cls) e.className = cls;
      if (text != null) e.textContent = text;
      return e;
    }
    function render() {
      var raw = input.value.trim();
      var q = query(raw);
      if (!q.length) {
        results.hidden = true;
        results.textContent = '';
        if (sections) sections.hidden = false;
        status.textContent = '';
        return;
      }
      var hits = [];
      for (var pass = 0; pass < 2 && !hits.length; pass++) {
        for (var i = 0; i < index.length; i++) {
          var s = score(index[i], q, pass === 1);
          if (s) hits.push({ e: index[i], s: s, i: i });
        }
        if (q.length < 2) break;
      }
      hits.sort(function (a, b) { return b.s - a.s || a.i - b.i; });
      results.textContent = '';
      if (!hits.length) {
        var li = el('li', 'help-none');
        li.appendChild(el('p', 'help-none-title', form.dataset.none.replace('{q}', raw)));
        li.appendChild(el('p', 'help-none-hint', form.dataset.hint));
        results.appendChild(li);
      }
      for (var j = 0; j < hits.length && j < 20; j++) {
        var e = hits[j].e;
        var row = el('li', 'help-row');
        var a = el('a', 'help-link');
        a.href = e.url;
        var main = el('span', 'help-main');
        var title = el('span', 'help-title', e.title);
        if (e.status !== 'ready') title.appendChild(el('span', 'help-badge help-badge-' + e.status, form.dataset['status' + e.status[0].toUpperCase() + e.status.slice(1)]));
        main.appendChild(title);
        main.appendChild(el('span', 'help-summary', e.summary));
        a.appendChild(main);
        a.appendChild(el('span', 'help-where', e.label));
        row.appendChild(a);
        results.appendChild(row);
      }
      results.hidden = false;
      // With nothing found the sections stay, so the hint's "look through the sections below" is true.
      if (sections) sections.hidden = hits.length > 0;
      status.textContent = hits.length === 1 ? form.dataset.count1 : hits.length ? form.dataset.count.replace('{n}', hits.length) : '';
    }
    function load() {
      if (index) return Promise.resolve();
      return fetch(form.dataset.index, { credentials: 'same-origin' })
        .then(function (r) { if (!r.ok) throw new Error(r.status); return r.json(); })
        .then(function (j) { index = j; });
    }
    input.addEventListener('input', function () {
      clearTimeout(timer);
      timer = setTimeout(function () { load().then(render, function () {}); }, 80);
    });
    form.addEventListener('submit', function (ev) {
      if (!index) return; // let the page do it
      ev.preventDefault();
      render();
    });
    if (input.value.trim()) load().then(render, function () {});
    document.addEventListener('keydown', function (ev) {
      if (ev.key === '/' && document.activeElement !== input && !/^(INPUT|TEXTAREA|SELECT)$/.test(document.activeElement.tagName)) {
        ev.preventDefault();
        input.focus();
      }
    });
  }
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', start); else start();
})();
