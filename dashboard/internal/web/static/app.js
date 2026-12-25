// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Progressive enhancement only: every page works without this file.
'use strict';

document.documentElement.classList.add('js');

// Ask before submitting forms marked data-confirm.
document.addEventListener('submit', (e) => {
  const form = e.target;
  if (form instanceof HTMLFormElement && form.dataset.confirm &&
      !window.confirm(form.dataset.confirm)) {
    e.preventDefault();
  }
});

// Copy buttons: data-copy names the element whose value or text to copy.
document.addEventListener('click', async (e) => {
  const btn = e.target instanceof Element ? e.target.closest('[data-copy]') : null;
  if (!btn) return;
  const el = document.getElementById(btn.dataset.copy);
  if (!el) return;
  const text = 'value' in el ? el.value : el.textContent;
  try {
    await navigator.clipboard.writeText(text.trim());
    const old = btn.textContent;
    btn.textContent = '\u2713 ' + old;
    setTimeout(() => { btn.textContent = old; }, 2000);
  } catch {
    if ('select' in el) el.select();
  }
});

// Print buttons are hidden until this file runs, as they need JavaScript.
for (const btn of document.querySelectorAll('[data-print]')) {
  btn.hidden = false;
  btn.addEventListener('click', () => window.print());
}

// The language menu closes on a click outside it or Escape.
document.addEventListener('click', (e) => {
  document.querySelectorAll('details.langmenu[open]').forEach((d) => {
    if (!d.contains(e.target)) d.open = false;
  });
});
document.addEventListener('keydown', (e) => {
  if (e.key !== 'Escape') return;
  const d = document.querySelector('details.langmenu[open]');
  if (d) { d.open = false; d.querySelector('summary').focus(); }
});
