// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Before the page draws: when the computer's language (khoj.lang) has its own Help folder, go there, so the page
// never shows in the wrong language first. help.js follows later changes from the bar.
(function () {
  'use strict';
  var s = document.currentScript, want = null;
  try { want = localStorage.getItem('khoj.lang'); } catch (e) { return; }
  var langs = (s.getAttribute('data-langs') || '').split(' ');
  if (want && want !== s.getAttribute('data-lang') && langs.indexOf(want) >= 0) {
    location.replace('/help/' + want + '/' + (s.getAttribute('data-page') || '') + location.hash);
  }
})();
