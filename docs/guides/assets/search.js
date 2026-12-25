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
  function score(e, q) {
    if (!e._t) { e._t = docTokens(e.title); e._s = docTokens(e.summary); e._b = docTokens(e.text); }
    var total = 0;
    for (var i = 0; i < q.length; i++) {
      var s = 6 * count(e._t, q[i]) + 3 * count(e._s, q[i]) + Math.min(count(e._b, q[i]), 4);
      if (!s) return 0;
      total += s;
    }
    return total;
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
      var q = tokens(raw);
      if (!q.length) {
        results.hidden = true;
        results.textContent = '';
        if (sections) sections.hidden = false;
        status.textContent = '';
        return;
      }
      var hits = [];
      for (var i = 0; i < index.length; i++) {
        var s = score(index[i], q);
        if (s) hits.push({ e: index[i], s: s, i: i });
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
      if (sections) sections.hidden = true;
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
