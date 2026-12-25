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

// Forgotten PIN: the new PIN is hashed here, in policyd's format
// (pbkdf2-sha256$<iterations>$<salt>$<key>, base64url), and only the hash
// is sent. The PIN fields have no name, so they are never posted.
(() => {
  const form = document.querySelector('form[data-pin-form]');
  if (!form) return;
  const ITERATIONS = 600000;
  const pin = form.querySelector('#pin-new');
  const again = form.querySelector('#pin-again');
  const hash = form.querySelector('input[name="pin_hash"]');
  const err = form.querySelector('[data-pin-error]');
  const button = form.querySelector('button[type="submit"]');
  const label = button.textContent;
  const show = (key) => {
    err.textContent = form.dataset[key] || '';
    err.hidden = !key;
  };
  // The same rules as policyd's pin.Validate.
  const problem = (p) => {
    const chars = [...p];
    if (chars.length < 4 || chars.length > 64 || /[\u0000-\u001f\u007f-\u009f]/.test(p)) return 'errLength';
    if (/^[0-9]+$/.test(p)) {
      if (p.length === 4 && (p.startsWith('19') || p.startsWith('20'))) return 'errWeak';
      let same = true;
      let up = true;
      let down = true;
      for (let i = 1; i < p.length; i++) {
        const a = p.charCodeAt(i);
        const b = p.charCodeAt(i - 1);
        same = same && a === p.charCodeAt(0);
        up = up && a === b + 1;
        down = down && a === b - 1;
      }
      if (same || up || down) return 'errWeak';
    }
    return '';
  };
  const b64url = (bytes) => btoa(String.fromCharCode(...bytes)).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
  form.addEventListener('submit', async (ev) => {
    if (hash.value) return;
    ev.preventDefault();
    show('');
    const p = pin.value;
    const bad = problem(p);
    if (bad) return show(bad);
    if (p !== again.value) return show('errMatch');
    if (!window.crypto || !crypto.subtle) return show('errScript');
    button.disabled = true;
    button.textContent = form.dataset.working || button.textContent;
    try {
      const salt = crypto.getRandomValues(new Uint8Array(16));
      const key = await crypto.subtle.importKey('raw', new TextEncoder().encode(p), 'PBKDF2', false, ['deriveBits']);
      const bits = await crypto.subtle.deriveBits({ name: 'PBKDF2', hash: 'SHA-256', salt, iterations: ITERATIONS }, key, 256);
      pin.value = '';
      again.value = '';
      hash.value = `pbkdf2-sha256$${ITERATIONS}$${b64url(salt)}$${b64url(new Uint8Array(bits))}`;
      form.submit();
    } catch (e) {
      button.disabled = false;
      button.textContent = label;
      show('errScript');
    }
  });
})();
