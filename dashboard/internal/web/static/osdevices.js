// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Khoj OS rules editor. Progressive enhancement only: the form works
// without this file. It hides the times of days that are off or all day,
// redraws each day's ribbon as times change, copies Monday to every day,
// and says when there are changes that are not saved.
'use strict';

(() => {
  const form = document.getElementById('rules');
  if (!form) return;

  const clock = (v) => {
    const m = /^(\d\d):(\d\d)/.exec(v || '');
    return m ? Number(m[1]) * 60 + Number(m[2]) : null;
  };

  const days = [...form.querySelectorAll('fieldset.day')];

  const update = (fs) => {
    const checked = fs.querySelector('input[type="radio"]:checked');
    const mode = checked ? checked.value : 'off';
    fs.dataset.mode = mode;
    const [from, to] = fs.querySelectorAll('.times input');
    let start = 0;
    let end = 0;
    if (mode === 'all') {
      end = 1440;
    } else if (mode === 'hours' && from && to) {
      const s = clock(from.value);
      let e = clock(to.value);
      if (e === 0) e = 1440;
      if (s !== null && e !== null && e !== s) {
        // A To time before From runs past midnight: this day shows the
        // part up to midnight.
        start = s;
        end = e > s ? e : 1440;
      }
    }
    fs.querySelectorAll('.ribbon-on').forEach((r, i) => {
      r.setAttribute('x', String(i === 0 ? start : 0));
      r.setAttribute('width', String(i === 0 ? end - start : 0));
    });
  };

  days.forEach(update);

  const note = document.getElementById('savebar-note');
  const noteText = note && (note.querySelector('.savebar-text') || note);
  const say = (text, dirty) => {
    if (!note || !text) return;
    noteText.textContent = text;
    note.classList.toggle('dirty', dirty);
  };

  form.addEventListener('input', (e) => {
    const fs = e.target instanceof Element ? e.target.closest('fieldset.day') : null;
    if (fs) update(fs);
    if (e.target instanceof HTMLInputElement && e.target.name === 'limit_custom') {
      const custom = form.querySelector('input[name="limit"][value="custom"]');
      if (custom) custom.checked = true;
    }
    say(note && note.dataset.dirty, true);
  });
  form.addEventListener('change', (e) => {
    const fs = e.target instanceof Element ? e.target.closest('fieldset.day') : null;
    if (fs) update(fs);
  });

  const copy = form.querySelector('[data-copy-monday]');
  if (copy && days.length) {
    copy.addEventListener('click', () => {
      const first = days[0];
      const mode = (first.querySelector('input[type="radio"]:checked') || {}).value || 'off';
      const [from, to] = first.querySelectorAll('.times input');
      for (const fs of days.slice(1)) {
        const radio = fs.querySelector(`input[type="radio"][value="${mode}"]`);
        if (radio) radio.checked = true;
        const [f, t] = fs.querySelectorAll('.times input');
        if (f && from) f.value = from.value;
        if (t && to) t.value = to.value;
        update(fs);
      }
      say(copy.dataset.copied, true);
    });
  }
})();
