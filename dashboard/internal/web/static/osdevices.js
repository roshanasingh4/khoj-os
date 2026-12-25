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

// The "Right now" card: send a command with fetch instead of a page load,
// then follow it until the computer says it is done. Without this file
// each button is a plain form post.
(() => {
  const card = document.getElementById('sec-controls');
  if (!card || !window.fetch) return;
  const progress = document.getElementById('ctl-progress');
  const base = `/api/devices/${card.dataset.device}/commands`;

  const uuid = () => {
    if (window.crypto && crypto.randomUUID) return crypto.randomUUID();
    const b = new Uint8Array(16);
    crypto.getRandomValues(b);
    b[6] = (b[6] & 0x0f) | 0x40;
    b[8] = (b[8] & 0x3f) | 0x80;
    const h = [...b].map((x) => x.toString(16).padStart(2, '0')).join('');
    return `${h.slice(0, 8)}-${h.slice(8, 12)}-${h.slice(12, 16)}-${h.slice(16, 20)}-${h.slice(20)}`;
  };
  const say = (text, kind) => {
    progress.textContent = text;
    progress.dataset.kind = kind || '';
  };
  const clock = (iso) => {
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return '';
    return d.toLocaleTimeString(card.dataset.lang === 'hi' ? 'hi-IN' : 'en-IN', { hour: '2-digit', minute: '2-digit' });
  };
  const busy = (on) => card.querySelectorAll('button').forEach((b) => { b.disabled = on; });

  // After a command is done, show the computer's new state.
  const show = (sel, on) => card.querySelectorAll(sel).forEach((el) => { el.hidden = !on; });
  const applyDone = (cmd) => {
    const type = cmd.type;
    if (type === 'lock' || type === 'unlock') {
      const locked = type === 'lock';
      // A warned lock is not on yet: no "Locked" pill, but Unlock is
      // offered, as it cancels the lock that is waiting.
      show('[data-show="locked"]', locked && !cmd.warning_seconds);
      show('[data-when="locked"]', locked);
      show('[data-when="unlocked"]', !locked);
      card.querySelectorAll('details.ctl-confirm').forEach((el) => { el.open = false; });
    }
    if (type === 'pause_internet' || type === 'resume_internet') {
      const paused = type === 'pause_internet';
      show('[data-show="paused"]', paused);
      show('[data-when="paused"]', paused);
      show('[data-when="online"]', !paused);
    }
  };

  // What the computer did, in words: "Locked", "15 minutes added", ...
  const doneText = (cmd) => {
    const ds = card.dataset;
    switch (cmd.type) {
      case 'lock': return cmd.warning_seconds ? ds.doneLockWarned : ds.doneLock;
      case 'unlock': return ds.doneUnlock;
      case 'add_time': return ds.doneAddTime.replace('{minutes}', String(cmd.minutes));
      case 'pause_internet': return ds.donePauseInternet;
      case 'resume_internet': return ds.doneResumeInternet;
      default: return ds.done;
    }
  };

  const follow = async (cmd) => {
    const started = Date.now();
    for (;;) {
      const s = cmd.state;
      if (s === 'done') { say(doneText(cmd) || card.dataset.done, 'ok'); applyDone(cmd); return; }
      if (s === 'failed') { say(cmd.error === 'extend_limit' ? card.dataset.limit : card.dataset.failed, 'error'); return; }
      if (s === 'expired') { say(card.dataset.expired, 'error'); return; }
      const waited = Date.now() - started;
      // Not picked up within a few seconds: the computer is offline, and
      // the command waits for it until it expires.
      if (s === 'pending' && waited > 4000) say(card.dataset.waiting.replace('{time}', clock(cmd.expires_at)), 'wait');
      if (waited > 20000) return;
      await new Promise((r) => setTimeout(r, 1000));
      try {
        const res = await fetch(`${base}/${cmd.id}`, { credentials: 'same-origin', headers: { Accept: 'application/json' } });
        if (res.ok) cmd = await res.json();
      } catch (e) {
        // Keep the last state and try again.
      }
    }
  };

  card.addEventListener('submit', async (e) => {
    const form = e.target;
    if (!(form instanceof HTMLFormElement) || !form.classList.contains('ctl-form')) return;
    e.preventDefault();
    const body = { type: form.elements.type.value, request_id: uuid() };
    const btn = e.submitter;
    if (body.type === 'add_time') body.minutes = Number(btn && btn.value);
    if (body.type === 'lock') body.warning_seconds = btn && btn.value === '0' ? 0 : 60;
    say(card.dataset.sending, 'wait');
    busy(true);
    try {
      const res = await fetch(base, {
        method: 'POST',
        credentials: 'same-origin',
        headers: { 'Content-Type': 'application/json', Accept: 'application/json', 'X-CSRF-Token': card.dataset.csrf },
        body: JSON.stringify(body),
      });
      if (!res.ok) throw new Error(String(res.status));
      busy(false);
      await follow(await res.json());
    } catch (err) {
      say(card.dataset.error, 'error');
    } finally {
      busy(false);
    }
  });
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
