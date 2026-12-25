// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// The OS Help app: each page exists in English and Hindi. Follow the computer's language, also when it is
// changed from the bar. Search as you type is /help/assets/search.js, shared with the dashboard.
import { getLang, onLang } from '/shared/khoj-os.js';

const here = document.documentElement.lang;
const other = document.body.dataset.other;
function follow(lang) {
  if (lang && lang !== here && other) location.replace(other + location.hash);
}
follow(getLang());
onLang(follow);
