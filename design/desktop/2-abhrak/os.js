// Abhrak mockup shell. Each page sets <html data-screen lang data-theme [data-wallpaper] [data-fx]>.
// Icons, app tiles, the Khoj logo and wallpapers come from web/www/shared (linked here as ./shared),
// the same files the OS ships.
(async function () {
  const html = document.documentElement;
  const screen = html.dataset.screen || 'desktop';
  const hi = html.lang === 'hi';
  const theme = html.dataset.theme === 'dark' ? 'dark' : 'light';
  const t = (en, h) => (hi ? h : en);
  const small = innerWidth < 1200;

  const [apps, icons] = await Promise.all(['shared/apps.svg', 'shared/icons.svg'].map((u) => fetch(u).then((r) => r.text())));
  const sprites = `<div style="position:absolute;width:0;height:0;overflow:hidden" aria-hidden="true">${apps}${icons.replace('<svg ', '<svg width="0" height="0" ')}</div>`;

  const ic = (n, cls = '') => `<svg class="ic ${cls}" viewBox="0 0 24 24" aria-hidden="true"><use href="#${n}"/></svg>`;
  const tile = (k, px = 28) => `<svg class="tile" style="width:${px}px;height:${px}px" aria-hidden="true"><use href="#app-${k}${px <= 24 ? '-s' : ''}"/></svg>`;
  const wp = (name) => `<img class="wallpaper" alt="" src="shared/wallpapers/${name || html.dataset.wallpaper || 'sahyadri'}-${theme}.svg">`;
  const ring = (pct, sz, sw, track = 'currentColor', col = 'var(--needle)') => {
    const r = (sz - sw) / 2, c = 2 * Math.PI * r;
    return `<svg class="ring" viewBox="0 0 ${sz} ${sz}" width="${sz}" height="${sz}" aria-hidden="true"><circle cx="${sz / 2}" cy="${sz / 2}" r="${r}" fill="none" stroke="${track}" stroke-opacity=".16" stroke-width="${sw}"/><circle cx="${sz / 2}" cy="${sz / 2}" r="${r}" fill="none" stroke="${col}" stroke-width="${sw}" stroke-linecap="round" stroke-dasharray="${(c * pct).toFixed(2)} ${c.toFixed(2)}" transform="rotate(-90 ${sz / 2} ${sz / 2})"/></svg>`;
  };
  // Start: the one-colour compass symbol in Neel (icons.svg#khoj). The full-colour disc is the Browser.
  const mark = (px) => `<svg class="ic mark" viewBox="0 0 256 256" style="width:${px}px;height:${px}px" aria-hidden="true"><use href="#khoj"/></svg>`;
  const tring = (pct, sz, sw, col) => `<span class="tring">${ring(pct, sz, sw, 'currentColor', col)}${ic('hourglass')}</span>`;

  // Book covers, drawn like NCERT covers: a colour field, a motif and the title.
  const COV = {
    sci: ['#FFB45E', '#E06A2C', t('Science', 'विज्ञान'), 'atom'], math: ['#5B8DEF', '#2547A8', t('Mathematics', 'गणित'), 'tri'],
    honey: ['#FFD45C', '#E39B12', 'Honeycomb', 'hex'], alien: ['#7ED7C1', '#1F8A78', 'An Alien Hand', 'star'],
    vasant: ['#FF8A8A', '#C93A52', 'वसंत भाग 2', 'leaf'], mbh: ['#C9A06B', '#80552B', 'बाल महाभारत कथा', 'wheel'],
    past: ['#B99CF2', '#6A44C2', t('Our Pasts II', 'हमारे अतीत II'), 'arch'], spl: ['#8FC5F2', '#2D74B8', t('Social and Political Life II', 'सामाजिक एवं राजनैतिक जीवन II'), 'people'],
    env: ['#8EDB8A', '#2E8B3E', t('Our Environment', 'हमारा पर्यावरण'), 'hill'], durva: ['#F7A6C8', '#B84378', 'दूर्वा भाग 2', 'leaf'],
  };
  let covN = 0;
  function cover(k, cls = 'cover') {
    const [a, b, title, motif] = COV[k]; const id = `cv${covN++}`;
    const words = title.split(' '); const lines = []; let cur = '';
    for (const w of words) { if ((cur + ' ' + w).trim().length > 11 && cur) { lines.push(cur); cur = w; } else cur = (cur + ' ' + w).trim(); }
    lines.push(cur);
    const m = {
      atom: '<ellipse cx="60" cy="98" rx="30" ry="11" fill="none" stroke="#fff" stroke-opacity=".7" stroke-width="2.4"/><ellipse cx="60" cy="98" rx="30" ry="11" fill="none" stroke="#fff" stroke-opacity=".7" stroke-width="2.4" transform="rotate(60 60 98)"/><ellipse cx="60" cy="98" rx="30" ry="11" fill="none" stroke="#fff" stroke-opacity=".7" stroke-width="2.4" transform="rotate(-60 60 98)"/><circle cx="60" cy="98" r="5" fill="#fff"/>',
      tri: '<path d="M30 124 60 70 90 124z" fill="none" stroke="#fff" stroke-opacity=".75" stroke-width="2.6"/><circle cx="60" cy="106" r="12" fill="#fff" fill-opacity=".35"/>',
      hex: '<path d="M60 70l20 11.5v23L60 116l-20-11.5v-23z" fill="#fff" fill-opacity=".35"/><path d="M38 108l14 8v16l-14 8-14-8v-16z M82 108l14 8v16l-14 8-14-8v-16z" fill="#fff" fill-opacity=".22"/>',
      star: '<path d="M60 70l7 18 19 1-15 12 5 19-16-10-16 10 5-19-15-12 19-1z" fill="#fff" fill-opacity=".55"/>',
      leaf: '<path d="M60 128C36 110 38 82 60 68c22 14 24 42 0 60z" fill="#fff" fill-opacity=".45"/><path d="M60 72v54" stroke="#fff" stroke-opacity=".7" stroke-width="2"/>',
      wheel: '<circle cx="60" cy="100" r="26" fill="none" stroke="#fff" stroke-opacity=".7" stroke-width="2.6"/><path d="M60 74v52M34 100h52M42 82l36 36M78 82l-36 36" stroke="#fff" stroke-opacity=".5" stroke-width="1.8"/>',
      arch: '<path d="M34 128V96a26 26 0 0 1 52 0v32" fill="none" stroke="#fff" stroke-opacity=".7" stroke-width="3"/><path d="M46 128V100a14 14 0 0 1 28 0v28" fill="#fff" fill-opacity=".28"/>',
      people: '<circle cx="46" cy="90" r="8" fill="#fff" fill-opacity=".6"/><circle cx="74" cy="90" r="8" fill="#fff" fill-opacity=".6"/><path d="M30 124c2-14 8-22 16-22s14 8 16 22M58 124c2-14 8-22 16-22s14 8 16 22" fill="#fff" fill-opacity=".4"/>',
      hill: '<path d="M14 130 44 92l18 18 16-24 28 44z" fill="#fff" fill-opacity=".45"/><circle cx="84" cy="80" r="8" fill="#fff" fill-opacity=".7"/>',
    }[motif];
    return `<svg class="${cls}" viewBox="0 0 120 160" preserveAspectRatio="xMidYMid slice" aria-hidden="true"><defs><linearGradient id="${id}" x1="0" y1="0" x2=".5" y2="1"><stop offset="0" stop-color="${a}"/><stop offset="1" stop-color="${b}"/></linearGradient></defs><rect width="120" height="160" fill="url(#${id})"/><rect width="7" height="160" fill="#000" fill-opacity=".14"/><rect x="7" width="1.5" height="160" fill="#fff" fill-opacity=".25"/>${m}${lines.map((l, i) => `<text x="64" y="${26 + i * 15}" text-anchor="middle" font-family="Noto Sans, Noto Sans Devanagari" font-size="${lines.length > 2 ? 11.5 : 13.5}" font-weight="600" fill="#fff">${l}</text>`).join('')}<text x="64" y="150" text-anchor="middle" font-family="Noto Sans, Noto Sans Devanagari" font-size="10" fill="#fff" fill-opacity=".85">${t('Class 7', 'कक्षा 7')}</text></svg>`;
  }

  // ---------- strings ----------
  const N = { browser: t('Browser', 'ब्राउज़र'), books: t('Books', 'किताबें'), ask: t('Ask', 'पूछें'), wiki: t('Wikipedia', 'विकिपीडिया'), python: t('Python', 'पाइथन'), blocks: t('Blocks', 'ब्लॉक्स'), files: t('Files', 'फ़ाइलें'), settings: t('Settings', 'सेटिंग्स'), calc: t('Calculator', 'कैलकुलेटर'), notes: t('Notes', 'नोट्स'), atlas: t('Atlas', 'एटलस'), typing: t('Typing', 'टाइपिंग') };
  const NAME = t('Meera Sharma', 'मीरा शर्मा');
  const CLASS = t('Class 7', 'कक्षा 7');

  // ---------- taskbar ----------
  const pinned = ['browser', 'books', 'ask', 'wiki', 'python', 'blocks', 'files', 'settings', 'calc', 'notes'];
  function taskbar(o = {}) {
    const running = o.running || [];
    let c = `<button class="tb-btn launcher ${o.start ? 'pressed' : ''}">${mark(24)}</button>`;
    for (const k of pinned) {
      const f = o.focused === k, r = f || running.includes(k);
      c += `<button class="tb-btn ${f ? 'focused' : ''}">${tile(k, 28)}${r ? '<i class="run"></i>' : ''}</button>`;
    }
    return `<nav class="taskbar"><div class="tb-center">${c}</div><div class="tb-right">
      <button class="tray-btn timer num">${tring(0.53, 24, 2.5)}1:20</button>
      <button class="tray-btn"><span class="lang-pill">${t('EN', 'हि')}</span></button>
      <button class="tray-btn tray-group ${o.qs ? 'active' : ''}">${ic('wifi')}${ic('volume')}${ic('battery-70')}</button>
      <button class="clock num ${o.nc ? 'active' : ''}"><span>${t('4:35 pm', 'शाम 4:35')}</span><span>${t('Tue, 14 Jul<span class="yr"> 2026</span>', 'मंगल, 14 जुलाई')}</span></button>
      <button class="bell">${ic('bell')}<i>3</i></button></div></nav>`;
  }
  const caps = (hov) => `<div class="caps"><button class="${hov === 'min' ? 'hover' : ''}">${ic('minimize')}</button><button class="${hov === 'max' ? 'hover' : ''}">${ic('maximize')}</button><button class="close ${hov === 'close' ? 'hover' : ''}">${ic('close')}</button></div>`;
  const win = (k, title, body, st, cls = '', extra = '') => `<section class="win ${cls}" style="${st}"><header class="titlebar">${tile(k, 16)}<span class="t">${title}</span>${extra}${caps()}</header><div class="win-body">${body}</div></section>`;

  // ---------- Books (reading view) ----------
  const B = {
    crumb: [t('Science, Class 7', 'विज्ञान, कक्षा 7'), t('Chapter 4: Heat', 'अध्याय 4: ऊष्मा')], q: t('conduct', 'चालन'), of: t('2 of 5', '5 में से 2'),
    resHead: t('5 results', '5 परिणाम'), resSub: t('in this book', 'इस किताब में'),
    res: hi
      ? [['4.1 गरम और ठंडा', 'पृ. 41', 'गरम दूध में रखे चम्मच से पता चलता है कि <mark>चालन</mark> कैसे होता है।'], ['4.4 ऊष्मा का स्थानांतरण', 'पृ. 45', 'ठोस में ऊष्मा का इस तरह जाना <mark>चालन</mark> कहलाता है।'], ['4.4 ऊष्मा का स्थानांतरण', 'पृ. 46', 'स्टील और ताँबे में <mark>चालन</mark> जल्दी होता है।'], ['4.4 ऊष्मा का स्थानांतरण', 'पृ. 47', '<mark>चालन</mark> के उलट, संवहन में पानी खुद ऊपर-नीचे होता है।'], ['अभ्यास', 'पृ. 55', '<mark>चालन</mark> के दो उदाहरण अपने घर से लिखिए।']]
      : [['4.1 Hot and cold', 'p. 41', 'A spoon in hot milk shows how heat moves by <mark>conduct</mark>ion.'], ['4.4 Transfer of heat', 'p. 45', 'This way of moving heat through a solid is called <mark>conduct</mark>ion.'], ['4.4 Transfer of heat', 'p. 46', 'Steel and copper are good <mark>conduct</mark>ors of heat.'], ['4.4 Transfer of heat', 'p. 47', 'Unlike <mark>conduct</mark>ion, in convection the water itself moves.'], ['Exercises', 'p. 55', 'Name two good <mark>conduct</mark>ors and two poor <mark>conduct</mark>ors.']],
    head: [t('Science', 'विज्ञान'), t('Heat', 'ऊष्मा')], h: t('4.4 Transfer of heat', '4.4 ऊष्मा का स्थानांतरण'),
    p1: t('Leave a steel spoon in a cup of hot tea and, after a while, the handle feels warm too. Heat has moved from the hot end of the spoon to the cold end. This way of moving heat through a solid, from one particle to the next, is called <mark class="now">conduct</mark>ion.',
      'गरम चाय के कप में स्टील का चम्मच छोड़ दें, तो थोड़ी देर में उसका हत्था भी गरम लगने लगता है। ऊष्मा चम्मच के गरम सिरे से ठंडे सिरे तक पहुँच गई है। ठोस में ऊष्मा का एक कण से अगले कण तक इस तरह जाना <mark class="now">चालन</mark> कहलाता है।'),
    act: t('Activity 4.6', 'क्रियाकलाप 4.6'), actP: t('Stick a few pins to a metal strip with wax and heat one end over a candle. Watch what happens to the pins.', 'धातु की एक पट्टी पर मोम से कुछ पिनें चिपकाइए और उसका एक सिरा मोमबत्ती पर गरम कीजिए। देखिए पिनों का क्या होता है।'),
    fig: t('Fig. 4.8 The pins fall one by one as heat travels along the strip.', 'चित्र 4.8 ऊष्मा पट्टी में आगे बढ़ती है, तो पिनें एक-एक करके गिरती हैं।'), heat: t('heat travels this way', 'ऊष्मा इस ओर जाती है'),
    p2: t('Materials that let heat pass through them easily, such as steel, copper and aluminium, are good <mark>conduct</mark>ors of heat. Wood, plastic and air are poor <mark>conduct</mark>ors. They are called insulators.',
      'जिन पदार्थों से ऊष्मा आसानी से गुज़रती है, जैसे स्टील, ताँबा और ऐलुमिनियम, वे ऊष्मा के सुचालक हैं। इनमें <mark>चालन</mark> जल्दी होता है। लकड़ी, प्लास्टिक और हवा ऊष्मा के कुचालक हैं।'),
  };
  const figure = `<svg viewBox="0 0 384 100" width="100%" aria-hidden="true">
    <defs><linearGradient id="metal" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#D3DAE5"/><stop offset="1" stop-color="#8590A3"/></linearGradient>
    <linearGradient id="flame" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#FFE38A"/><stop offset="1" stop-color="#F28A1E"/></linearGradient></defs>
    <text x="194" y="13" text-anchor="middle" font-family="Noto Sans, Noto Sans Devanagari" font-size="10.5" fill="#B4581A">${B.heat}</text>
    <path d="M96 20h196" stroke="#D9822B" stroke-width="1.4" stroke-dasharray="3 3"/><path d="M288 16l6 4-6 4" fill="none" stroke="#D9822B" stroke-width="1.4"/>
    <rect x="336" y="26" width="6" height="64" rx="1" fill="#9AA3B2"/><rect x="318" y="88" width="42" height="6" rx="2" fill="#7D8798"/>
    <rect x="44" y="28" width="298" height="6" rx="1.5" fill="url(#metal)"/>
    ${[0, 1, 2, 3, 4, 5].map((i) => { const x = 116 + i * 38; return `<ellipse cx="${x}" cy="36.5" rx="4.2" ry="3" fill="#F1DFAE"/><path d="M${x} 38v18" stroke="#525A69" stroke-width="1.4"/><circle cx="${x}" cy="57" r="1.6" fill="#525A69"/>`; }).join('')}
    <path d="M86 92l13-4" stroke="#525A69" stroke-width="1.4"/><circle cx="99" cy="88" r="1.6" fill="#525A69"/>
    <path d="M64 41c-6 7-7 12-3 16 4 4 9 1 9-4 0-5-4-6-6-12z" fill="url(#flame)"/><path d="M64.5 57v6" stroke="#3A3A3A" stroke-width="1.2"/>
    <rect x="57" y="63" width="15" height="31" rx="2" fill="#F6F3EE" stroke="#D8D1C5"/>
  </svg>`;
  function books(st, cls) {
    const res = B.res.map(([h, p, s], i) => `<div class="res ${i === 1 ? 'sel' : ''}"><b>${h}<small>${p}</small></b>${s}</div>`).join('');
    const body = `<div class="books-tools">
        <button class="icon-btn">${ic('back')}</button><button class="icon-btn">${ic('forward')}</button><button class="icon-btn">${ic('book')}</button>
        <div class="field focus">${ic('search')}<span class="q">${B.q}</span><span class="count num">${B.of}</span><button class="icon-btn" style="width:24px;height:24px">${ic('chevron-up')}</button><button class="icon-btn" style="width:24px;height:24px">${ic('chevron-down')}</button></div>
        <button class="icon-btn">${ic('textsize')}</button><button class="icon-btn">${ic('bookmark')}</button></div>
      <div class="books-main"><div class="results"><h3>${B.resHead} <span>${B.resSub}</span></h3>${res}</div>
        <div class="desk"><article class="paper"><div class="run-head"><span>${B.head[0]}</span><span>${B.head[1]}</span></div>
          <h2>${B.h}</h2><p>${B.p1}</p>
          <div class="activity"><strong>${B.act}</strong><p style="margin:2px 0 4px">${B.actP}</p><figure>${figure}<figcaption>${B.fig}</figcaption></figure></div>
          <p>${B.p2}</p></article></div></div>`;
    return win('books', N.books, body, st, cls, `<span class="crumb">${ic('chevron-right')}${B.crumb[0]}${ic('chevron-right')}${B.crumb[1]}</span>`);
  }

  // ---------- Ask (desktop window) ----------
  function ask(st, cls) {
    const body = `<div class="ask-top"><span class="chip">${CLASS}${ic('chevron-down')}</span><span class="chip">${t('Science', 'विज्ञान')}${ic('chevron-down')}</span><button class="btn sm">${ic('plus')}${t('New question', 'नया सवाल')}</button></div>
      <div class="convo"><div class="q-bubble">${t('Why does a steel spoon get hot when I leave it in tea?', 'चाय में रखा स्टील का चम्मच गरम क्यों हो जाता है?')}</div>
        <div class="answer">${tile('ask', 28)}<div>
          <p>${t('Heat travels up the spoon by <strong>conduction</strong>. The part in the tea gets hot first. Its particles pass the heat to the particles next to them, and so on, all the way to the handle.', 'ऊष्मा चम्मच में <strong>चालन</strong> से ऊपर तक जाती है। चाय में डूबा भाग पहले गरम होता है। उसके कण पास वाले कणों को ऊष्मा देते हैं, और इसी तरह ऊष्मा हत्थे तक पहुँच जाती है।')}</p>
          <p>${t('Steel is a good conductor, so this happens quickly. A wooden or plastic spoon stays cool for longer, because wood and plastic are poor conductors.', 'स्टील ऊष्मा का सुचालक है, इसलिए ऐसा जल्दी होता है। लकड़ी या प्लास्टिक का चम्मच देर तक ठंडा रहता है, क्योंकि ये कुचालक हैं।')}</p>
          <div class="cite">${cover('sci')}<div><small>${t('From your book', 'आपकी किताब से')}</small><b>${t('Science, Class 7', 'विज्ञान, कक्षा 7')}</b><span>${t('Chapter 4, Heat, page 45', 'अध्याय 4, ऊष्मा, पृष्ठ 45')}</span></div><button class="btn sm">${t('Open in Books', 'किताब में खोलें')}</button></div>
          <div class="ans-actions"><button>${ic('volume')}${t('Read aloud', 'सुनें')}</button><button>${ic('copy')}${t('Copy', 'कॉपी करें')}</button><button>${ic('save')}${t('Save to Notes', 'नोट्स में रखें')}</button></div>
        </div></div></div>
      <div class="composer"><div class="row1"><div class="field">${t('Ask a follow-up question', 'आगे का सवाल पूछें')}</div><button class="send">${ic('send')}</button></div><p>${ic('shield')}${t('Answers come from the NCERT books on this computer. No internet needed.', 'जवाब इसी कंप्यूटर पर रखी NCERT किताबों से आते हैं। इंटरनेट नहीं चाहिए।')}</p></div>`;
    return win('ask', N.ask, body, st, cls);
  }

  // ---------- Start ----------
  function start() {
    const order = ['browser', 'books', 'ask', 'wiki', 'python', 'blocks', 'files', 'notes', 'calc', 'atlas', 'typing', 'settings'];
    const hw = [[true, t('Maths: Exercise 4.2, questions 1 to 5', 'गणित: प्रश्नावली 4.2, प्रश्न 1 से 5')], [false, t('Hindi: Lesson 3, कठपुतली, questions 1 to 4', 'हिंदी: पाठ 3, कठपुतली, प्रश्न 1 से 4')], [false, t('Science: read 4.4 Transfer of heat', 'विज्ञान: 4.4 ऊष्मा का स्थानांतरण पढ़ें')]];
    const recent = [['python', 'star_pattern.py', t('Yesterday, 7:40 pm', 'कल, शाम 7:40')], ['notes', t('Photosynthesis notes', 'प्रकाश संश्लेषण के नोट्स'), t('Monday', 'सोमवार')]];
    return `<div class="fly sheet start">
      <div class="start-search"><div class="field">${ic('search')}${t('Search apps, books and answers', 'ऐप, किताबें और जवाब खोजें')}</div></div>
      <div class="start-panes">
        <div class="today layer">
          <div class="pane-h"><h3>${t('Today', 'आज')}</h3><span>${t('Tuesday, 14 July', 'मंगलवार, 14 जुलाई')}</span></div>
          <div class="hero"><div class="arc">${ring(0.53, 88, 7)}<b class="num">1:20<small>${t('hours left', 'घंटे बाकी')}</small></b></div><div><strong>${t('Computer time', 'कंप्यूटर का समय')}</strong><span>${t('Ends at 5:55 pm. Set by your guardian.', 'शाम 5:55 पर खत्म। अभिभावक ने तय किया।')}</span></div></div>
          <div class="cont">${cover('sci')}<div><span>${t('Continue reading', 'पढ़ना जारी रखें')}</span><b>${t('Heat, page 45', 'ऊष्मा, पृष्ठ 45')}</b><div class="bar"><i style="width:40%"></i></div><span style="margin-top:4px">${t('6 of 15 pages in chapter 4', 'अध्याय 4 के 15 में से 6 पृष्ठ')}</span></div></div>
          <div class="pane-h" style="margin-top:4px"><h3>${t('Homework', 'गृहकार्य')}</h3><span>${t('From Notes', 'नोट्स से')}</span></div>
          <div class="hw">${hw.map(([d, s]) => `<div class="hw-i ${d ? 'done' : ''}"><span class="check ${d ? '' : 'off'}">${d ? ic('check') : ''}</span><span>${s}</span></div>`).join('')}</div>
        </div>
        <div class="apps-pane">
          <div class="pane-h"><h3>${t('Apps', 'ऐप')}</h3><span class="link">${t('All apps', 'सभी ऐप')}</span></div>
          <div class="apps">${order.map((k, i) => `<div class="app ${i === 1 ? 'hover' : ''}">${tile(k, 40)}<span>${N[k]}</span></div>`).join('')}</div>
          <div class="pane-h" style="padding:0 8px;margin:16px 0 4px"><h3>${t('Recent', 'हाल की फ़ाइलें')}</h3></div>
          <div style="display:grid;grid-template-columns:1fr 1fr;gap:4px">${recent.map(([k, b, s]) => `<div class="hw-i" style="padding:8px;gap:12px;align-items:center">${tile(k, 24)}<div><b style="display:block;font-size:var(--t-s)">${b}</b><small style="display:block;color:var(--ink-2);font-size:var(--t-cap);line-height:16px">${s}</small></div></div>`).join('')}</div>
        </div>
      </div>
      <div class="start-foot"><div class="avatar">${t('M', 'मी')}</div><div class="who"><b>${NAME}</b><span>${CLASS}</span></div><div class="spacer"></div><button class="icon-btn">${ic('lock')}</button><button class="icon-btn">${ic('power')}</button></div>
    </div>`;
  }

  // ---------- Quick settings ----------
  function quick() {
    const tl = (on, icon, name, status, more) => `<div class="qt ${on ? 'on' : ''}">${ic(icon)}<div class="lbl"><b>${name}</b><small>${status}</small></div>${more ? `<span class="more">${ic('chevron-right')}</span>` : ''}</div>`;
    const dark = theme === 'dark';
    return `<div class="fly sheet qs">
      <div class="qs-time">${tring(0.53, 44, 4)}<div><b class="num">${t('1 h 20 min left today', 'आज 1 घंटा 20 मिनट बाकी')}</b><span>${t('Ends at 5:55 pm, set by your guardian', 'शाम 5:55 पर खत्म, अभिभावक ने तय किया')}</span></div><span class="bat num">${ic('battery-70')}72%</span></div>
      <div class="tiles">
        ${tl(true, 'wifi', t('Wi-Fi', 'वाई-फ़ाई'), t('Home Wi-Fi', 'घर का वाई-फ़ाई'), true)}
        ${tl(false, 'bluetooth', t('Bluetooth', 'ब्लूटूथ'), t('Off', 'बंद'), true)}
        <div class="qt">${ic('language')}<div class="lbl"><b>${t('Language', 'भाषा')}</b><small>${t('English', 'हिंदी')}</small></div><span class="seg2"><span class="${hi ? '' : 'sel'}">EN</span><span class="${hi ? 'sel' : ''}">हि</span></span></div>
        ${tl(false, 'night', t('Night light', 'रात की रोशनी'), t('Off', 'बंद'), false)}
        ${tl(dark, 'moon', t('Dark theme', 'डार्क थीम'), dark ? t('On', 'चालू') : t('Off', 'बंद'), false)}
        ${tl(false, 'focus', t('Study mode', 'पढ़ाई मोड'), t('Off', 'बंद'), false)}
      </div>
      <div class="sliders"><div class="slider">${ic('sun')}<span class="nm">${t('Brightness', 'चमक')}</span><span class="track"><i style="width:70%"></i><b style="left:70%"></b></span><span class="v num">70%</span></div>
        <div class="slider">${ic('volume')}<span class="nm">${t('Volume', 'आवाज़')}</span><span class="track"><i style="width:45%"></i><b style="left:45%"></b></span><span class="v num">45%</span></div></div>
      <div class="qs-power"><button>${ic('lock')}${t('Lock', 'लॉक')}</button><button>${ic('restart')}${t('Restart', 'रीस्टार्ट')}</button><button>${ic('power')}${t('Shut down', 'बंद करें')}</button></div>
    </div>`;
  }

  // ---------- Today panel ----------
  function today() {
    const dl = hi ? ['र', 'सो', 'मं', 'बु', 'गु', 'शु', 'श'] : ['Su', 'Mo', 'Tu', 'We', 'Th', 'Fr', 'Sa'];
    const week = [12, 13, 14, 15, 16, 17, 18].map((d, i) => `<div class="wd ${d === 14 ? 'today' : ''} ${i === 0 ? 'hol' : ''}">${dl[i]}<b class="num">${d}</b>${d === 17 || d === 14 ? '<i class="ev"></i>' : '<i class="noev"></i>'}</div>`).join('');
    return `<div class="fly sheet nc">
      <div class="nc-top"><h2>${t('Today, Tuesday 14 July', 'आज, मंगलवार 14 जुलाई')}</h2><div class="sub">${t('Ashadha month. School week 29.', 'आषाढ़ मास। स्कूल का 29वाँ हफ़्ता।')}</div><div class="week">${week}</div></div>
      <div class="agenda">
        <div class="ag"><div class="when">${t('Fri', 'शुक्र')}<b class="num">17</b></div><div class="what"><b>${t('Hindi test', 'हिंदी की परीक्षा')}</b><span>${t('Lessons 3 and 4: कठपुतली, मिठाईवाला', 'पाठ 3 और 4: कठपुतली, मिठाईवाला')}</span></div><button class="btn sm">${ic('hourglass')}${t('Study 25 min', '25 मिनट पढ़ें')}</button></div>
        <div class="ag fest"><div class="when">${t('Wed', 'बुध')}<b class="num">29</b></div><div class="what"><b>${t('Guru Purnima', 'गुरु पूर्णिमा')}</b><span>${t('Festival', 'त्योहार')}</span></div><span></span></div>
      </div>
      <div class="nc-sec"><h3>${t('Notifications', 'सूचनाएँ')}</h3><span class="link">${t('Clear all', 'सब हटाएँ')}</span></div>
      <div class="nc-list">
        <div class="toast"><div class="from">${tile('guard', 16)}${t('Guardian', 'अभिभावक')}<time>${t('Now', 'अभी')}</time></div><b>${t('Computer time ends at 5:55 pm', 'कंप्यूटर का समय शाम 5:55 पर खत्म होगा')}</b><p>${t('1 h 20 min left today. Save your work before then.', 'आज 1 घंटा 20 मिनट बाकी है। उससे पहले अपना काम सेव कर लें।')}</p></div>
        <div class="toast"><div class="from">${tile('update', 16)}${t('Khoj OS update', 'Khoj OS अपडेट')}<time>${t('10 min ago', '10 मिनट पहले')}</time></div><b>${t('Version 1.3 is ready', 'वर्ज़न 1.3 तैयार है')}</b><p>${t('Installs tonight at 9:00 pm, in about 10 min.', 'आज रात 9:00 बजे इंस्टॉल होगा, लगभग 10 मिनट में।')}</p><div class="acts"><button class="btn primary">${t('Install tonight at 9 pm', 'आज रात 9 बजे इंस्टॉल करें')}</button><button class="btn">${t('Install now', 'अभी इंस्टॉल करें')}</button></div></div>
        <div class="toast"><div class="from">${tile('notes', 16)}${N.notes}<time>${t('4:00 pm', 'शाम 4:00')}</time></div><b>${t('Hindi homework', 'हिंदी का गृहकार्य')}</b><p lang="hi">पाठ 3, कठपुतली: प्रश्न 1 से 4 कॉपी में लिखने हैं।</p></div>
      </div></div>`;
  }

  // ---------- Settings: parental controls ----------
  function parental() {
    const pos = (h) => `${((h - 6) / 16 * 100).toFixed(2)}%`;
    const seg = (a, b, w) => `<i class="${w ? 'weekend' : ''}" style="left:${pos(a)};width:calc(${pos(b)} - ${pos(a)})"></i>`;
    const D = hi ? ['सोम', 'मंगल', 'बुध', 'गुरु', 'शुक्र', 'शनि', 'रवि'] : ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];
    const R = { sd: t('4–6, 7–8:30 pm', 'शाम 4–6, 7–8:30'), wed: t('3–6 pm', 'दोपहर 3–शाम 6'), fri: t('4–6, 7–9 pm', 'शाम 4–6, 7–9'), we: t('9–12, 4–7 pm', 'सुबह 9–12, शाम 4–7') };
    const days = [[D[0], [[16, 18], [19, 20.5]], R.sd], [D[1], [[16, 18], [19, 20.5]], R.sd, 'today'], [D[2], [[15, 18]], R.wed], [D[3], [[16, 18], [19, 20.5]], R.sd], [D[4], [[16, 18], [19, 21]], R.fri], [D[5], [[9, 12], [16, 19]], R.we, 'w'], [D[6], [[9, 12], [16, 19]], R.we, 'w']];
    const ticks = hi ? [[6, 'सुबह 6'], [10, '10'], [14, 'दोपहर 2'], [18, 'शाम 6'], [22, 'रात 10']] : [[6, '6 am'], [10, '10'], [14, '2 pm'], [18, '6'], [22, '10 pm']];
    const nav = [['monitor', t('System', 'सिस्टम')], ['wifi', t('Network', 'नेटवर्क')], ['palette', t('Personalise', 'रूप-रंग')], ['grid', t('Apps', 'ऐप')], ['user', t('Accounts', 'खाते')], ['shield', t('Parental controls', 'अभिभावक नियंत्रण'), 'sel'], ['globe', t('Time and language', 'समय और भाषा')], ['access', t('Accessibility', 'सुगमता')], ['update', t('Khoj OS update', 'Khoj OS अपडेट')]];
    const allowed = [['browser', N.browser, t('School sites only', 'सिर्फ़ स्कूल की साइटें')], ['books', N.books, ''], ['ask', N.ask, ''], ['wiki', N.wiki, t('Offline copy', 'ऑफ़लाइन कॉपी')], ['python', N.python, ''], ['blocks', N.blocks, ''], ['files', N.files, t('No USB drives', 'USB ड्राइव नहीं')], ['notes', N.notes, ''], ['calc', N.calc, ''], ['atlas', N.atlas, '', 'off']];
    const wk = [1.9, 2.3, 1.2, 2.1, 2.4, 3.6, 0];
    const body = `<div class="set">
      <aside class="set-nav">
        <div class="gmode"><div class="r1">${ic('shield')}${t('Guardian mode', 'अभिभावक मोड')}</div><p>${t('Unlocked with your PIN. Locks again by itself in 4 minutes.', 'आपके PIN से खुला है। 4 मिनट में अपने-आप फिर लॉक होगा।')}</p><div class="r2"><button class="btn sm">${ic('lock')}${t('Lock now', 'अभी लॉक करें')}</button></div></div>
        <div class="field">${ic('search')}${t('Find a setting', 'सेटिंग खोजें')}</div>
        ${nav.map(([i, l, s]) => `<div class="nav-i ${s || ''}">${ic(i)}${l}</div>`).join('')}
      </aside>
      <main class="set-page">
        <div class="set-crumb">${t('Accounts', 'खाते')}${ic('chevron-right')}${NAME}</div>
        <h1>${t('Parental controls', 'अभिभावक नियंत्रण')}</h1>
        <div class="cols"><div>
          <section class="card"><div class="card-h">${ic('clock')}<div><b>${t('When Meera can use the computer', 'मीरा कब कंप्यूटर चला सकती है')}</b><span>${t('Meera can use the computer only in these hours.', 'मीरा सिर्फ़ इन घंटों में कंप्यूटर चला सकती है।')}</span></div><button class="btn sm">${ic('edit')}${t('Edit', 'बदलें')}</button></div>
            <div class="hours"><div class="scale"><span></span><span class="ticks">${ticks.map(([h, l]) => `<span style="left:${pos(h)}">${l}</span>`).join('')}</span><span></span></div>
              ${days.map(([d, segs, txt, f]) => `<div class="day ${f === 'today' ? 'is-today' : ''}"><b>${d}</b><span class="lane">${segs.map(([a, b]) => seg(a, b, f === 'w')).join('')}</span><span class="txt num">${txt}</span></div>`).join('')}</div></section>
          <section class="card"><div class="card-h">${ic('lock')}<div><b>${t('Adding apps and safety', 'ऐप जोड़ना और सुरक्षा')}</b><span>${t('These need the guardian PIN to change.', 'इन्हें बदलने के लिए अभिभावक PIN चाहिए।')}</span></div></div>
            <div class="row"><div>${t('Ask for my PIN before adding apps', 'ऐप जोड़ने से पहले मेरा PIN माँगें')}<small>${t('Apps can be added or removed only with the PIN', 'ऐप सिर्फ़ PIN से जोड़े या हटाए जा सकते हैं')}</small></div><span class="toggle on"></span></div>
            <div class="row"><div>${t('SafeSearch', 'सेफ़सर्च')}<small>${t('Always on in Browser and Wikipedia', 'ब्राउज़र और विकिपीडिया में हमेशा चालू')}</small></div><span class="toggle on"></span></div>
            <div class="row"><div>${t('Exam mode', 'परीक्षा मोड')}<small>${t('Turns off Ask during exams. Next: 17 to 24 July', 'परीक्षा में पूछें बंद रहता है। अगली: 17 से 24 जुलाई')}</small></div><span class="toggle on"></span></div>
          </section></div>
          <div>
            <section class="card"><div class="card-h">${ic('hourglass')}<div><b>${t('Daily limit', 'रोज़ की सीमा')}</b><span>${t('Counts time in every app, Books and Ask too.', 'हर ऐप का समय गिना जाता है, किताबें और पूछें भी।')}</span></div></div>
              <div class="row"><div>${t('School days', 'स्कूल के दिन')}<small>${t('Monday to Friday', 'सोमवार से शुक्रवार')}</small></div><div class="stepper"><button>${ic('minus')}</button><span class="num">${t('2 h 30 min', '2 घंटे 30 मि')}</span><button>${ic('plus')}</button></div></div>
              <div class="row"><div>${t('Weekends', 'छुट्टी के दिन')}<small>${t('Saturday and Sunday', 'शनिवार और रविवार')}</small></div><div class="stepper"><button>${ic('minus')}</button><span class="num">${t('4 h', '4 घंटे')}</span><button>${ic('plus')}</button></div></div>
              <div class="used"><div class="bar2"><i style="width:47%"></i><i style="width:53%"></i></div><span class="num">${t('Today: 1 h 10 min used, 1 h 20 min left', 'आज: 1 घंटा 10 मिनट चला, 1 घंटा 20 मिनट बाकी')}</span></div></section>
            <section class="card"><div class="card-h">${ic('grid')}<div><b>${t('Allowed apps', 'चालू ऐप')}</b><span>${t('9 of 10 apps allowed', '10 में से 9 ऐप चालू')}</span></div></div>
              <div class="allowed">${allowed.map(([k, n, s, off]) => `<div class="al">${tile(k, 24)}<span class="nm">${n}${s ? `<small>${s}</small>` : ''}</span><span class="check ${off ? 'off' : ''}">${off ? '' : ic('check')}</span></div>`).join('')}</div></section>
            <section class="card"><div class="card-h">${ic('history')}<div><b>${t('This week', 'इस हफ़्ते')}</b><span class="num">${t('13 h 30 min in all. Most used: Books', 'कुल 13 घंटे 30 मिनट। सबसे ज़्यादा: किताबें')}</span></div>
              <svg width="120" height="36" viewBox="0 0 120 36" aria-hidden="true">${wk.map((h, i) => `<rect x="${i * 17 + 2}" y="${30 - h * 7}" width="11" height="${Math.max(h * 7, 1.5)}" rx="2" fill="${i === 1 ? 'var(--accent)' : 'var(--accent-soft-2)'}"/>`).join('')}<path d="M0 30.5h120" stroke="var(--line)"/></svg></div></section>
          </div></div>
      </main></div>`;
    return win('settings', N.settings, body, 'left:0;top:0;width:100%;height:calc(100% - 47px)', 'max');
  }

  // ---------- Books (library, full window) ----------
  function library() {
    const subj = [['books', t('Class 7', 'कक्षा 7'), 'sel'], ['grid', t('All classes', 'सभी कक्षाएँ')], ['bookmark', t('Saved pages', 'सहेजे पन्ने')], ['download', t('Downloads', 'डाउनलोड')]];
    const subs = [t('Science', 'विज्ञान'), t('Mathematics', 'गणित'), t('English', 'अंग्रेज़ी'), t('Hindi', 'हिंदी'), t('Social science', 'सामाजिक विज्ञान')];
    const shelf = ['sci', 'math', 'honey', 'vasant', 'past', 'spl', 'env', 'alien', 'mbh', 'durva'];
    const names = { sci: t('Science', 'विज्ञान'), math: t('Mathematics', 'गणित'), honey: 'Honeycomb', alien: 'An Alien Hand', vasant: 'वसंत भाग 2', mbh: 'बाल महाभारत कथा', past: t('Our Pasts II', 'हमारे अतीत II'), spl: t('Social and Political Life II', 'सामाजिक एवं राजनैतिक जीवन II'), env: t('Our Environment', 'हमारा पर्यावरण'), durva: 'दूर्वा भाग 2' };
    const subjOf = { sci: t('Science', 'विज्ञान'), math: t('Maths', 'गणित'), honey: t('English', 'अंग्रेज़ी'), alien: t('English', 'अंग्रेज़ी'), vasant: t('Hindi', 'हिंदी'), mbh: t('Hindi', 'हिंदी'), past: t('History', 'इतिहास'), spl: t('Civics', 'नागरिक शास्त्र'), env: t('Geography', 'भूगोल'), durva: t('Hindi', 'हिंदी') };
    const items = shelf.map((k) => `<div class="bk">${cover(k)}<b>${names[k]}</b>${k === 'env' ? `<div class="bar teal"><i style="width:64%"></i></div><span class="num">${t('Downloading, 64%', 'डाउनलोड हो रही है, 64%')}</span>` : `<span>${ic('check')}${subjOf[k]}</span>`}</div>`).join('');
    const body = `<div class="lib"><aside class="lib-nav">
        ${subj.map(([i, l, s]) => `<div class="nav-i ${s || ''}">${ic(i)}${l}</div>`).join('')}
        <h4>${t('Subjects', 'विषय')}</h4>${subs.map((s) => `<div class="nav-i" style="padding-left:16px">${s}</div>`).join('')}
        <div style="margin-top:auto;padding:12px;font-size:var(--t-cap);line-height:16px;color:var(--ink-2)"><div class="bar" style="margin-bottom:8px"><i style="width:31%"></i></div><span class="num">${t('On this computer: 10 books, 412 MB', 'इस कंप्यूटर पर: 10 किताबें, 412 MB')}</span></div>
      </aside><main class="lib-main">
        <div class="lib-head"><h1>${t('Class 7', 'कक्षा 7')}</h1><div class="field">${ic('search')}${t('Search all your books', 'अपनी सभी किताबों में खोजें')}</div></div>
        <div class="hero-read">${cover('sci')}<div><small>${t('Continue reading', 'पढ़ना जारी रखें')}</small><b>${t('Chapter 4: Heat', 'अध्याय 4: ऊष्मा')}</b><span>${t('Science, Class 7. You stopped at page 45, 4.4 Transfer of heat.', 'विज्ञान, कक्षा 7। आप पृष्ठ 45 पर रुके थे, 4.4 ऊष्मा का स्थानांतरण।')}</span><div class="bar"><i style="width:40%"></i></div></div><button class="btn primary" style="height:40px;padding:0 20px">${ic('book')}${t('Continue', 'जारी रखें')}</button></div>
        <div class="shelf-h"><h3>${t('Your books', 'आपकी किताबें')}</h3><span class="chip on">${t('All 10', 'सभी 10')}</span><span class="chip">${t('Science and maths', 'विज्ञान और गणित')}</span><span class="chip">${t('Languages', 'भाषाएँ')}</span><span class="chip">${t('Social science', 'सामाजिक विज्ञान')}</span></div>
        <div class="shelf">${items}</div>
      </main></div>`;
    return win('books', N.books, body, 'left:0;top:0;width:100%;height:calc(100% - 47px)', 'max');
  }

  // ---------- Ask (full window) ----------
  function askApp() {
    const H = [[t('Today', 'आज'), [[t('Ratio of 12 to 18 in simplest form', '12 और 18 का सरलतम अनुपात'), 'sel'], [t('Why does a steel spoon get hot?', 'चाय में रखा चम्मच गरम क्यों होता है?')]]], [t('Yesterday', 'कल'), [[t('How do plants make their food?', 'पौधे अपना भोजन कैसे बनाते हैं?')], [t('What does कठपुतली mean?', 'कठपुतली का अर्थ क्या है?')]]], [t('This week', 'इस हफ़्ते'), [[t('What is a ratio?', 'अनुपात क्या है?')], [t('Weather and climate, the difference', 'मौसम और जलवायु में अंतर')], [t('Why is the sky blue?', 'आसमान नीला क्यों दिखता है?')]]]];
    const body = `<div class="askapp"><aside class="hist"><button class="btn">${ic('plus')}${t('New question', 'नया सवाल')}</button>
        ${H.map(([h, items]) => `<h4>${h}</h4>${items.map(([s, sel]) => `<div class="hi-i ${sel || ''}">${s}</div>`).join('')}`).join('')}</aside>
      <div class="askmain">
        <div class="ask-top" style="padding:0"><span class="chip">${CLASS}${ic('chevron-down')}</span><span class="chip">${t('Mathematics', 'गणित')}${ic('chevron-down')}</span></div>
        <div class="convo"><div class="q-bubble">${t('Ravi has 12 mangoes and Sita has 18. What is the ratio of Ravi’s mangoes to Sita’s, in simplest form?', 'रवि के पास 12 आम हैं और सीता के पास 18। रवि और सीता के आमों का अनुपात सरलतम रूप में क्या है?')}</div>
          <div class="answer">${tile('ask', 28)}<div>
            <p>${t('The ratio is <strong>2 : 3</strong>. Here is how to get it:', 'अनुपात <strong>2 : 3</strong> है। इसे ऐसे निकालें:')}</p>
            <ol class="steps-list">
              <li><i>1</i><span>${t('Write the ratio in order: <span class="math">12 : 18</span>', 'अनुपात क्रम से लिखें: <span class="math">12 : 18</span>')}</span></li>
              <li><i>2</i><span>${t('Find the largest number that divides both. That is <span class="math">6</span>, the HCF of 12 and 18.', 'वह सबसे बड़ी संख्या खोजें जिससे दोनों पूरे बँट जाएँ। वह <span class="math">6</span> है, यानी 12 और 18 का म.स.प.।')}</span></li>
              <li><i>3</i><span>${t('Divide both by 6: <span class="math">12 ÷ 6 = 2</span> and <span class="math">18 ÷ 6 = 3</span>', 'दोनों को 6 से भाग दें: <span class="math">12 ÷ 6 = 2</span> और <span class="math">18 ÷ 6 = 3</span>')}</span></li>
            </ol>
            <p>${t('So for every 2 mangoes Ravi has, Sita has 3.', 'यानी रवि के हर 2 आमों पर सीता के पास 3 आम हैं।')}</p>
            <div class="cite">${cover('math')}<div><small>${t('From your book', 'आपकी किताब से')}</small><b>${t('Mathematics, Class 7', 'गणित, कक्षा 7')}</b><span>${t('Chapter 8, Comparing Quantities, page 154', 'अध्याय 8, राशियों की तुलना, पृष्ठ 154')}</span></div><button class="btn sm">${t('Open in Books', 'किताब में खोलें')}</button></div>
            <div style="display:flex;gap:8px;margin-top:4px"><span class="chip">${t('Try one yourself', 'खुद करके देखें')}</span><span class="chip">${t('Explain with a picture', 'चित्र से समझाएँ')}</span><span class="chip">${ic('volume')}${t('Read aloud', 'सुनें')}</span></div>
          </div></div></div>
        <div class="composer"><div class="row1"><div class="field">${t('Ask about any chapter', 'किसी भी पाठ के बारे में पूछें')}</div><button class="send">${ic('send')}</button></div><p>${ic('shield')}${t('Answers come from the NCERT books on this computer. No internet needed.', 'जवाब इसी कंप्यूटर पर रखी NCERT किताबों से आते हैं। इंटरनेट नहीं चाहिए।')}</p></div>
      </div>
      <aside class="src"><h4>${t('From your book', 'आपकी किताब से')}</h4>
        <div class="src-page"><div class="run-head"><span>${t('Mathematics', 'गणित')}</span><span>${t('Comparing Quantities', 'राशियों की तुलना')}</span></div>
          <h5>${t('8.2 Equivalent ratios', '8.2 तुल्य अनुपात')}</h5>
          <p>${t('Two ratios can be compared by writing them as like fractions. If the fractions are equal, the ratios are equivalent.', 'दो अनुपातों की तुलना उन्हें समान भिन्नों के रूप में लिखकर की जा सकती है। अगर भिन्न बराबर हों, तो अनुपात तुल्य होते हैं।')}</p>
          <p>${t('<span class="hl">To write a ratio in its simplest form, divide both terms by their HCF.</span> So 12 : 18 and 2 : 3 are equivalent.', '<span class="hl">किसी अनुपात को सरलतम रूप में लिखने के लिए दोनों पदों को उनके म.स.प. से भाग दीजिए।</span> इसलिए 12 : 18 और 2 : 3 तुल्य हैं।')}</p>
          <p style="color:#5F6878">${t('Example 3. Are the ratios 1 : 2 and 2 : 3 equivalent?', 'उदाहरण 3. क्या अनुपात 1 : 2 और 2 : 3 तुल्य हैं?')}</p></div>
        <div class="meta num">${t('Page 154. Ask used the highlighted line.', 'पृष्ठ 154। जवाब पीली पंक्ति से लिया गया है।')}</div>
        <button class="btn" style="align-self:flex-start">${ic('book')}${t('Open page 154', 'पृष्ठ 154 खोलें')}</button>
        <h4 style="margin-top:8px">${t('Also in this chapter', 'इस अध्याय में और')}</h4>
        <div class="hw"><div class="hw-i">${tile('books', 16)}<span>${t('8.3 Percentage, another way of comparing', '8.3 प्रतिशत, तुलना का एक और तरीका')}</span></div><div class="hw-i">${tile('books', 16)}<span>${t('8.4 Use of percentages', '8.4 प्रतिशत का उपयोग')}</span></div></div>
      </aside></div>`;
    return win('ask', N.ask, body, 'left:0;top:0;width:100%;height:calc(100% - 47px)', 'max');
  }

  // ---------- Lock, time over, setup ----------
  const rings = `<svg class="lock-rings" viewBox="0 0 1366 768" preserveAspectRatio="xMidYMid slice" aria-hidden="true">${[96, 146, 206, 282].map((r) => `<circle cx="1012" cy="300" r="${r}" fill="none" stroke="#fff" stroke-width="1.2"/>`).join('')}</svg>`;
  const lockTray = `<div class="lock-tray"><button><span class="lang-pill" style="box-shadow:inset 0 0 0 1px rgba(255,255,255,.6)">${t('EN', 'हि')}</span></button><button>${ic('wifi')}</button><button class="num">${ic('battery-70')}72%</button><button>${ic('access')}</button><button>${ic('power')}</button></div>`;
  function lock() {
    return `${rings}<div class="lock-shade"></div>
      <div class="lock-clock"><div class="t num">4:35</div><div class="dt">${t('Tuesday, 14 July', 'मंगलवार, 14 जुलाई')}</div></div>
      <div class="lock-user"><div class="avatar">${t('M', 'मी')}</div><div class="name">${NAME}</div><div class="cls">${CLASS}</div>
        <div class="pin">${ic('lock')}<span class="ph">${t('Enter your PIN', 'अपना PIN डालें')}</span><span class="go">${ic('send')}</span></div>
        <div class="lock-time">${tring(0.53, 28, 3)}<span>${t('Computer time left today:', 'आज कंप्यूटर का बाकी समय:')} <b class="num">${t('1 h 20 min', '1 घंटा 20 मिनट')}</b></span></div></div>
      <div class="lock-other"><button><span class="avatar">${t('G', 'अ')}</span>${t('Guardian', 'अभिभावक')}</button></div>${lockTray}`;
  }
  function timeover() {
    return `<div class="lock-shade" style="background:rgba(6,14,38,.55)"></div>
      <div class="lock-clock" style="top:32px"><div class="dt num" style="font-size:var(--t-m);opacity:.9">${t('5:55 pm, Tuesday 14 July', 'शाम 5:55, मंगलवार 14 जुलाई')}</div></div>
      <div class="over"><div class="over-card">${tring(1, 96, 6, '#F5B841')}
        <h1>${t('Computer time is over for today', 'आज का कंप्यूटर समय खत्म हुआ')}</h1>
        <p>${t('You used 2 h 30 min today. Khoj OS opens again tomorrow, Wednesday, at 3:00 pm.', 'आज आपने 2 घंटे 30 मिनट कंप्यूटर चलाया। Khoj OS कल, बुधवार, दोपहर 3:00 बजे फिर खुलेगा।')}</p>
        <div class="saved"><h3>${t('Your work is saved', 'आपका काम सेव हो गया')}</h3>
          <div>${tile('notes', 20)}${t('Photosynthesis notes', 'प्रकाश संश्लेषण के नोट्स')}<span>${ic('check')}${t('Saved', 'सेव हुआ')}</span></div>
          <div>${tile('python', 20)}star_pattern.py<span>${ic('check')}${t('Saved', 'सेव हुआ')}</span></div>
          <div>${tile('books', 20)}${t('Science, Class 7, page 45', 'विज्ञान, कक्षा 7, पृष्ठ 45')}<span>${ic('bookmark')}${t('Bookmarked', 'निशान लगा')}</span></div></div>
        <div class="over-acts"><button class="btn ghost">${ic('shield')}${t('Ask guardian for 15 minutes', 'अभिभावक से 15 मिनट माँगें')}</button><button class="btn light">${ic('power')}${t('Shut down', 'बंद करें')}</button></div>
      </div></div>${lockTray}`;
  }
  function setup() {
    const steps = [t('Language', 'भाषा'), t('Wi-Fi', 'वाई-फ़ाई'), t('Who uses this computer', 'कौन चलाएगा'), t('Guardian PIN', 'अभिभावक PIN'), t('Books', 'किताबें')];
    return `<div class="setup"><div class="setup-card">
      <div class="setup-side">${tile('khoj', 48).replace('class="tile"', 'class="tile mark"')}
        <h2>${t('Welcome to Khoj OS', 'Khoj OS में आपका स्वागत है')}</h2><p>${t('Let’s get this computer ready for study. It takes about 3 minutes.', 'चलिए यह कंप्यूटर पढ़ाई के लिए तैयार करें। इसमें लगभग 3 मिनट लगेंगे।')}</p>
        <div class="steps">${steps.map((s, i) => `<div class="stp ${i === 0 ? 'cur' : ''}"><i class="num">${i + 1}</i>${s}</div>`).join('')}</div>
        <svg class="ridge" viewBox="0 0 280 120" preserveAspectRatio="none" aria-hidden="true"><path d="M0 70C30 64 50 52 80 52L110 52C130 52 140 66 170 68C200 70 220 50 250 48L280 46V120H0Z" fill="#fff" fill-opacity=".08"/><path d="M0 92C40 94 60 80 90 78L130 77C160 77 170 92 200 94C230 96 250 84 280 82V120H0Z" fill="#fff" fill-opacity=".1"/></svg>
      </div>
      <div class="setup-main"><div class="kicker num">${t('Step 1 of 5', 'चरण 1 / 5')}</div>
        <h1>${t('Choose your language', 'अपनी भाषा चुनें')}</h1>
        <p class="lede">${t('Khoj OS works fully in English and Hindi. You can change this later in Settings.', 'Khoj OS अंग्रेज़ी और हिंदी, दोनों में पूरा चलता है। इसे बाद में सेटिंग्स में बदल सकते हैं।')}</p>
        <div class="langs"><div class="lang ${hi ? '' : 'sel focusring'}"><span class="radio"></span><div class="big">English</div><span>${t('Books, Ask and menus in English', 'किताबें, पूछें और मेन्यू अंग्रेज़ी में')}</span></div>
          <div class="lang ${hi ? 'sel focusring' : ''}"><span class="radio"></span><div class="big" lang="hi">हिंदी</div><span>${t('Books, Ask and menus in Hindi', 'किताबें, पूछें और मेन्यू हिंदी में')}</span></div></div>
        <div class="kb">${ic('keyboard')}<div>${t('Keyboard: English (India) and Hindi (Inscript)', 'कीबोर्ड: अंग्रेज़ी (भारत) और हिंदी (इनस्क्रिप्ट)')}<small>${t('Switch with the EN/हि button on the taskbar', 'टास्कबार के EN/हि बटन से बदलें')}</small></div><span class="link">${t('Change', 'बदलें')}</span></div>
        <div class="setup-foot"><button class="btn" style="margin-right:auto">${ic('access')}${t('Accessibility', 'सुगमता')}</button><button class="btn primary">${t('Next', 'आगे')}${ic('chevron-right')}</button></div>
      </div></div></div>
      <div class="lock-tray"><button>${ic('wifi-0')}</button><button class="num">${ic('battery-70')}72%</button></div>`;
  }

  // ---------- Boards ----------
  function components() {
    const sw = [['Khoj Neel', '#1446A0 / #8DB2FF', 'var(--accent)'], ['Sui teal', '#0D9488 / #2DD4BF', 'var(--needle)'], ['Haldi', '#E9A21F / #F5B841', 'var(--haldi)'], ['Sindoor', '#C4314B / #FF8A9B', 'var(--sindoor)'], ['Abhrak', '#EDF1F7 / #1B2132', 'var(--mica)'], ['Surface', '#FFFFFF / #232A3A', 'var(--surface)'], ['Ink', '#141820 / #EEF1F6', 'var(--ink)'], ['Ink 2', '#465063 / #B5BDCB', 'var(--ink-2)']];
    const allApps = ['khoj', 'browser', 'books', 'ask', 'wiki', 'python', 'blocks', 'files', 'settings', 'calc', 'notes', 'atlas', 'typing', 'guard', 'update'];
    const glyphs = ['wifi', 'wifi-2', 'wifi-off', 'bluetooth', 'volume', 'volume-low', 'volume-mute', 'battery-70', 'bolt', 'bell', 'language', 'sun', 'moon', 'night', 'focus', 'hourglass', 'clock', 'lock', 'unlock', 'shield', 'exam', 'power', 'restart', 'update', 'search', 'gear', 'grid', 'user', 'access', 'keyboard', 'textsize', 'book', 'ask', 'globe', 'code', 'home', 'copy', 'save', 'edit', 'bookmark', 'download', 'history', 'filter', 'send', 'back', 'forward', 'chevron-left', 'chevron-right', 'chevron-down', 'chevron-up', 'close', 'minimize', 'maximize', 'check', 'plus', 'minus', 'info', 'alert', 'eye', 'more', 'khoj'];
    const st = (lbl, h) => `<div class="cell">${h}<small>${lbl}</small></div>`;
    const tb = (inner) => `<div style="position:relative;height:48px;width:48px;background:var(--task-solid);border-radius:8px;display:grid;place-items:center">${inner}</div>`;
    return `<h1>Abhrak components, ${theme}</h1><p>Every control at rest, hover, pressed, focus and selected. Grid 4 px. Noto Sans and Noto Sans Devanagari.</p>
      <section><h2>Colour</h2><div class="bgrid">${sw.map(([n, v, c]) => `<div class="swatch"><i style="background:${c}"></i><div><b>${n}</b>${v}</div></div>`).join('')}</div></section>
      <section class="ramp"><h2>Type ramp</h2>
        <div><small>Display 40, Light 300</small><span style="font-size:40px;line-height:48px;font-weight:300;letter-spacing:var(--ls-disp)" class="num">4:35</span><span lang="hi" style="font-size:40px;line-height:56px;font-weight:300">मंगलवार</span></div>
        <div><small>Title 28, Semibold</small><span style="font-size:28px;line-height:36px;font-weight:600;letter-spacing:var(--ls-title)">Parental controls</span><span lang="hi" style="font-size:28px;line-height:44px;font-weight:600">अभिभावक नियंत्रण</span></div>
        <div><small>Subtitle 20, Semibold</small><span style="font-size:20px;line-height:28px;font-weight:600;letter-spacing:var(--ls-sub)">Chapter 4: Heat</span><span lang="hi" style="font-size:20px;line-height:32px;font-weight:600">अध्याय 4: ऊष्मा</span></div>
        <div><small>Body 14 / Hindi 15</small><span style="font-size:14px;line-height:20px">Heat travels up the spoon by conduction.</span><span lang="hi" style="font-size:15px;line-height:24px">ऊष्मा चम्मच में चालन से ऊपर तक जाती है।</span></div>
        <div><small>Caption 12 / Hindi 13</small><span style="font-size:12px;line-height:16px;color:var(--ink-2);letter-spacing:var(--ls-cap)">Ends at 5:55 pm, set by your guardian</span><span lang="hi" style="font-size:13px;line-height:20px;color:var(--ink-2)">शाम 5:55 पर खत्म, अभिभावक ने तय किया</span></div></section>
      <section><h2>Buttons</h2><div class="bgrid">
        ${st('Primary', '<button class="btn primary">Continue</button>')}${st('Hover', '<button class="btn primary hover">Continue</button>')}${st('Pressed', '<button class="btn primary press">Continue</button>')}${st('Focus', '<button class="btn primary focusring">Continue</button>')}${st('Disabled', '<button class="btn primary" disabled>Continue</button>')}
        ${st('Standard', '<button class="btn">Open in Books</button>')}${st('Hover', '<button class="btn hover">Open in Books</button>')}${st('Pressed', '<button class="btn press">Open in Books</button>')}${st('Focus', '<button class="btn focusring">Open in Books</button>')}${st('Disabled', '<button class="btn" disabled>Open in Books</button>')}</div></section>
      <section><h2>Inputs</h2><div class="bgrid">
        ${st('Field', `<div class="field" style="width:240px">${ic('search')}Search your books</div>`)}${st('Field, focus', `<div class="field focus" style="width:240px">${ic('search')}conduct</div>`)}
        ${st('Toggle off', '<span class="toggle"></span>')}${st('Toggle on', '<span class="toggle on"></span>')}${st('Check off', '<span class="check off"></span>')}${st('Check on', `<span class="check">${ic('check')}</span>`)}
        ${st('Chip', '<span class="chip">Languages</span>')}${st('Chip on', '<span class="chip on">All 10</span>')}${st('Language switch', '<span class="seg2"><span class="sel">EN</span><span>हि</span></span>')}${st('Stepper', `<div class="stepper"><button>${ic('minus')}</button><span class="num">2 h 30 min</span><button>${ic('plus')}</button></div>`)}</div></section>
      <section><h2>Taskbar and window controls</h2><div class="bgrid" style="align-items:center">
        ${st('Rest', tb(`<button class="tb-btn">${tile('books', 28)}</button>`))}
        ${st('Running', tb(`<button class="tb-btn">${tile('books', 28)}<i class="run"></i></button>`))}
        ${st('Hover', tb(`<button class="tb-btn" style="background:var(--hover)">${tile('books', 28)}<i class="run"></i></button>`))}
        ${st('Focused app', tb(`<button class="tb-btn focused">${tile('ask', 28)}<i class="run"></i></button>`))}
        ${st('Launcher', tb(`<button class="tb-btn launcher">${mark(24)}</button>`))}${st('Launcher pressed', tb(`<button class="tb-btn launcher pressed">${mark(24)}</button>`))}
        ${st('Caption buttons', `<div style="background:var(--mica);border-radius:8px;padding:4px">${caps()}</div>`)}${st('Hover', `<div style="background:var(--mica);border-radius:8px;padding:4px">${caps('max')}</div>`)}${st('Close hover (sindoor)', `<div style="background:var(--mica);border-radius:8px;padding:4px">${caps('close')}</div>`)}</div></section>
      <section><h2>Tiles and navigation</h2><div class="bgrid">
        ${st('Quick tile on (dog-ear)', `<div class="qt on" style="width:168px">${ic('wifi')}<div class="lbl"><b>Wi-Fi</b><small>Home Wi-Fi</small></div><span class="more">${ic('chevron-right')}</span></div>`)}
        ${st('Quick tile off', `<div class="qt" style="width:168px">${ic('bluetooth')}<div class="lbl"><b>Bluetooth</b><small>Off</small></div><span class="more">${ic('chevron-right')}</span></div>`)}
        ${st('Quick tile hover', `<div class="qt" style="width:168px;background:var(--surface-2)">${ic('night')}<div class="lbl"><b>Night light</b><small>Off</small></div></div>`)}
        ${st('Nav item', `<div class="nav-i" style="width:240px">${ic('grid')}Apps</div>`)}${st('Nav hover', `<div class="nav-i" style="width:240px;background:var(--hover)">${ic('user')}Accounts</div>`)}${st('Nav selected (dog-ear)', `<div class="nav-i sel" style="width:240px">${ic('shield')}Parental controls</div>`)}</div></section>
      <section><h2>The Khoj logo (the Browser), and the one-colour compass symbol (Start)</h2><div class="bgrid" style="align-items:flex-end">${[16, 24, 32, 48, 96].map((s) => `<div class="cell">${tile('khoj', s)}<small>${s} px</small></div>`).join('')}<div class="cell"><div class="sizes" style="color:var(--ink)">${[16, 24, 32].map((s) => `<svg class="ic" style="width:${s}px;height:${s}px"><use href="#khoj"/></svg>`).join('')}</div><small>One colour: Start, the tray, the lock screen</small></div></div></section>
      <section><h2>App icons at 16, 24, 32 and 48 px</h2><div class="bgrid">${allApps.filter((k) => k !== 'khoj').map((k) => `<div class="cell"><div class="sizes">${tile(k, 16)}${tile(k, 24)}${tile(k, 32)}${tile(k, 48)}</div><small>${k}</small></div>`).join('')}</div></section>
      <section><h2>System glyphs, monoline 1.6 px, at 16 and 24 px</h2><div class="sizes" style="flex-wrap:wrap;gap:12px 18px;align-items:center">${glyphs.map((g) => `<span style="display:inline-flex;gap:6px;align-items:center;color:var(--ink)"><svg class="ic" viewBox="0 0 24 24" style="width:16px;height:16px"><use href="#${g}"/></svg><svg class="ic" viewBox="0 0 24 24" style="width:24px;height:24px"><use href="#${g}"/></svg></span>`).join('')}</div></section>
      <section><h2>Wallpapers</h2><div class="bgrid">${['light', 'dark'].map((m) => `<div class="wp-thumb"><img alt="" src="shared/wallpapers/sahyadri-${m}.svg"><div>Sahyadri, ${m === 'light' ? 'dawn' : 'night'}</div></div>`).join('')}</div></section>`;
  }
  function states() {
    const panel = (title, inner) => `<div class="cell"><div class="state sheet">${inner}</div><small>${title}</small></div>`;
    const skel = '<div style="display:flex;flex-direction:column;gap:12px;padding:8px 0">' + [80, 60, 90, 70].map((w) => `<div style="display:flex;gap:12px;align-items:center"><span class="skel" style="width:28px;height:28px;border-radius:8px"></span><div style="flex:1;display:flex;flex-direction:column;gap:6px"><span class="skel" style="width:${w}%"></span><span class="skel" style="width:${w - 30}%;height:10px"></span></div></div>`).join('') + '</div>';
    return `<h1>Abhrak flyout states, ${theme}</h1><p>Empty, loading and error for the launcher, quick settings and the Today panel. The words say what happened and what to do next.</p>
      <section><h2>Launcher search</h2><div class="bgrid">
        ${panel('Empty: no results', `<div class="field focus">${ic('search')}fotosynthesis</div><div class="empty">${ic('search')}<b>No results for “fotosynthesis”</b><span class="one">Did you mean <span class="link">photosynthesis</span>?</span>It is in Science, Class 7, chapter 1.</div>`)}
        ${panel('Loading', `<div class="field focus">${ic('search')}conduction</div><div style="display:flex;align-items:center;gap:8px;margin-top:16px;font-size:var(--t-s);color:var(--ink-2)"><span class="spin"></span>Searching 10 books</div>${skel}`)}
        ${panel('Error', `<div class="field">${ic('search')}Search apps, books and answers</div><div class="err" style="margin-top:16px">${ic('alert')}<div><b>Book search is getting ready</b><span>Khoj OS is indexing the books you added. Apps still open. Search works again in about 2 minutes.</span></div></div>`)}</div></section>
      <section><h2>Quick settings, Wi-Fi</h2><div class="bgrid">
        ${panel('Empty: no networks', `<div class="empty">${ic('wifi-off')}<b>No Wi-Fi networks found</b>Move closer to the router, or plug in a network cable. Books and Ask work without the internet.</div>`)}
        ${panel('Loading', `<div style="display:flex;align-items:center;gap:8px;font-size:var(--t-s);color:var(--ink-2)"><span class="spin"></span>Looking for networks</div>${skel}`)}
        ${panel('Error', `<div class="qt" style="margin-bottom:12px">${ic('wifi-off')}<div class="lbl"><b>Wi-Fi</b><small>Not connected</small></div></div><div class="err">${ic('alert')}<div><b>Could not join Home Wi-Fi</b><span>The password did not match. Check it with your guardian and try again.</span><div style="margin-top:8px"><button class="btn sm">Try again</button></div></div></div>`)}</div></section>
      <section><h2>Today panel</h2><div class="bgrid">
        ${panel('Empty: all caught up', `<div class="empty">${ic('bell')}<b>You are all caught up</b>New messages from your guardian, Books and updates will show here.</div>`)}
        ${panel('Loading', `<div style="display:flex;align-items:center;gap:8px;font-size:var(--t-s);color:var(--ink-2)"><span class="spin"></span>Loading the school calendar</div>${skel}`)}
        ${panel('Error', `<div class="err">${ic('alert')}<div><b>School calendar not updated</b><span>It updates when this computer is online. Showing the copy from Monday.</span></div></div>`)}</div></section>`;
  }

  // ---------- compose ----------
  let out = sprites;
  const desk = () => small
    ? books('left:10px;top:10px;width:690px;height:500px', 'back') + ask('left:446px;top:52px;width:566px;height:490px', '')
    : books('left:40px;top:28px;width:820px;height:582px', 'back') + ask('left:772px;top:160px;width:556px;height:532px', '');
  if (screen === 'components' || screen === 'states') {
    document.body.classList.add('board');
    document.body.innerHTML = out + (screen === 'components' ? components() : states());
    return;
  }
  out += wp();
  if (screen === 'desktop') out += desk() + taskbar({ focused: 'ask', running: ['books', 'notes'] });
  if (screen === 'start') out += desk() + start() + taskbar({ start: true, running: ['books', 'ask', 'notes'] });
  if (screen === 'quick') out += desk() + quick() + taskbar({ focused: 'ask', running: ['books', 'notes'], qs: true });
  if (screen === 'notif') out += desk() + today() + taskbar({ focused: 'ask', running: ['books', 'notes'], nc: true });
  if (screen === 'parental') out += parental() + taskbar({ focused: 'settings', running: ['books', 'ask', 'notes'] });
  if (screen === 'books') out += library() + taskbar({ focused: 'books', running: ['ask', 'notes'] });
  if (screen === 'ask') out += askApp() + taskbar({ focused: 'ask', running: ['books', 'notes'] });
  if (screen === 'lock') out += lock();
  if (screen === 'timeover') out += timeover();
  if (screen === 'setup') out += setup();
  document.body.innerHTML = out;
})();
