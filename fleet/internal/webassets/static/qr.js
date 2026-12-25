// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Shows the QR codes one at a time, round and round, so a phone can scan
// them all. Without script they are listed one under another.
(function () {
  'use strict';
  var list = document.querySelector('.qrlist');
  if (!list) return;
  var items = list.querySelectorAll('li');
  if (items.length < 2) return;
  list.classList.add('cycling');
  var i = 0, every = parseInt(list.dataset.every, 10) || 900;
  function show() {
    for (var k = 0; k < items.length; k++) items[k].hidden = k !== i;
    i = (i + 1) % items.length;
  }
  show();
  setInterval(show, every);
})();
