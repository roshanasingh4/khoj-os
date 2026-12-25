// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// The OS Help app has the same pages in every language folder (/help/<lang>/). Follow the computer's language,
// also when it is changed from the bar. A guide not translated yet is shown from its fallback language, with a note.
// Search as you type is /help/assets/search.js, shared with the dashboard.
import { getLang, onLang } from '/shared/khoj-os.js';

// The page's own language (khoj-os.js sets <html lang> to the computer's language).
const here = document.body.dataset.lang;
const page = document.body.dataset.page || '';
const langs = (document.body.dataset.langs || '').split(' ');
function follow(lang) {
  if (lang && lang !== here && langs.includes(lang)) location.replace(`/help/${lang}/${page}${location.hash}`);
}
follow(getLang());
onLang(follow);
