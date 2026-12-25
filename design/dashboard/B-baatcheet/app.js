// Baatcheet mockups. Each stub page is <html lang data-theme data-screen> and loads this file.
// One source for every screen, in Hindi and English, so the two languages never drift apart.
(() => {
  const root = document.documentElement;
  const hi = root.lang === 'hi';
  const L = (en, h) => (hi ? h : en);
  const screen = root.dataset.screen;

  // ---------- Icons: 24 px grid, round strokes in currentColor (the Khoj OS set) ----------
  const P = {
    play: '<path d="M8 5.2v13.6L19 12z"/>',
    pause: '<path d="M7 5h3.5v14H7zM13.5 5H17v14h-3.5z"/>',
    mic: '<rect x="9" y="3" width="6" height="11" rx="3"/><path d="M5.5 11a6.5 6.5 0 0 0 13 0M12 17.5V21M8.5 21h7"/>',
    help: '<circle cx="12" cy="12" r="9"/><path d="M9.6 9.4a2.5 2.5 0 1 1 3.4 2.4c-.6.3-1 .9-1 1.6v.5"/><path d="M12 17.2v.1"/>',
    letter: '<rect x="3" y="5" width="18" height="14" rx="2.5"/><path d="M3.8 7l8.2 6 8.2-6"/>',
    lock: '<rect x="5" y="10.5" width="14" height="10" rx="2.5"/><path d="M8 10.5V8a4 4 0 0 1 8 0v2.5M12 14.5v2.5"/>',
    unlock: '<rect x="5" y="10.5" width="14" height="10" rx="2.5"/><path d="M8 10.5V8a4 4 0 0 1 7.7-1.5"/>',
    more: '<circle cx="11" cy="13" r="7.5"/><path d="M11 9.5V13l2.2 1.6M18.5 2.5v5M16 5h5"/>',
    exam: '<path d="M3 5.5c3-1.2 6-1 9 1 3-2 6-2.2 9-1v13c-3-1.2-6-1-9 1-3-2-6-2.2-9-1z"/><path d="M12 6.5v13"/>',
    net: '<circle cx="12" cy="12" r="8.5"/><path d="M3.5 12h17M12 3.5c2.4 2.4 3.5 5.3 3.5 8.5s-1.1 6.1-3.5 8.5M12 3.5C9.6 5.9 8.5 8.8 8.5 12s1.1 6.1 3.5 8.5M4 4l16 16"/>',
    pc: '<rect x="3" y="4" width="18" height="12" rx="2"/><path d="M8.5 20h7M12 16v4"/>',
    check: '<path d="M5 12.5l4.5 4.5L19 7.5"/>',
    clock: '<circle cx="12" cy="12" r="8.5"/><path d="M12 7.5V12l3 2"/>',
    back: '<path d="M15 5l-7 7 7 7"/>',
    next: '<path d="M9 5l7 7-7 7"/>',
    sun: '<circle cx="12" cy="12" r="4"/><path d="M12 2.5v2M12 19.5v2M2.5 12h2M19.5 12h2M5.3 5.3l1.4 1.4M17.3 17.3l1.4 1.4M5.3 18.7l1.4-1.4M17.3 6.7l1.4-1.4"/>',
    moon: '<path d="M19.5 14.5A8 8 0 1 1 9.5 4.5a6.3 6.3 0 0 0 10 10z"/>',
    share: '<circle cx="17.5" cy="5.5" r="2.5"/><circle cx="6.5" cy="12" r="2.5"/><circle cx="17.5" cy="18.5" r="2.5"/><path d="M8.7 10.8l6.6-4M8.7 13.2l6.6 4"/>',
    off: '<path d="M3 3l18 18M8 8.3A4.8 4.8 0 0 0 6.5 17.5h10.3M19.6 15.6A3.8 3.8 0 0 0 16.5 9.6h-.6A6 6 0 0 0 10.6 5.6"/>',
    speaker: '<path d="M4 9.5h3.5L12 5.5v13l-4.5-4H4z"/><path d="M15.5 9.2a4 4 0 0 1 0 5.6M18 6.7a7.5 7.5 0 0 1 0 10.6"/>',
    phone: '<path d="M6 3.5h2.8l1.7 4.4-2.1 1.3a10.5 10.5 0 0 0 6.4 6.4l1.3-2.1 4.4 1.7v2.8a2 2 0 0 1-2.2 2A16 16 0 0 1 4 5.7a2 2 0 0 1 2-2.2z"/>',
    apps: '<rect x="4" y="4" width="6.5" height="6.5" rx="1.8"/><rect x="13.5" y="4" width="6.5" height="6.5" rx="1.8"/><rect x="4" y="13.5" width="6.5" height="6.5" rx="1.8"/><rect x="13.5" y="13.5" width="6.5" height="6.5" rx="1.8"/>',
    rules: '<path d="M4 7h9M17 7h3M4 17h3M11 17h9"/><circle cx="15" cy="7" r="2"/><circle cx="9" cy="17" r="2"/>',
    home: '<path d="M4 11l8-6.5 8 6.5V20h-5.5v-5h-5v5H4z"/>',
    qr: '<path d="M4 4h6v6H4zM14 4h6v6h-6zM4 14h6v6H4zM14 14h2v2h-2zM18 14h2M14 18h2v2M18 18h2v2h-2"/>',
    warn: '<path d="M12 4l9 16H3z"/><path d="M12 10v4.5M12 17.2v.1"/>',
    minus: '<path d="M6 12h12"/>',
    plus: '<path d="M12 6v12M6 12h12"/>',
    x: '<path d="M6 6l12 12M18 6L6 18"/>',
    shield: '<path d="M12 3l7.5 3v5.5c0 4.5-3.2 8.2-7.5 9.5-4.3-1.3-7.5-5-7.5-9.5V6z"/><path d="M8.8 12.2l2.3 2.3 4.3-4.6"/>',
    eyeoff: '<path d="M3 3l18 18M10.6 6.1A9.8 9.8 0 0 1 12 6c5 0 8.5 4.5 9.5 6-.5.8-1.6 2.3-3.2 3.6M6.4 7.6C4.6 8.9 3.3 10.7 2.5 12c1 1.5 4.5 6 9.5 6 1.4 0 2.7-.4 3.9-.9M9.9 9.9a3 3 0 0 0 4.2 4.2"/>',
    signal: '<path d="M4 19h2v-3H4zM9 19h2v-6H9zM14 19h2V9h-2zM19 19h2V5h-2z" fill="currentColor" stroke="none"/>',
    wifi: '<path d="M2.5 9a14 14 0 0 1 19 0M5.8 12.5a9.4 9.4 0 0 1 12.4 0M9.2 16a4.6 4.6 0 0 1 5.6 0"/><circle cx="12" cy="19" r="1.2" fill="currentColor"/>',
    batt: '<rect x="3" y="7" width="16" height="10" rx="2.5"/><rect x="5" y="9" width="10" height="6" rx="1" fill="currentColor" stroke="none"/><path d="M21 10.5v3"/>',
    // app tile glyphs
    a_books: '<path d="M5 5h5.5a1.5 1.5 0 0 1 1.5 1.5V19a1.5 1.5 0 0 0-1.5-1.5H5zM19 5h-5.5A1.5 1.5 0 0 0 12 6.5V19a1.5 1.5 0 0 1 1.5-1.5H19z"/>',
    a_ask: '<path d="M5 6.5A2.5 2.5 0 0 1 7.5 4h9A2.5 2.5 0 0 1 19 6.5v7a2.5 2.5 0 0 1-2.5 2.5H11l-4 3.5V16h0.5"/><path d="M10.3 8.6a1.8 1.8 0 1 1 2.4 1.7c-.4.2-.7.5-.7 1v.3M12 13.4v.1"/>',
    a_wiki: '<circle cx="12" cy="12" r="8"/><path d="M4 12h16M12 4c2.2 2.3 3.2 5 3.2 8s-1 5.7-3.2 8c-2.2-2.3-3.2-5-3.2-8s1-5.7 3.2-8z"/>',
    a_code: '<path d="M9 7l-5 5 5 5M15 7l5 5-5 5"/>',
    a_calc: '<rect x="6" y="3.5" width="12" height="17" rx="2"/><path d="M9 7.5h6M9 12h.1M12 12h.1M15 12h.1M9 15.5h.1M12 15.5h.1M15 15.5h.1"/>',
    a_browser: '<circle cx="12" cy="12" r="8"/><path d="M14.8 9.2l-1.8 4.6-4.6 1.8 1.8-4.6z"/>',
  };
  const I = (n, cls = 'ico') => `<svg class="${cls}" viewBox="0 0 24 24" aria-hidden="true">${P[n]}</svg>`;
  // The Khoj logo (web/www/shared/khoj-logo.svg, never redrawn). Each copy gets its own gradient ids.
  let logoN = 0;
  const logo = () => { const u = `kl${logoN++}`; return `<svg viewBox="0 0 256 256" aria-hidden="true">${'<defs><linearGradient id="${u}bg" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#1446A0"/><stop offset="1" stop-color="#0B2A66"/></linearGradient><linearGradient id="${u}n" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#2DD4BF"/><stop offset="1" stop-color="#0D9488"/></linearGradient></defs><circle cx="128" cy="128" r="120" fill="url(#${u}bg)"/><circle cx="128" cy="128" r="92" fill="none" stroke="#FFFFFF" stroke-opacity="0.9" stroke-width="10"/><g fill="#FFFFFF" fill-opacity="0.9"><rect x="123" y="20" width="10" height="22" rx="5"/><rect x="123" y="214" width="10" height="22" rx="5"/><rect x="20" y="123" width="22" height="10" rx="5"/><rect x="214" y="123" width="22" height="10" rx="5"/></g><g transform="rotate(35 128 128)"><path d="M128 52 L150 128 L106 128 Z" fill="url(#${u}n)"/><path d="M128 204 L150 128 L106 128 Z" fill="#E6EEF9"/></g><circle cx="128" cy="128" r="12" fill="#0B2A66" stroke="#FFFFFF" stroke-width="5"/>'.replace(/\$\{u\}/g, u)}</svg>`; };
  const mark = `<span class="mark">${logo()}</span>`;
  const tile = (k) => `<span class="tile t-${k}">${I('a_' + k, '')}</span>`;

  // Waveform with deterministic heights; `on` bars already played.
  const wave = (n, on = 0, seed = 3) => {
    let s = seed, out = '';
    for (let i = 0; i < n; i++) {
      s = (s * 9301 + 49297) % 233280;
      const h = 6 + Math.round((s / 233280) * 20 * (0.55 + 0.45 * Math.sin(i / 2.6) ** 2));
      out += `<i class="${i < on ? 'on' : ''}" style="height:${h}px"></i>`;
    }
    return `<span class="wave" aria-hidden="true">${out}</span>`;
  };
  const listen = (len, on = 0, playing = false, label) =>
    `<div class="listen"><button class="play" aria-label="${label || L('Listen', 'सुनें')}">${I(playing ? 'pause' : 'play')}</button>${wave(30, on)}<span class="len">${len}</span></div>`;

  // ---------- Shared pieces ----------
  const status = `<div class="status" aria-hidden="true"><span>6:40</span><span class="r">${I('signal')}${I('wifi')}${I('batt')}</span></div>`;
  const bar = (dotLetter = true) => `
    <nav class="bar" aria-label="${L('Main', 'मुख्य')}">
      <button class="side">${I('help')}<span>${L('Help', 'मदद')}</span></button>
      <button class="mic">${I('mic')}${L('Say it', 'बोलकर कहें')}</button>
      <button class="side ${dotLetter ? 'dot' : ''}">${I('letter')}<span>${L('Letters', 'चिट्ठियाँ')}</span></button>
    </nav>`;
  const top = (title, sub, { back = false, right = '' } = {}) => `
    <header class="top">
      ${back ? `<button class="round" aria-label="${L('Back', 'वापस')}">${I('back')}</button>` : mark}
      <div class="grow"><h1>${title}</h1>${sub ? `<p class="sub">${sub}</p>` : ''}</div>
      ${right}
    </header>`;
  const langPill = `<button class="lang-pill" lang="${hi ? 'en' : 'hi'}" aria-label="${hi ? 'Switch to English' : 'हिंदी में देखें'}">${hi ? 'English' : 'हिंदी'}</button>`;

  // Day strip: 6 am to 11 pm. Allowed window, the part already behind us, and "now".
  const pct = (h) => ((h - 6) / 17 * 100).toFixed(2) + '%';
  const day = (from, to, now, capL, capR) => `
    <div class="day">
      ${capL ? `<div class="cap"><span>${capL}</span>${capR ? `<b>${capR}</b>` : ''}</div>` : ''}
      <div class="track" role="img" aria-label="${capL || ''}">
        <span class="ok" style="left:${pct(from)};width:calc(${pct(to)} - ${pct(from)})"></span>
        ${now > from ? `<span class="gone" style="left:${pct(from)};width:calc(${pct(Math.min(now, to))} - ${pct(from)})"></span>` : ''}
        <span class="nowmk" style="left:${pct(now)}"></span>
      </div>
      <div class="ticks"><span>${L('6 am', 'सुबह 6')}</span><span>${L('Noon', 'दोपहर 12')}</span><span>${L('6 pm', 'शाम 6')}</span><span>${L('11 pm', 'रात 11')}</span></div>
    </div>`;

  // ---------- Content ----------
  const aaravLine = (reading) => reading
    ? L(`<span>Today Aarav used the computer for </span><b class="now">1 hour 20 minutes.</b><span class="later"> 15 minutes are left.</span>`,
        `<span>आज आरव ने </span><b class="now">1 घंटा 20 मिनट</b><span class="later"> कंप्यूटर चलाया। 15 मिनट बाकी हैं।</span>`)
    : L(`Today Aarav used the computer for <b>1 hour 20 minutes</b>. <span class="left">15 minutes are left.</span>`,
        `आज आरव ने <b>1 घंटा 20 मिनट</b> कंप्यूटर चलाया। <span class="left">15 मिनट बाकी हैं।</span>`);

  const aaravNote = ({ reading = false, chips = true, sel = false, strip = true, meta } = {}) => `
    <article class="note ${sel ? 'sel' : ''}">
      <div class="head"><span class="av">${L('A', 'आ')}</span><div><div class="name">${L('Aarav', 'आरव')}</div><div class="meta">${meta || L('Class 7, using the computer now', 'कक्षा 7, अभी कंप्यूटर पर है')}</div></div></div>
      <p class="line ${reading ? 'reading' : ''}">${aaravLine(reading)}</p>
      ${listen(reading ? '0:04 / 0:12' : '0:12', reading ? 11 : 0, reading, L('Listen to Aarav’s day', 'आरव का दिन सुनें'))}
      ${strip ? day(16, 20.5, 18.67, L('Allowed 4 pm to 8:30 pm', 'शाम 4 से रात 8:30 तक की छूट')) : ''}
      ${chips ? `<div class="chips">
        <button class="chip fill">${I('more')}${L('Give 30 more minutes', '30 मिनट और दें')}</button>
        <button class="chip">${I('lock')}${L('Lock now', 'लॉक करें')}</button>
        <button class="chip">${I('exam')}${L('Exam week mode', 'परीक्षा वाला हफ़्ता')}</button>
      </div>` : ''}
    </article>`;

  const meeraNote = ({ chips = true } = {}) => `
    <article class="note">
      <div class="head"><span class="av h">${L('M', 'मी')}</span><div><div class="name">${L('Meera', 'मीरा')}</div><div class="meta">${L('Class 4, done for today', 'कक्षा 4, आज का हो गया')}</div></div></div>
      <p class="line">${L('Today Meera used the computer for <b>45 minutes</b>. <span class="over">Her time for today is used up.</span>', 'आज मीरा ने <b>45 मिनट</b> कंप्यूटर चलाया। <span class="over">आज का समय पूरा हो गया।</span>')}</p>
      ${listen('0:09', 0, false, L('Listen to Meera’s day', 'मीरा का दिन सुनें'))}
      ${chips ? `<div class="chips">
        <button class="chip">${I('more')}${L('Give 15 more minutes', '15 मिनट और दें')}</button>
        <button class="chip quiet">${I('check')}${L('That’s fine', 'ठीक है')}</button>
      </div>` : ''}
    </article>`;

  const weekendAsk = `
    <div class="say"><span class="who">${logo()}</span><div class="body">
      <p>${L('One question. How long should Aarav use the computer on holidays? Right now every day is the same.', 'एक सवाल। छुट्टी के दिन आरव कितनी देर कंप्यूटर चलाए? अभी हर दिन एक जैसा है।')}</p>
      <div class="chips"><button class="chip noicon">${L('Answer', 'जवाब दें')}</button><button class="chip quiet noicon">${L('Later', 'बाद में')}</button></div>
    </div></div>`;

  const homeTop = top(L('Namaste, Sunita ji', 'नमस्ते, सुनीता जी'), L('Wednesday evening, 6:40', 'बुधवार शाम, 6:40'), { right: langPill });

  const homeFeed = (reading = true) => `
    ${homeTop}
    <main class="feed">
      ${aaravNote({ reading })}
      ${meeraNote()}
      ${weekendAsk}
    </main>`;

  // ---------- Screens ----------
  const S = {};

  S.onboard = () => `<div class="phone">${status}
    <div class="hero">
      <span class="mark" style="width:56px;height:56px">${logo().replace('viewBox', 'style="width:40px;height:40px" viewBox')}</span>
      <h2>${L('Your child’s computer, told to you every evening', 'बच्चे के कंप्यूटर का हाल, हर शाम आपको')}</h2>
      <p class="lead">${L('Read it or listen to it. Give more time or stop it with one tap.', 'पढ़ें या सुनें। एक बटन से समय दें या रोकें।')}</p>
      <div class="langs" role="radiogroup" aria-label="${L('Language', 'भाषा')}">
        <button class="langbtn ${hi ? 'sel' : ''}" role="radio" aria-checked="${hi}" lang="hi"><span class="w"><b>हिंदी</b><span>हर बात हिंदी में</span></span><span class="play sm ghost">${I('play')}</span></button>
        <button class="langbtn ${hi ? '' : 'sel'}" role="radio" aria-checked="${!hi}" lang="en"><span class="w"><b>English</b><span>Everything in English</span></span><span class="play sm ghost">${I('play')}</span></button>
      </div>
      <p class="sub" style="margin:14px 4px 0;color:var(--ink-2);font-size:14px">${L('Tap the play button to hear each one.', 'हर भाषा सुनने के लिए चलाएँ बटन दबाएँ।')}</p>
    </div>
    <div class="foot"><button class="btn">${L('Continue', 'आगे बढ़ें')}</button></div>
  </div>`;

  const qrSvg = (() => {
    // a fixed, made-up QR-like pattern (not a real code)
    const m = [
      '1111111010111011111110', '1000001011000010000010', '1011101001101010111010', '1011101010010010111010',
      '1011101011101010111010', '1000001001011010000010', '1111111010101011111110', '0000000011010000000000',
      '1101011100111010110110', '0110100011010101001010', '1010111101001110101100', '0101001010110001011010',
      '1110110100101101100110', '0000000010110110100100', '1111111001011010101010', '1000001011100101011100',
      '1011101010011011110110', '1011101001101000101010', '1011101011010110110100', '1000001000110101001010',
      '1111111010101101101110',
    ];
    let r = '';
    m.forEach((row, y) => [...row].forEach((c, x) => { if (c === '1') r += `<rect x="${x}" y="${y}" width="1" height="1"/>`; }));
    return `<svg viewBox="0 0 22 21" fill="#0B1220" shape-rendering="crispEdges" aria-hidden="true">${r}</svg>`;
  })();

  S.link = () => `<div class="phone">${status}
    ${top(L('Link the computer', 'कंप्यूटर जोड़ें'), L('Point your phone at its screen', 'फ़ोन को कंप्यूटर की स्क्रीन की ओर करें'), { back: true })}
    <div class="hero" style="padding-top:0">
      <div class="cam" role="img" aria-label="${L('Camera view', 'कैमरा')}">
        <div class="monitor"><div class="qr">${qrSvg}</div></div>
        <div class="frame"><i></i><i></i><i></i><i></i></div>
        <div class="hint">${L('Hold still. Looking for the code…', 'फ़ोन रोककर रखें। कोड ढूँढ रहे हैं…')}</div>
      </div>
      <ol class="steps">
        <li>${L('On the computer, open Settings and choose “Link a parent’s phone”.', 'कंप्यूटर पर सेटिंग खोलें और “अभिभावक का फ़ोन जोड़ें” चुनें।')}</li>
        <li>${L('A square code appears. Fit it inside the green corners.', 'एक चौकोर कोड आएगा। उसे हरे कोनों के बीच रखें।')}</li>
      </ol>
    </div>
    <div class="foot"><button class="btn ghost">${L('No code? Link with numbers instead', 'कोड नहीं दिख रहा? अंकों से जोड़ें')}</button></div>
  </div>`;

  const pcArt = `<svg viewBox="0 0 112 84" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="8" y="4" width="96" height="60" rx="8" style="fill:var(--neel-wash)"/><path d="M40 80h32M56 64v16"/><g transform="translate(40 18) rotate(35 16 16)" style="stroke:none"><path d="M16 2.5l5.2 13.5H10.8z" style="fill:var(--sui)"/><path d="M16 29.5l5.2-13.5H10.8z" style="fill:var(--neel)"/></g></svg>`;

  S['link-approve'] = () => `<div class="phone">${status}
    ${top(L('Computer found', 'कंप्यूटर मिल गया'), L('Check it is yours', 'देख लें कि यह आपका है'), { back: true })}
    <div class="hero" style="padding-top:0">
      <div class="pc-card">
        <div class="pc">${pcArt}</div>
        <div class="nm">${L('Home computer', 'घर का कंप्यूटर')}</div>
        <div class="d">${L('Do the same 4 numbers show on the computer’s screen?', 'क्या कंप्यूटर की स्क्रीन पर भी यही 4 अंक हैं?')}</div>
        <div class="code" aria-label="4 8 2 7"><span>4</span><span>8</span><span>2</span><span>7</span></div>
      </div>
      <div class="say" style="margin-top:22px"><span class="who">${logo()}</span><div class="body">
        <p class="small" style="margin:0">${L('After linking you will see each child’s time, every day. Never the websites they open, their screen or their messages.', 'जुड़ने के बाद आप हर बच्चे का रोज़ का समय देखेंगे। कौन सी वेबसाइट खोली, स्क्रीन या बातें, यह कभी नहीं।')}</p>
      </div></div>
    </div>
    <div class="foot stack">
      <button class="btn">${I('check')}${L('Yes, this is my computer', 'हाँ, यह मेरा कंप्यूटर है')}</button>
      <button class="btn line2">${L('No, it is not mine', 'नहीं, यह मेरा नहीं है')}</button>
    </div>
  </div>`;

  S.home = () => `<div class="phone">${status}${homeFeed(true)}${bar()}</div>`;

  S.child = () => `<div class="phone">${status}
    ${top(L('Aarav', 'आरव'), L('Class 7, Home computer', 'कक्षा 7, घर का कंप्यूटर'), { back: true, right: `<button class="round" aria-label="${L('Listen', 'सुनें')}">${I('speaker')}</button>` })}
    <main class="feed">
      <article class="note">
        <p class="line">${aaravLine(false)}</p>
        ${listen('0:12')}
        ${day(16, 20.5, 18.67, L('School day: 4 pm to 8:30 pm', 'स्कूल का दिन: शाम 4 से रात 8:30'), L('Can use it now', 'अभी चला सकता है'))}
      </article>

      <div class="say"><span class="who">${logo()}</span><div class="body">
        <p>${L('What would you like to do?', 'अभी क्या करना है?')}</p>
        <p class="small" style="margin:10px 0 8px">${L('Give more time today', 'आज और समय दें')}</p>
        <div class="chips grid3 wide" style="margin-left:-44px">
          <button class="chip noicon">${L('+15 min', '+15 मिनट')}</button>
          <button class="chip noicon">${L('+30 min', '+30 मिनट')}</button>
          <button class="chip noicon">${L('+1 hour', '+1 घंटा')}</button>
        </div>
        <div class="chips wide" style="margin-left:-44px;margin-top:8px">
          <button class="chip warn">${I('lock')}${L('Lock now', 'अभी लॉक करें')}</button>
          <button class="chip">${I('net')}${L('Pause internet', 'इंटरनेट रोकें')}</button>
          <button class="chip">${I('exam')}${L('Exam week mode', 'परीक्षा वाला हफ़्ता')}</button>
        </div>
      </div></div>

      <div class="me"><span class="bub">${L('Give 15 more minutes', '15 मिनट और दें')}</span><br>
        <span class="state ok">${I('check')}${L('Done on the computer at 5:10', '5:10 बजे कंप्यूटर पर हो गया')}</span></div>

      <h2 class="section-t">${L('Where the time went today', 'आज समय कहाँ गया')}</h2>
      <section class="panel"><div class="bars">
        ${[['books', L('Books', 'किताबें'), 40, 1], ['ask', L('Ask', 'सवाल पूछें'), 15, 1], ['wiki', L('Wikipedia', 'विकिपीडिया'), 20, 0], ['code', L('Coding', 'कोडिंग'), 5, 0]]
          .map(([k, n, m, s]) => `<div class="b">${tile(k)}<span class="nm">${n}</span><span class="v">${m} ${L('min', 'मिनट')}</span><span class="tr"><i class="${s ? 'study' : ''}" style="width:${m / 40 * 100}%"></i></span></div>`).join('')}
      </div></section>

      <h2 class="section-t">${L('This week', 'इस हफ़्ते')}</h2>
      <section class="panel"><div class="week" role="img" aria-label="${L('Minutes per day this week', 'इस हफ़्ते रोज़ के मिनट')}">
        ${[[L('Th', 'गु'), 70], [L('Fr', 'शु'), 85], [L('Sa', 'श'), 95], [L('Su', 'र'), 60], [L('Mo', 'सो'), 0], [L('Tu', 'मं'), 90], [L('We', 'बु'), 80, 1]]
          .map(([d, m, t]) => `<div class="d ${t ? 'today' : ''}"><i class="${m ? '' : 'off'}" style="height:${m ? m * 0.78 : 10}px"></i><span>${d}</span></div>`).join('')}
      </div><p class="sub" style="margin:2px 0 12px;font-size:13.5px;line-height:20px;color:var(--ink-2)">${L('Monday: the computer stayed off.', 'सोमवार: कंप्यूटर बंद रहा।')}</p></section>

      <h2 class="section-t">${L('Aarav’s rules', 'आरव के नियम')}</h2>
      <section class="panel">
        <div class="row"><div class="t">${L('School days, 4 pm to 8:30 pm', 'स्कूल के दिन, शाम 4 से रात 8:30')}<small>${L('Monday to Saturday', 'सोमवार से शनिवार')}</small></div><button class="act">${L('Change', 'बदलें')}</button></div>
        <div class="row"><div class="t">${L('Up to 1 hour 20 minutes a day', 'रोज़ ज़्यादा से ज़्यादा 1 घंटा 20 मिनट')}</div><button class="act">${L('Change', 'बदलें')}</button></div>
        <div class="row"><div class="t">${L('Wikipedia, 30 minutes a day', 'विकिपीडिया, रोज़ 30 मिनट')}</div><button class="act">${L('Change', 'बदलें')}</button></div>
      </section>
    </main>
    ${bar()}
  </div>`;

  S.rules = () => {
    const days = [[L('Mon', 'सोम'), 1], [L('Tue', 'मंगल'), 1], [L('Wed', 'बुध'), 1], [L('Thu', 'गुरु'), 1], [L('Fri', 'शुक्र'), 1], [L('Sat', 'शनि'), 1], [L('Sun', 'रवि'), 0]];
    return `<div class="phone">${status}
    ${top(L('Aarav’s rules', 'आरव के नियम'), '', { back: true, right: `<span class="qstep" aria-label="${L('Question 2 of 4', '4 में से सवाल 2')}"><i class="on"></i><i class="on"></i><i></i><i></i></span>` })}
    <main class="feed" style="gap:18px;padding-bottom:150px">
      <div class="say"><span class="who">${logo()}</span><div class="body"><p class="small" style="margin:0;color:var(--ink-2)">${L('How long each day?', 'रोज़ कितनी देर?')}</p></div></div>
      <div class="me" style="margin-top:-10px"><span class="bub">${L('1 hour 20 minutes', '1 घंटा 20 मिनट')}</span></div>

      <div style="display:flex;gap:12px;align-items:flex-start">
        <h2 class="ask" style="flex:1">${L('On school days, when may Aarav use the computer?', 'स्कूल के दिनों में आरव कंप्यूटर कब चला सकता है?')}</h2>
        <button class="play sm ghost" style="margin-top:2px" aria-label="${L('Hear the question', 'सवाल सुनें')}">${I('play')}</button>
      </div>

      <div class="chips" role="radiogroup">
        <button class="chip sel noicon" role="radio" aria-checked="true">${L('After school', 'स्कूल के बाद')}</button>
        <button class="chip noicon" role="radio" aria-checked="false">${L('Evening only', 'सिर्फ़ शाम को')}</button>
        <button class="chip noicon" role="radio" aria-checked="false">${L('Morning too', 'सुबह भी')}</button>
      </div>

      <section class="picker" aria-label="${L('Time picker', 'समय चुनें')}">
        <div class="read"><span class="w">${L('from', '')}</span><span class="tm">${L('4:00<span class="ap">pm</span>', '<span class="ap">शाम</span> 4:00')}</span><span class="w">${L('to', 'से')}</span><span class="tm">${L('8:30<span class="ap">pm</span>', '<span class="ap">रात</span> 8:30')}</span>${hi ? '<span class="w">तक</span>' : ''}</div>
        <div class="total">${L('1 hour 20 minutes, any time in these 4½ hours', 'साढ़े 4 घंटे में कभी भी, कुल 1 घंटा 20 मिनट')}</div>
        <div class="dial">
          <span class="sky" style="left:0">${I('sun')}</span><span class="sky" style="right:0">${I('moon')}</span>
          <span class="tr"></span><span class="sel" style="left:${pct(16)};width:calc(${pct(20.5)} - ${pct(16)})"></span>
          <button class="h" style="left:${pct(16)}" aria-label="${L('Start, 4 pm', 'शुरू, शाम 4')}"></button>
          <button class="h" style="left:${pct(20.5)}" aria-label="${L('End, 8:30 pm', 'अंत, रात 8:30')}"></button>
          <span class="tk" style="left:${pct(6)};transform:none">${L('6 am', 'सुबह 6')}</span><span class="tk" style="left:${pct(12)}">${L('Noon', '12')}</span><span class="tk" style="left:${pct(18)}">${L('6 pm', 'शाम 6')}</span><span class="tk" style="right:0;transform:none">${L('11 pm', 'रात 11')}</span>
        </div>
      </section>

      <div>
        <p class="small" style="margin:0 0 10px;color:var(--ink-2);font-size:15px">${L('Which days are school days?', 'स्कूल किन दिनों खुलता है?')}</p>
        <div class="chips days">${days.map(([d, on]) => `<button class="chip ${on ? 'sel' : 'quiet'}" aria-pressed="${!!on}">${d}</button>`).join('')}</div>
      </div>
    </main>
    <div class="foot" style="position:fixed;left:0;right:0;bottom:0;background:linear-gradient(to top,var(--canvas) 80%,transparent);padding-top:22px">
      <div style="display:flex;gap:8px"><button class="btn line2" style="width:auto;flex:none;padding:0 18px" aria-label="${L('Say it instead', 'बोलकर बताएँ')}">${I('mic')}</button><button class="btn">${L('Keep this', 'यही रखें')}</button></div>
    </div>
  </div>`;
  };

  S.apps = () => {
    const rows = [
      ['books', L('Books', 'किताबें'), 40, L('No limit', 'बिना सीमा')],
      ['ask', L('Ask', 'सवाल पूछें'), 15, L('No limit', 'बिना सीमा')],
      ['wiki', L('Wikipedia', 'विकिपीडिया'), 20, L('30 min', '30 मिनट'), true],
      ['code', L('Coding', 'कोडिंग'), 5, L('1 hour', '1 घंटा')],
      ['calc', L('Calculator', 'कैलकुलेटर'), 0, L('No limit', 'बिना सीमा')],
    ];
    return `<div class="phone">${status}
    ${top(L('Time for each app', 'हर ऐप का समय'), L('Aarav', 'आरव'), { back: true })}
    <main class="feed" style="padding-bottom:150px;gap:18px">
      <div class="say"><span class="who">${logo()}</span><div class="body">
        <p>${L('How long on each app, every day? Aarav’s whole day stays 1 hour 20 minutes.', 'किस ऐप पर रोज़ कितनी देर? आरव का पूरा समय 1 घंटा 20 मिनट ही रहेगा।')}</p>
      </div></div>
      <section class="panel">
        ${rows.map(([k, n, m, v, edited]) => `
          <div class="row">${tile(k)}<div class="t">${n}<small>${m ? L(`${m} min today`, `आज ${m} मिनट`) : L('Not today', 'आज नहीं')}</small></div>
            <div class="step ${edited ? 'edited' : ''}">
              <button aria-label="${L('Less', 'कम')}">${I('minus')}</button>
              <span class="v ${v === L('No limit', 'बिना सीमा') ? 'none' : ''}">${v}</span>
              <button aria-label="${L('More', 'ज़्यादा')}">${I('plus')}</button>
            </div></div>`).join('')}
      </section>
      <div class="say"><span class="who">${logo()}</span><div class="body">
        <p class="small" style="margin:0">${L('Wikipedia can also be kept for holidays only.', 'विकिपीडिया को सिर्फ़ छुट्टी के दिन के लिए भी रख सकते हैं।')}</p>
        <div class="chips"><button class="chip noicon">${L('Holidays only', 'सिर्फ़ छुट्टी के दिन')}</button><button class="chip quiet noicon sel" style="color:var(--neel)">${L('Any time', 'कभी भी')}</button></div>
      </div></div>
      <p class="small" style="margin:0 4px;color:var(--ink-3);font-size:14px;line-height:21px">${L('The browser has no limit of its own. Its time counts in Aarav’s day.', 'ब्राउज़र की अलग सीमा नहीं है। उसका समय आरव के पूरे दिन में गिना जाता है।')}</p>
    </main>
    <div class="foot" style="position:fixed;left:0;right:0;bottom:0;background:linear-gradient(to top,var(--canvas) 80%,transparent);padding-top:22px">
      <button class="btn">${L('Send to the computer', 'कंप्यूटर पर भेजें')}</button>
      <p class="sub" style="margin:2px 0 0;text-align:center;color:var(--ink-2);font-size:13.5px">${L('The computer picks it up within 5 minutes.', 'कंप्यूटर 5 मिनट में ले लेगा।')}</p>
    </div>
  </div>`;
  };

  S.confirm = () => `<div class="phone" aria-hidden="true">${status}${homeFeed(false)}${bar()}</div>
    <div class="scrim"></div>
    <section class="sheet" role="dialog" aria-modal="true" aria-labelledby="ct">
      <div class="grab"></div>
      <div class="big-ico">${I('lock')}</div>
      <h2 id="ct">${L('Lock Aarav’s computer now?', 'आरव का कंप्यूटर अभी लॉक करें?')}</h2>
      <p>${L('The computer stays on. Aarav will see this:', 'कंप्यूटर बंद नहीं होगा। आरव को यह दिखेगा:')}</p>
      <div class="preview"><span class="scr">${I('lock')}</span><span class="txt"><b>${L('Locked by your guardian', 'आपके अभिभावक ने लॉक किया है')}</b>${L('No countdown. It stays locked until you unlock it.', 'कोई उलटी गिनती नहीं। आप खोलेंगे तब खुलेगा।')}</span></div>
      <p style="font-size:14.5px">${L('Unlock it from here any time, or with your PIN on the computer.', 'आप यहीं से कभी भी खोल सकते हैं, या कंप्यूटर पर अपने PIN से।')}</p>
      <div class="stack" style="margin-top:16px">
        <button class="btn danger">${I('lock')}${L('Yes, lock now', 'हाँ, अभी लॉक करें')}</button>
        <button class="btn line2">${L('Don’t lock', 'रहने दें')}</button>
      </div>
    </section>`;

  S.letter = () => `<div class="phone">${status}
    ${top(L('Sunday letter', 'रविवार की चिट्ठी'), L('13 to 19 December', '13 से 19 दिसंबर'), { back: true, right: `<button class="round" aria-label="${L('Send to family', 'परिवार को भेजें')}">${I('share')}</button>` })}
    <main class="feed" style="gap:16px">
      ${listen('1:10', 0, false, L('Listen to the letter', 'चिट्ठी सुनें'))}
      <article class="letter">
        <p class="date">${L('Sunday, 20 December', 'रविवार, 20 दिसंबर')}</p>
        <p>${L('Dear Sunita ji,', 'प्रिय सुनीता जी,')}</p>
        <p>${L('This week Aarav used the computer for 8 hours 10 minutes, 40 minutes more than last week. Most of it was in his books.', 'इस हफ़्ते आरव ने 8 घंटे 10 मिनट कंप्यूटर चलाया, पिछले हफ़्ते से 40 मिनट ज़्यादा। ज़्यादातर समय किताबों में गया।')}</p>
        <div class="mini">
          <div class="c"><div class="n"><span class="av">${L('A', 'आ')}</span>${L('Aarav', 'आरव')}</div><div class="big">${L('8 hours 10 minutes', '8 घंटे 10 मिनट')}</div><div class="delta">${L('40 min more', '40 मिनट ज़्यादा')}</div><div class="wk">${[70, 85, 95, 60, 6, 90, 80].map((h) => `<i style="height:${Math.max(3, h * 0.44)}px"></i>`).join('')}</div></div>
          <div class="c"><div class="n"><span class="av h">${L('M', 'मी')}</span>${L('Meera', 'मीरा')}</div><div class="big">${L('4 hours 20 minutes', '4 घंटे 20 मिनट')}</div><div class="delta dn">${L('15 min less', '15 मिनट कम')}</div><div class="wk">${[45, 40, 50, 45, 6, 45, 35].map((h) => `<i style="height:${Math.max(3, h * 0.44)}px"></i>`).join('')}</div></div>
        </div>
        <p>${L('Meera used the computer for 4 hours 20 minutes. On Monday the computer stayed off, so that day is empty. That is all right.', 'मीरा ने 4 घंटे 20 मिनट कंप्यूटर चलाया। सोमवार को कंप्यूटर बंद रहा, इसलिए वह दिन खाली है। कोई बात नहीं।')}</p>
        <div class="todo"><div class="k">${L('One thing for this week', 'इस हफ़्ते एक काम')}</div><p>${L('One evening, ask Aarav what new thing he read. Ten minutes is enough.', 'किसी शाम आरव से पूछें कि उसने किताब में क्या नया पढ़ा। 10 मिनट काफ़ी हैं।')}</p></div>
        <p class="sign">${L('From Khoj, on the home computer', 'घर के कंप्यूटर से, खोज')}</p>
      </article>
      <div class="chips"><button class="chip">${I('share')}${L('Send to family', 'परिवार को भेजें')}</button><button class="chip">${I('rules')}${L('Change next week’s rules', 'अगले हफ़्ते के नियम')}</button></div>
    </main>
  </div>`;

  S.help = () => `<div class="phone">${status}
    ${top(L('Help', 'मदद'), L('Read or listen', 'पढ़ें या सुनें'), { back: true })}
    <main class="feed" style="gap:18px">
      <div class="say"><span class="who">${logo()}</span><div class="body"><p>${L('Ask anything. Say it, or pick one below.', 'कुछ भी पूछें। बोलकर, या नीचे से चुनकर।')}</p></div></div>
      <section class="panel">
        ${[[L('How do I give more time?', 'समय कैसे बढ़ाएँ?'), '0:20'], [L('How do I link a computer?', 'कंप्यूटर कैसे जोड़ें?'), '0:35'], [L('The computer is locked and my child is stuck', 'कंप्यूटर लॉक है, बच्चा अटक गया'), '0:25'], [L('I forgot the PIN', 'PIN भूल गए'), '0:30']]
          .map(([q, d]) => `<div class="qa"><button class="play sm ghost" aria-label="${L('Listen', 'सुनें')}">${I('play')}</button><div class="t">${q}<small>${L(`Listen, ${d}`, `सुनें, ${d}`)}</small></div>${I('next')}</div>`).join('')}
      </section>
      <section class="promise">
        <h3>${L('What you see here, and what you never see', 'यहाँ आपको क्या दिखता है, और क्या कभी नहीं')}</h3>
        <ul>
          <li>${I('check')}${L('How long each child used the computer, each day and each app', 'हर बच्चे ने रोज़ और हर ऐप पर कितनी देर चलाया')}</li>
          <li>${I('check')}${L('When your child asks for help on the computer', 'जब बच्चा कंप्यूटर पर मदद माँगे')}</li>
          <li class="no">${I('eyeoff')}${L('Never the websites, the screen or messages', 'वेबसाइट, स्क्रीन या बातें, कभी नहीं')}</li>
        </ul>
      </section>
      <div class="lines">
        <a href="#"><b>1930</b><span>${L('Cyber fraud helpline', 'साइबर धोखाधड़ी हेल्पलाइन')}</span></a>
        <a href="#"><b>14416</b><span>${L('Tele-MANAS, someone to talk to', 'टेली-मानस, किसी से बात करें')}</span></a>
      </div>
    </main>
  </div>`;

  const emptyArt = `<svg viewBox="0 0 220 150" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
    <rect x="18" y="14" width="124" height="82" rx="10" style="fill:var(--paper)"/><path d="M62 130h36M80 96v34"/>
    <g transform="translate(56 30)" style="fill:var(--ink);stroke:none" opacity=".85"><rect width="14" height="14" rx="2"/><rect x="34" width="14" height="14" rx="2"/><rect y="34" width="14" height="14" rx="2"/><rect x="20" y="20" width="8" height="8"/><rect x="34" y="34" width="6" height="6"/><rect x="42" y="42" width="6" height="6"/></g>
    <rect x="150" y="50" width="52" height="94" rx="10" style="fill:var(--paper)"/><path d="M168 58h16"/>
    <path d="M160 78l6-6M192 78l-6-6M160 110l6 6M192 110l-6 6" style="stroke:var(--sui)" stroke-width="3"/>
    <path d="M143 55c4-8 8-12 14-14" stroke-dasharray="2 5" style="stroke:var(--ink-3)"/></svg>`;

  S.empty = () => `<div class="phone">${status}
    ${top(L('Namaste', 'नमस्ते'), L('Nothing linked yet', 'अभी कुछ नहीं जुड़ा'), { right: langPill })}
    <main class="feed" style="padding-bottom:24px">
      <div class="empty-art">${emptyArt}</div>
      <div class="say"><span class="who">${logo()}</span><div class="body">
        <p>${L('No computer is linked yet. Once it is, your child’s day will be here every evening.', 'अभी कोई कंप्यूटर नहीं जुड़ा है। जुड़ने के बाद हर शाम यहाँ बच्चे का दिन मिलेगा।')}</p>
        <p class="small">${L('It takes about a minute.', 'बस एक मिनट लगेगा।')}</p>
      </div></div>
      <ol class="steps" style="margin:0 4px">
        <li>${L('Turn on the computer.', 'कंप्यूटर चालू करें।')}</li>
        <li>${L('Open Settings and choose “Link a parent’s phone”.', 'सेटिंग खोलें और “अभिभावक का फ़ोन जोड़ें” चुनें।')}</li>
        <li>${L('Tap the button below and point your phone at the code.', 'नीचे का बटन दबाएँ और फ़ोन को कोड की ओर करें।')}</li>
      </ol>
    </main>
    <div class="foot stack"><button class="btn">${I('qr')}${L('Scan the code', 'कोड स्कैन करें')}</button><button class="btn ghost">${I('play')}${L('Listen to how', 'तरीका सुनें')}</button></div>
  </div>`;

  S.error = () => `<div class="phone">${status}
    ${homeTop}
    <main class="feed" style="gap:18px">
      <div class="banner" role="status">${I('off')}<div><p>${L('No internet on this phone.', 'इस फ़ोन पर इंटरनेट नहीं है।')}</p><small>${L('You are seeing the news from 6:12.', 'आप 6:12 बजे तक की खबर देख रहे हैं।')}</small></div><button class="act">${L('Try again', 'फिर देखें')}</button></div>
      ${aaravNote({ chips: false, strip: false, meta: L('Class 7, as of 6:12', 'कक्षा 7, 6:12 बजे तक') })}
      <div class="me failed"><span class="bub">${L('Give 30 more minutes', '30 मिनट और दें')}</span><br>
        <span class="state bad">${I('warn')}${L('Did not reach it. The computer was off for 10 minutes.', 'नहीं पहुँचा। कंप्यूटर 10 मिनट तक बंद रहा।')}</span></div>
      <div class="chips" style="justify-content:flex-end;margin-top:-10px"><button class="chip noicon">${L('Send again', 'फिर भेजें')}</button></div>
      <div class="me waiting"><span class="bub">${L('Lock now', 'अभी लॉक करें')}</span><br>
        <span class="state wait">${I('clock')}${L('Waiting for the computer. We keep trying for 10 minutes.', 'कंप्यूटर का इंतज़ार है। 10 मिनट तक भेजते रहेंगे।')}</span></div>
    </main>
    ${bar()}
  </div>`;

  S.whatsapp = () => `<div class="phone">${status}
    <p class="concept-tag" style="margin-top:6px"><b>${L('Concept, not built yet.', 'सिर्फ़ विचार, अभी बना नहीं।')}</b> ${L('If you turn it on, the same evening note arrives on WhatsApp at 7. Tap a reply, no app needed.', 'अगर आप चालू करें, तो यही शाम का हाल शाम 7 बजे WhatsApp पर आए। जवाब के लिए बस बटन दबाएँ, ऐप की ज़रूरत नहीं।')}</p>
    <div style="height:10px"></div>
    <div class="chat-top"><span class="round" style="width:36px;height:36px;color:var(--ink-2)">${I('back')}</span>${mark.replace('class="mark"', 'class="mark" style="width:36px;height:36px"')}<div><div class="nm">${L('Khoj', 'खोज')}</div><div class="st">${L('Evening notes', 'शाम का हाल')}</div></div></div>
    <div class="chat">
      <span class="datechip">${L('Today', 'आज')}</span>
      <div class="msg"><div class="vn"><span class="play sm">${I('play')}</span>${wave(26, 0, 7)}</div><div class="tm">0:12 &nbsp; 7:00</div></div>
      <div class="msg"><p>${L('Today Aarav used the computer for <b>1 hour 20 minutes</b>. 15 minutes are left.', 'आज आरव ने <b>1 घंटा 20 मिनट</b> कंप्यूटर चलाया। 15 मिनट बाकी हैं।')}</p><div class="tm">7:00</div></div>
      <div class="msg-btns"><span>${L('Give 30 more minutes', '30 मिनट और दें')}</span><span>${L('Lock now', 'अभी लॉक करें')}</span><span>${L('All fine', 'सब ठीक है')}</span></div>
      <div class="msg mine"><p>${L('Give 30 more minutes', '30 मिनट और दें')}</p><div class="tm">7:02</div></div>
      <div class="msg"><p>${L('Done. Aarav now has 45 minutes.', 'हो गया। आरव के पास अब 45 मिनट हैं।')}</p><div class="tm">7:02</div></div>
    </div>
  </div>`;

  S.desktop = () => `<div class="desk">
    <aside class="rail">
      <div class="brand">${mark}${L('Khoj', 'खोज')}</div>
      <button class="it on">${I('home')}${L('Today', 'आज')}</button>
      <button class="it">${I('letter')}${L('Letters', 'चिट्ठियाँ')}</button>
      <button class="it">${I('rules')}${L('Rules', 'नियम')}</button>
      <button class="it">${I('pc')}${L('Computers', 'कंप्यूटर')}</button>
      <button class="it">${I('help')}${L('Help', 'मदद')}</button>
      <span class="spacer"></span>
      <button class="mic">${I('mic')}${L('Say it', 'बोलकर कहें')}</button>
    </aside>
    <main class="mid">
      ${top(L('Namaste, Sunita ji', 'नमस्ते, सुनीता जी'), L('Wednesday evening, 6:40', 'बुधवार शाम, 6:40'), { right: langPill }).replace('<header class="top">', '<header class="top" style="padding:0">').replace(mark, '')}
      ${aaravNote({ reading: true, sel: true })}
      ${meeraNote()}
      ${weekendAsk}
    </main>
    <aside class="side-p">
      <h2>${L('Aarav, right now', 'आरव, अभी')}</h2>
      <section class="panel" style="padding:14px 16px">
        ${day(16, 20.5, 18.67, L('School day: 4 pm to 8:30 pm', 'स्कूल का दिन: शाम 4 से रात 8:30'), L('15 min left', '15 मिनट बाकी'))}
      </section>
      <div class="chips">
        <button class="chip">${I('more')}${L('15 more min', '15 मिनट और')}</button>
        <button class="chip">${I('more')}${L('1 more hour', '1 घंटा और')}</button>
        <button class="chip">${I('net')}${L('Pause internet', 'इंटरनेट रोकें')}</button>
      </div>
      <div class="me"><span class="bub">${L('Give 15 more minutes', '15 मिनट और दें')}</span><br><span class="state ok">${I('check')}${L('Done on the computer at 5:10', '5:10 बजे कंप्यूटर पर हो गया')}</span></div>
      <section class="panel"><div class="bars">
        ${[['books', L('Books', 'किताबें'), 40, 1], ['ask', L('Ask', 'सवाल पूछें'), 15, 1], ['wiki', L('Wikipedia', 'विकिपीडिया'), 20, 0], ['code', L('Coding', 'कोडिंग'), 5, 0]]
          .map(([k, n, m, s]) => `<div class="b">${tile(k)}<span class="nm">${n}</span><span class="v">${m} ${L('min', 'मिनट')}</span><span class="tr"><i class="${s ? 'study' : ''}" style="width:${m / 40 * 100}%"></i></span></div>`).join('')}
      </div></section>
    </aside>
  </div>`;

  document.title = `Baatcheet: ${screen} (${root.lang}, ${root.dataset.theme})`;
  document.body.innerHTML = (S[screen] || S.home)();
})();
