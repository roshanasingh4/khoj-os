// Test page: a PDF page drawn by pdf.js, as in the Books reader, with a reader view of its text. ?lang=en|hi
import { openReaderView, setLang } from '/reader-mode/reader-mode.js';

const lang = new URLSearchParams(location.search).get('lang') === 'hi' ? 'hi' : 'en';
if (window.KhojOS) await window.KhojOS.setLang(lang, false);
await setLang(lang);
const pdfjs = await import('/vendor/pdfjs/pdf.min.mjs');
pdfjs.GlobalWorkerOptions.workerSrc = '/vendor/pdfjs/pdf.worker.min.mjs';
const doc = await pdfjs.getDocument({ url: `/gen/story-${lang}.pdf`, isEvalSupported: false, cMapUrl: '/vendor/pdfjs-cmaps/', cMapPacked: true }).promise;
const page = await doc.getPage(1);
const vp = page.getViewport({ scale: 1.2 });
const canvas = document.getElementById('page');
canvas.width = vp.width; canvas.height = vp.height;
await page.render({ canvasContext: canvas.getContext('2d'), viewport: vp }).promise;
const btn = document.getElementById('open');
btn.disabled = false;
btn.textContent = lang === 'hi' ? 'पढ़ने का दृश्य' : 'Reader view';
btn.addEventListener('click', async () => { window.view = await openReaderView({ pdfPage: page, title: lang === 'hi' ? 'पंच परमेश्वर, पेज 1' : 'The Postmaster, page 1' }); });
window.page = page;
document.documentElement.dataset.ready = '1';
