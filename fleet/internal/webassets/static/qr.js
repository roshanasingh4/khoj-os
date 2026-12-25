// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Shows the QR codes one at a time, round and round, so a phone can scan
// them all, with pause, next and back for a phone that is slow to read one.
// Without script they are listed one under another.
(function () {
  'use strict';
  var list = document.querySelector('.qrlist');
  if (!list) return;
  var items = list.querySelectorAll('li');
  if (items.length < 2) return;
  list.classList.add('cycling');
  var i = 0, every = parseInt(list.dataset.every, 10) || 1500, timer = null;
  var tools = document.querySelector('.qrtools');
  var toggle = tools && tools.querySelector('[data-qr="toggle"]');
  var still = window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches;

  function show() {
    for (var k = 0; k < items.length; k++) items[k].hidden = k !== i;
  }
  function step(d) {
    i = (i + d + items.length) % items.length;
    show();
  }
  function play() {
    if (timer) return;
    timer = setInterval(function () { step(1); }, every);
    if (toggle) { toggle.textContent = toggle.dataset.pause; toggle.setAttribute('aria-pressed', 'false'); }
  }
  function pause() {
    if (timer) clearInterval(timer);
    timer = null;
    if (toggle) { toggle.textContent = toggle.dataset.play; toggle.setAttribute('aria-pressed', 'true'); }
  }
  show();
  if (tools) {
    tools.hidden = false;
    tools.addEventListener('click', function (e) {
      var b = e.target.closest('[data-qr]');
      if (!b) return;
      if (b.dataset.qr === 'toggle') { if (timer) pause(); else play(); return; }
      pause();
      step(b.dataset.qr === 'next' ? 1 : -1);
    });
    document.addEventListener('keydown', function (e) {
      if (e.key === 'ArrowRight') { pause(); step(1); }
      else if (e.key === 'ArrowLeft') { pause(); step(-1); }
      else if (e.key === ' ' && e.target === document.body) { e.preventDefault(); if (timer) pause(); else play(); }
    });
  }
  // With reduced motion the codes wait for "Next" or "Play".
  if (still) pause(); else play();
})();
