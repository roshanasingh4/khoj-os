/* "Is this real?": classify a host name against the bundled list of official sites (data/official.json).
   Used by the safety pages and by the browser extension. Runs offline; it never looks anything up on the network.
   A classic script: it sets globalThis.KhojOfficial. */
(function () {
  'use strict';

  function normHost(input) {
    let s = String(input || '').trim().toLowerCase();
    if (!s) return '';
    if (!/^[a-z][a-z0-9+.-]*:\/\//.test(s)) s = 'http://' + s;
    try {
      const h = new URL(s).hostname.replace(/\.$/, '');
      return /^[a-z0-9.-]+$/.test(h) && h.includes('.') ? h : '';
    } catch { return ''; }
  }

  function under(host, suffix) { return host === suffix || host.endsWith('.' + suffix); }

  /** Returns { host, verdict, site? }. verdict: 'official' (government or a listed body), 'academic' (.ac.in/.edu.in),
   *  'lookalike' (copies an official name but is not official), 'unknown', or 'invalid'. */
  function classify(input, data) {
    const host = normHost(input);
    if (!host) return { host: '', verdict: 'invalid' };
    const site = (data.sites || []).find(s => under(host, s.domain));
    if (site) return { host, verdict: 'official', kind: 'listed', site };
    if ((data.government || []).some(s => under(host, s))) return { host, verdict: 'official', kind: 'government' };
    if ((data.academic || []).some(s => under(host, s))) return { host, verdict: 'academic' };
    const tokens = host.split(/[.-]/);
    const labels = host.split('.');
    // Another country's government (example.gov, example.gov.uk) is not pretending to be India's.
    if (labels.at(-1) === 'gov' || labels.at(-2) === 'gov') return { host, verdict: 'unknown' };
    const words = data.lookalike_words || [];
    const hit = words.find(w => tokens.includes(w) || (w.length >= 5 && host.includes(w)));
    if (hit) return { host, verdict: 'lookalike', word: hit };
    return { host, verdict: 'unknown' };
  }

  globalThis.KhojOfficial = { classify, normHost };
})();
