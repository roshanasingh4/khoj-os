// About page: the Khoj OS version (from /about/os-release) and every licence in the image
// (/about/licences/, a copy of /usr/share/doc/khoj-os/LICENSES/ made by release/install-into-rootfs.sh).
import { addStrings, t, esc, onLang, applyI18n, getLang } from '/shared/khoj-os.js';

addStrings({
  en: {
    'about.title': 'About this computer',
    'about.version': 'Khoj OS version',
    'about.version.name': 'Version',
    'about.version.channel': 'Update channel',
    'about.version.build': 'Build',
    'about.version.base': 'Based on',
    'about.channel.stable': 'Stable',
    'about.channel.beta': 'Beta (for testing)',
    'about.channel.dev': 'Development (for testing)',
    'about.licences': 'Licences',
    'about.licences.intro': 'Khoj OS is free software. It is made from many free programs, each with its own licence. You may copy and share Khoj OS under these licences.',
    'about.tab.khoj': 'Khoj OS',
    'about.tab.third': 'Other parts',
    'about.tab.debian': 'Debian packages',
    'about.tab.source': 'Source code',
    'about.khoj.body': 'The Khoj OS programs and screens are under the BSD 3-Clause licence.',
    'about.third.body': 'These parts do not come from Debian: the browser, the tutor model, offline Wikipedia, the voices and the coding tools.',
    'about.debian.count': '{n} Debian packages. Each one keeps its own copyright file.',
    'about.debian.filter': 'Find a package',
    'about.debian.more': 'Showing {shown} of {n}. Type a name to find a package.',
    'about.source.body': 'Anyone may get the source code of every program in Khoj OS. Where to find it, and our written offer, are below and on the release page of this version.',
    'about.source.offer': 'How to get the source code',
    'about.show': 'Show licence',
    'about.close': 'Close',
    'about.version.label': 'Version {v}',
    'about.licence.label': 'Licence: {l}',
    'about.restricted': 'Not in this computer (its licence does not allow sharing)',
    'about.missing': 'This licence text could not be found on this computer.',
    'about.unknown': 'Not known',
  },
  hi: {
    'about.title': 'इस कंप्यूटर के बारे में',
    'about.version': 'Khoj OS संस्करण',
    'about.version.name': 'संस्करण',
    'about.version.channel': 'अपडेट चैनल',
    'about.version.build': 'बिल्ड',
    'about.version.base': 'आधार',
    'about.channel.stable': 'स्थिर',
    'about.channel.beta': 'बीटा (परीक्षण के लिए)',
    'about.channel.dev': 'विकास (परीक्षण के लिए)',
    'about.licences': 'लाइसेंस',
    'about.licences.intro': 'Khoj OS मुफ़्त और मुक्त सॉफ़्टवेयर है। यह कई मुक्त प्रोग्रामों से बना है, और हर प्रोग्राम का अपना लाइसेंस है। इन लाइसेंसों के तहत आप Khoj OS की कॉपी बना सकते हैं और इसे दूसरों को दे सकते हैं।',
    'about.tab.khoj': 'Khoj OS',
    'about.tab.third': 'अन्य हिस्से',
    'about.tab.debian': 'Debian पैकेज',
    'about.tab.source': 'सोर्स कोड',
    'about.khoj.body': 'Khoj OS के प्रोग्राम और स्क्रीन BSD 3-Clause लाइसेंस के तहत हैं।',
    'about.third.body': 'ये हिस्से Debian से नहीं आते: ब्राउज़र, ट्यूटर मॉडल, ऑफ़लाइन विकिपीडिया, आवाज़ें और कोडिंग के टूल।',
    'about.debian.count': '{n} Debian पैकेज। हर पैकेज की अपनी कॉपीराइट फ़ाइल है।',
    'about.debian.filter': 'पैकेज खोजें',
    'about.debian.more': '{n} में से {shown} दिख रहे हैं। पैकेज खोजने के लिए उसका नाम लिखें।',
    'about.source.body': 'Khoj OS के हर प्रोग्राम का सोर्स कोड कोई भी ले सकता है। वह कहाँ मिलेगा, और हमारा लिखित प्रस्ताव, नीचे और इस संस्करण के रिलीज़ पेज पर है।',
    'about.source.offer': 'सोर्स कोड कैसे पाएँ',
    'about.show': 'लाइसेंस देखें',
    'about.close': 'बंद करें',
    'about.version.label': 'संस्करण {v}',
    'about.licence.label': 'लाइसेंस: {l}',
    'about.restricted': 'इस कंप्यूटर में नहीं है (इसका लाइसेंस इसे बाँटने की अनुमति नहीं देता)',
    'about.missing': 'यह लाइसेंस इस कंप्यूटर पर नहीं मिला।',
    'about.unknown': 'पता नहीं',
  },
});

const BASE = '/about/licences/';
const MAX_ROWS = 200;
let osRelease = {};
let third = [];
let debian = [];

async function text(path) {
  const r = await fetch(path, { cache: 'no-cache' });
  if (!r.ok) throw new Error(String(r.status));
  return r.text();
}

function tsv(body) {
  const lines = body.split('\n').filter((l) => l.trim());
  const head = (lines.shift() || '').split('\t');
  return lines.map((l) => {
    const parts = l.split('\t');
    return Object.fromEntries(head.map((h, i) => [h, parts[i] || '']));
  });
}

function parseOsRelease(body) {
  const out = {};
  for (const line of body.split('\n')) {
    const m = /^([A-Z0-9_]+)=(.*)$/.exec(line.trim());
    if (m) out[m[1]] = m[2].replace(/^"(.*)"$/, '$1');
  }
  return out;
}

function renderVersion() {
  const ch = osRelease.KHOJ_CHANNEL || 'dev';
  document.getElementById('v-name').textContent = osRelease.VERSION || osRelease.VERSION_ID || t('about.unknown');
  document.getElementById('v-channel').textContent = t(`about.channel.${ch}`) || ch;
  document.getElementById('v-build').textContent = osRelease.BUILD_ID || t('about.unknown');
  const deb = osRelease.KHOJ_DEBIAN_VERSION ? ` ${osRelease.KHOJ_DEBIAN_VERSION}` : '';
  document.getElementById('v-base').textContent = `Debian${deb} (${osRelease.VERSION_CODENAME || 'trixie'})`;
}

function item({ name, meta, flag, file }) {
  const li = document.createElement('li');
  li.innerHTML = `<span class="about-name">${esc(name)}</span>` +
    meta.map((m) => `<span class="about-meta">${esc(m)}</span>`).join('') +
    (flag ? `<span class="about-meta about-flag">${esc(flag)}</span>` : '') +
    (file ? `<button type="button" class="k-btn k-btn--quiet" data-text="${esc(file)}">${esc(t('about.show'))}</button>` : '');
  return li;
}

function renderThird() {
  const ul = document.getElementById('third-list');
  ul.replaceChildren(...third.filter((r) => r.id !== 'khoj-os').map((r) => {
    const restricted = r.terms === 'restricted';
    return item({
      name: r.name,
      meta: [
        restricted ? '' : t('about.version.label', { v: r.version }),
        t('about.licence.label', { l: r.licence }),
        r.source,
      ].filter(Boolean),
      flag: restricted ? t('about.restricted') : '',
      file: !restricted && r.licence_file ? `third-party/${r.licence_file}` : '',
    });
  }));
}

function renderDebian() {
  const q = document.getElementById('debian-filter').value.trim().toLowerCase();
  const rows = q ? debian.filter((r) => r.package.toLowerCase().includes(q) || r.licences.toLowerCase().includes(q)) : debian;
  document.getElementById('debian-count').textContent = t('about.debian.count', { n: debian.length });
  const shown = rows.slice(0, MAX_ROWS);
  document.getElementById('debian-list').replaceChildren(...shown.map((r) => item({
    name: r.package,
    meta: [t('about.version.label', { v: r.version }), r.licences ? t('about.licence.label', { l: r.licences }) : ''].filter(Boolean),
    file: r.copyright,
  })));
  const more = document.getElementById('debian-more');
  more.hidden = rows.length <= MAX_ROWS;
  more.textContent = t('about.debian.more', { shown: shown.length, n: rows.length });
}

async function showText(file, title) {
  const box = document.getElementById('text');
  const body = document.getElementById('text-body');
  document.getElementById('t-h').textContent = title || file;
  box.hidden = false;
  try {
    // Only files inside the licences folder (no "..", no absolute paths).
    if (!/^[A-Za-z0-9._+~-]+(\/[A-Za-z0-9._+~-]+)*$/.test(file) || file.split('/').includes('..')) throw new Error('bad');
    body.textContent = await text(BASE + file.split('/').map(encodeURIComponent).join('/'));
  } catch {
    body.textContent = t('about.missing');
  }
  box.scrollIntoView({ block: 'start', behavior: 'smooth' });
  body.focus();
}

function selectTab(name) {
  for (const b of document.querySelectorAll('[data-tab]')) b.setAttribute('aria-checked', String(b.dataset.tab === name));
  for (const p of document.querySelectorAll('[data-panel]')) p.hidden = p.dataset.panel !== name;
}

function renderAll() {
  renderVersion();
  renderThird();
  renderDebian();
  applyI18n(document);
}

document.addEventListener('click', (e) => {
  const tab = e.target.closest('[data-tab]');
  if (tab) { selectTab(tab.dataset.tab); return; }
  const btn = e.target.closest('[data-text]');
  if (btn) {
    const name = btn.dataset.title || btn.closest('li')?.querySelector('.about-name')?.textContent || btn.textContent;
    showText(btn.dataset.text, name);
    return;
  }
  if (e.target.closest('#text-close')) document.getElementById('text').hidden = true;
});
document.getElementById('debian-filter').addEventListener('input', renderDebian);
onLang(renderAll);

(async () => {
  const [os, tp, deb] = await Promise.allSettled([
    text('/about/os-release'), text(BASE + 'third-party.tsv'), text(BASE + 'debian-packages.tsv'),
  ]);
  if (os.status === 'fulfilled') osRelease = parseOsRelease(os.value);
  if (tp.status === 'fulfilled') third = tsv(tp.value);
  if (deb.status === 'fulfilled') debian = tsv(deb.value);
  document.documentElement.lang = getLang();
  renderAll();
})();
