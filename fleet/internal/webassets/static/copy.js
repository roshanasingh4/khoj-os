// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// The join code page's "Copy" button. Without script the code is selected
// when the box is focused, ready to copy.
(function () {
  'use strict';
  var box = document.getElementById('joincode');
  var btn = document.getElementById('copy');
  if (!box) return;
  box.addEventListener('focus', function () { box.select(); });
  if (!btn || !navigator.clipboard) return;
  var label = btn.textContent;
  btn.hidden = false;
  btn.addEventListener('click', function () {
    navigator.clipboard.writeText(box.value.trim()).then(function () {
      btn.textContent = btn.dataset.done;
      setTimeout(function () { btn.textContent = label; }, 2000);
    }, function () { box.focus(); });
  });
})();
