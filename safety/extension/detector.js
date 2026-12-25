/* Khoj safety detector: finds form fields that ask for a UPI PIN, an OTP, card or bank details, or an Aadhaar number.
   It reads only the page it runs in, keeps nothing and sends nothing. A classic script that sets
   globalThis.KhojSafetyDetector, so the tests can load it into any page.

   A field counts only when the words that describe it (its label, name, placeholder and the like) say what it asks
   for. Words elsewhere on the page never trigger a warning on their own: an article about OTP scams is fine. */
(function () {
  'use strict';

  const KINDS = ['upi_pin', 'card', 'bank', 'otp', 'aadhaar']; // most serious first

  const RE = {
    upi: /\bupi\b|यूपीआई|\bm-?pin\b|\bupi\s*pin\b|एमपिन/i,
    pin: /\bpin\b|पिन/i,
    postal: /pin\s*-?\s*code|pincode|postal|zip|पिन\s*कोड|पिनकोड/i,
    card: /card\s*(number|no\b|num)|\bcvv\d?\b|\bcvc\b|\bcsc\b|security\s*code|expiry|exp\.?\s*date|valid\s*(thru|till|through)|atm\s*pin|debit\s*card|credit\s*card|card\s*holder|कार्ड\s*(नंबर|संख्या)|सीवीवी|डेबिट\s*कार्ड|क्रेडिट\s*कार्ड|एटीएम\s*पिन/i,
    bank: /account\s*(number|no\b|num)|a\/c\s*(no|number)|\bifsc\b|net\s*-?banking|internet\s*banking|bank\s*(password|user\s*id|login)|खाता\s*(संख्या|नंबर)|अकाउंट\s*नंबर|आईएफएससी|नेट\s*बैंकिंग/i,
    otp: /\botp\b|one[\s-]*time[\s-]*(pass(word|code)?|code|pin)|verification\s*code|ओटीपी|सत्यापन\s*कोड|वन\s*टाइम/i,
    aadhaar: /aadh?aa?r|\buidai\b|\buid\s*(no|number)\b|आधार/i,
    phone: /mobile|phone|\bcell\b|whats\s*app|मोबाइल|फ़ोन|फोन/i,
    lure: /scholarship|छात्रवृत्ति|lottery|लॉटरी|you\s*(have\s*)?won|winner|prize|इनाम|जीत\s*गए|cash\s*-?back|refund|रिफ़ंड|रिफंड|\bkyc\b|केवाईसी|registration\s*fee|processing\s*fee|claim\s*(now|your)|free\s*(laptop|gift|recharge)|मुफ़्त|मुफ्त/i,
  };

  const SKIP_TYPES = new Set(['hidden', 'submit', 'button', 'reset', 'image', 'checkbox', 'radio', 'file', 'range', 'color', 'search']);

  function visible(el) {
    if (el.disabled) return false;
    const r = el.getClientRects();
    if (!r.length) return false;
    const cs = el.ownerDocument.defaultView.getComputedStyle(el);
    return cs.visibility !== 'hidden' && cs.display !== 'none' && Number(cs.opacity) > 0.05;
  }

  function textOf(node, max = 160) {
    return (node?.textContent || '').replace(/\s+/g, ' ').trim().slice(0, max);
  }

  // The words that describe a field. Strong: its own attributes and labels. Near: the short text right around it
  // (for forms that put a plain <span> or <p> above the box instead of a <label>).
  function describe(el) {
    const doc = el.ownerDocument;
    const parts = [el.name, el.id, el.placeholder, el.getAttribute('aria-label'), el.title, el.getAttribute('autocomplete'),
      el.getAttribute('data-label')];
    if (el.labels) for (const l of el.labels) parts.push(textOf(l));
    const by = el.getAttribute('aria-labelledby');
    if (by) for (const id of by.split(/\s+/)) parts.push(textOf(doc.getElementById(id)));
    const strong = parts.filter(Boolean).join(' ').replace(/[_\-]+/g, ' ');
    let near = '';
    let prev = el.previousElementSibling;
    for (let i = 0; prev && i < 2; i++, prev = prev.previousElementSibling) {
      if (!prev.querySelector?.('input,select,textarea')) near += ' ' + textOf(prev, 120);
    }
    const p = el.parentElement;
    if (p && p.querySelectorAll('input,select,textarea').length <= 6) near += ' ' + textOf(p, 200);
    return { strong, near };
  }

  function digitsMax(el) {
    const m = Number(el.maxLength);
    return m > 0 ? m : null;
  }
  function numericish(el) {
    const t = (el.type || '').toLowerCase();
    const im = (el.inputMode || el.getAttribute('inputmode') || '').toLowerCase();
    return t === 'password' || t === 'number' || t === 'tel' || im === 'numeric' || im === 'decimal' ||
      /\\d|\[0-9\]/.test(el.pattern || '');
  }

  // Classify one field; returns a kind or null.
  function classifyField(el) {
    const ac = (el.getAttribute('autocomplete') || '').toLowerCase();
    if (/\bcc-(number|csc|exp|exp-month|exp-year)\b/.test(ac)) return 'card';
    if (/\bone-time-code\b/.test(ac)) return 'otp';
    const { strong, near } = describe(el);
    const both = strong + ' ' + near;
    const max = digitsMax(el);
    const isPhone = RE.phone.test(strong);

    // UPI PIN (or M-PIN): never typed into a web page. A postal PIN code is not one.
    if (RE.upi.test(strong) && (RE.pin.test(strong) || /m-?pin|एमपिन/i.test(strong)) && !RE.postal.test(strong)) return 'upi_pin';
    if (RE.upi.test(near) && RE.pin.test(both) && !RE.postal.test(both) && numericish(el) && max && max >= 4 && max <= 6) return 'upi_pin';

    if (RE.card.test(strong)) return 'card';
    if (/\bcvv\b|\bcvc\b|सीवीवी/i.test(near) && numericish(el) && max && max <= 4) return 'card';

    if (RE.bank.test(strong)) return 'bank';

    if (!isPhone && RE.otp.test(strong)) return 'otp';

    if (!isPhone && RE.aadhaar.test(strong) && !/name|नाम|address|पता/i.test(strong)) return 'aadhaar';
    if (!isPhone && RE.aadhaar.test(near) && numericish(el) && (max === 12 || max === 14)) return 'aadhaar';
    return null;
  }

  // Rows of one-character boxes ("enter the 6-digit code") with OTP or UPI PIN words around them.
  function splitBoxes(doc, found) {
    const groups = new Map();
    for (const el of doc.querySelectorAll('input')) {
      if (Number(el.maxLength) !== 1 || SKIP_TYPES.has((el.type || '').toLowerCase()) || !visible(el)) continue;
      const p = el.parentElement;
      if (p) groups.set(p, (groups.get(p) || 0) + 1);
    }
    for (const [p, n] of groups) {
      if (n < 4 || n > 8) continue;
      const ctx = textOf(p.parentElement || p, 300) + ' ' + (p.getAttribute('aria-label') || '');
      if (RE.upi.test(ctx) && RE.pin.test(ctx) && !RE.postal.test(ctx)) found.add('upi_pin');
      else if (RE.otp.test(ctx)) found.add('otp');
    }
  }

  /**
   * detect(document, { official }) -> { kinds: [...], lure: bool, fields: n }
   * official: the page is on an official site (gov.in and the like); then only a UPI PIN request is reported.
   */
  function detect(doc, opts = {}) {
    const found = new Set();
    let fields = 0;
    for (const el of doc.querySelectorAll('input, textarea')) {
      const type = (el.type || '').toLowerCase();
      if (SKIP_TYPES.has(type) || el.closest('[role="search"]') || !visible(el)) continue;
      fields++;
      const k = classifyField(el);
      if (k) found.add(k);
      if (fields > 400) break; // enough for any real form; keeps old PCs quick on huge pages
    }
    splitBoxes(doc, found);
    if (opts.official) for (const k of [...found]) if (k !== 'upi_pin') found.delete(k);
    const kinds = KINDS.filter(k => found.has(k));
    let lure = false;
    if (kinds.length) {
      const body = (doc.body?.innerText || '').slice(0, 8000) + ' ' + (doc.title || '');
      lure = RE.lure.test(body);
    }
    return { kinds, lure, fields };
  }

  globalThis.KhojSafetyDetector = { detect, classifyField, KINDS };
})();
