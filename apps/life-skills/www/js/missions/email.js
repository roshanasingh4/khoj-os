// Mission: a practice inbox. Write an email with a subject, reply with an attachment, and report a phishing email.
import { t } from '/shared/khoj-os.js';
import { h, tx, ic, practiceFrame, note } from '../ui.js';

const ME = 'you@student.example';
const OFFICE = 'office@school.example';

const strings = {
  en: {
    'email.title': 'Send an email',
    'email.desc': 'Use a practice inbox: write a new email, reply with a file attached, and spot the fake email before it fools you.',
    'email.task.compose': 'Write a new email to the school office',
    'email.tip.compose': `Send it to ${OFFICE} with a clear subject, like "Leave on Monday".`,
    'email.task.reply': 'Reply to your teacher with your project attached',
    'email.tip.reply': 'Open the teacher\'s email, press Reply, and attach Science_Project.pdf.',
    'email.task.phish': 'Find the fake email and report it',
    'email.tip.phish': 'Look at who sent it, and what it asks you to do.',
    'email.brand': 'Dakiya Mail (practice)',
    'email.inbox': 'Inbox', 'email.sent': 'Sent', 'email.spam': 'Reported',
    'email.new': 'Write',
    'email.empty': 'Nothing here yet.',
    'email.pick': 'Choose an email to read it.',
    'email.from': 'From', 'email.to': 'To', 'email.subject': 'Subject', 'email.body': 'Message',
    'email.attach': 'Attach a file', 'email.attached': 'Attached', 'email.remove': 'Remove',
    'email.send': 'Send', 'email.cancel': 'Discard',
    'email.reply': 'Reply', 'email.report': 'Report as fake',
    'email.files': 'Files on this computer (practice)',
    'email.e.to': 'Type a full email address, like name@school.example.',
    'email.e.subject': 'Add a subject so the person knows what your email is about.',
    'email.e.body': 'Write a message.',
    'email.e.forgot': 'Your message says "attached", but nothing is attached. Attach the file first.',
    'email.e.office': `For this task, send the email to ${OFFICE}.`,
    'email.e.needfile': 'Your teacher asked for the project file. Attach Science_Project.pdf.',
    'email.sent.toast': 'Email sent',
    'email.reported': 'Reported. The email was moved out of your inbox.',
    'email.notfake': 'This email is real. Reporting it would hide a message you need.',
    'email.trap.h': 'Good thing this is practice.',
    'email.trap.body': 'In real life, a link like this can open a page that steals your password or money. Go back and press “Report as fake”.',
    'email.trap.back': 'Go back',
    'email.m1.from': 'Class teacher', 'email.m1.subject': 'Send your science project by Friday',
    'email.m1.body': 'Dear students,\n\nPlease reply to this email with your science project attached, by Friday. Use the PDF you made in class.\n\nThank you,\nClass teacher',
    'email.m2.from': 'Scholarship Award Team',
    'email.m2.subject': 'URGENT: ₹25,000 scholarship approved for you!!!',
    'email.m2.body': 'Congratulations! You have been selected for a ₹25,000 scholarship.\n\nTo receive the money today, click the link below and enter your bank details and the OTP you get. Only 2 hours left!\n\nScholarship Award Team',
    'email.m2.link': 'Claim your ₹25,000 now',
    'email.m3.from': 'School library', 'email.m3.subject': 'New books this week',
    'email.m3.body': 'Hello,\n\nTen new storybooks in Hindi and English are on the shelf this week. Come and borrow one!\n\nSchool library',
    'email.q1': 'An email says you won money and asks for your OTP. What is it most likely?',
    'email.q1.a': 'A real prize', 'email.q1.b': 'A fake email trying to steal from you', 'email.q1.c': 'A message from your school',
    'email.q1.why': 'No real organisation asks for your OTP or bank details by email. Report it and delete it.',
    'email.q2': 'Where do you write what your email is about, in a few words?',
    'email.q2.a': 'The subject', 'email.q2.b': 'The To box', 'email.q2.c': 'The attachment',
    'email.q2.why': 'The subject is the short line people see in their inbox before they open your email.',
    'email.q3': 'You wrote "I have attached my form". What must you check before pressing Send?',
    'email.q3.a': 'That the file really is attached', 'email.q3.b': 'That the email is very long', 'email.q3.c': 'Nothing',
    'email.q3.why': 'Forgetting the attachment is the most common email mistake. Look for the file name above Send.',
  },
  hi: {
    'email.title': 'ईमेल भेजो',
    'email.desc': 'अभ्यास इनबॉक्स में नया ईमेल लिखो, फ़ाइल जोड़कर जवाब दो, और नकली ईमेल को पहचानो, इससे पहले कि वह तुम्हें धोखा दे।',
    'email.task.compose': 'स्कूल ऑफ़िस को नया ईमेल लिखो',
    'email.tip.compose': `इसे office@school.example पर भेजो, साफ़ विषय के साथ, जैसे "सोमवार की छुट्टी"।`,
    'email.task.reply': 'अपने शिक्षक को प्रोजेक्ट जोड़कर जवाब दो',
    'email.tip.reply': 'शिक्षक का ईमेल खोलो, "जवाब दें" दबाओ, और Science_Project.pdf जोड़ो।',
    'email.task.phish': 'नकली ईमेल ढूँढो और उसकी शिकायत करो',
    'email.tip.phish': 'देखो कि किसने भेजा है, और वह तुमसे क्या करवाना चाहता है।',
    'email.brand': 'डाकिया मेल (अभ्यास)',
    'email.inbox': 'इनबॉक्स', 'email.sent': 'भेजे गए', 'email.spam': 'शिकायत की गई',
    'email.new': 'लिखें',
    'email.empty': 'यहाँ अभी कुछ नहीं है।',
    'email.pick': 'पढ़ने के लिए कोई ईमेल चुनें।',
    'email.from': 'भेजने वाला', 'email.to': 'किसको', 'email.subject': 'विषय', 'email.body': 'संदेश',
    'email.attach': 'फ़ाइल जोड़ें', 'email.attached': 'जुड़ी फ़ाइल', 'email.remove': 'हटाएँ',
    'email.send': 'भेजें', 'email.cancel': 'रद्द करें',
    'email.reply': 'जवाब दें', 'email.report': 'नकली बताकर शिकायत करें',
    'email.files': 'इस कंप्यूटर की फ़ाइलें (अभ्यास)',
    'email.e.to': 'पूरा ईमेल पता लिखें, जैसे name@school.example',
    'email.e.subject': 'विषय लिखें, ताकि पढ़ने वाले को पता चले कि ईमेल किस बारे में है।',
    'email.e.body': 'कोई संदेश लिखें।',
    'email.e.forgot': 'आपके संदेश में "जोड़ी है" लिखा है, पर कोई फ़ाइल नहीं जुड़ी। पहले फ़ाइल जोड़ें।',
    'email.e.office': `इस काम के लिए ईमेल office@school.example पर भेजो।`,
    'email.e.needfile': 'शिक्षक ने प्रोजेक्ट फ़ाइल माँगी है। Science_Project.pdf जोड़ो।',
    'email.sent.toast': 'ईमेल भेज दिया',
    'email.reported': 'शिकायत हो गई। ईमेल इनबॉक्स से हटा दिया गया।',
    'email.notfake': 'यह ईमेल असली है। इसकी शिकायत करने से ज़रूरी संदेश छिप जाएगा।',
    'email.trap.h': 'अच्छा हुआ, यह सिर्फ़ अभ्यास है।',
    'email.trap.body': 'असल ज़िंदगी में ऐसा लिंक कोई ऐसा पेज खोल सकता है जो तुम्हारा पासवर्ड या पैसे चुरा ले। वापस जाओ और “नकली बताकर शिकायत करें” दबाओ।',
    'email.trap.back': 'वापस जाओ',
    'email.m1.from': 'कक्षा शिक्षक', 'email.m1.subject': 'शुक्रवार तक अपना विज्ञान प्रोजेक्ट भेजें',
    'email.m1.body': 'प्रिय छात्रों,\n\nशुक्रवार तक इस ईमेल का जवाब दें और उसमें अपना विज्ञान प्रोजेक्ट जोड़ें। कक्षा में बनाई PDF ही भेजें।\n\nधन्यवाद,\nकक्षा शिक्षक',
    'email.m2.from': 'छात्रवृत्ति पुरस्कार टीम',
    'email.m2.subject': 'तुरंत: आपके लिए ₹25,000 की छात्रवृत्ति मंज़ूर!!!',
    'email.m2.body': 'बधाई हो! आपको ₹25,000 की छात्रवृत्ति के लिए चुना गया है।\n\nआज ही पैसे पाने के लिए नीचे के लिंक पर क्लिक करें और अपने बैंक की जानकारी और आया हुआ OTP डालें। सिर्फ़ 2 घंटे बाकी!\n\nछात्रवृत्ति पुरस्कार टीम',
    'email.m2.link': 'अभी अपने ₹25,000 लें',
    'email.m3.from': 'स्कूल पुस्तकालय', 'email.m3.subject': 'इस हफ़्ते की नई किताबें',
    'email.m3.body': 'नमस्ते,\n\nइस हफ़्ते हिन्दी और अंग्रेज़ी की दस नई कहानी की किताबें आई हैं। आइए और एक ले जाइए!\n\nस्कूल पुस्तकालय',
    'email.q1': 'ईमेल कहता है कि तुमने पैसे जीते हैं और तुम्हारा OTP माँगता है। यह क्या है?',
    'email.q1.a': 'असली इनाम', 'email.q1.b': 'तुमसे चोरी करने वाला नकली ईमेल', 'email.q1.c': 'स्कूल का संदेश',
    'email.q1.why': 'कोई भी असली संस्था ईमेल पर OTP या बैंक की जानकारी नहीं माँगती। शिकायत करो और हटा दो।',
    'email.q2': 'ईमेल किस बारे में है, यह कुछ शब्दों में कहाँ लिखते हैं?',
    'email.q2.a': 'विषय में', 'email.q2.b': '"किसको" वाले खाने में', 'email.q2.c': 'जुड़ी फ़ाइल में',
    'email.q2.why': 'विषय वह छोटी लाइन है जो ईमेल खोलने से पहले इनबॉक्स में दिखती है।',
    'email.q3': 'तुमने लिखा "मैंने अपना फ़ॉर्म जोड़ा है"। भेजने से पहले क्या जाँचना ज़रूरी है?',
    'email.q3.a': 'कि फ़ाइल सच में जुड़ी है', 'email.q3.b': 'कि ईमेल बहुत लंबा है', 'email.q3.c': 'कुछ नहीं',
    'email.q3.why': 'फ़ाइल जोड़ना भूल जाना ईमेल की सबसे आम गलती है। "भेजें" बटन के ऊपर फ़ाइल का नाम देखो।',
  },
};

const FILES = ['Science_Project.pdf', 'Holiday_Photo.jpg', 'Marksheet_Class9.pdf'];
const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/;
const MENTIONS_FILE = /attach|enclos|जोड़|संलग्न/i;

function render(stage, api) {
  const mails = [
    { id: 'm2', folder: 'inbox', fromKey: 'email.m2.from', addr: 'award-team@free-scholarship-money.example', subjectKey: 'email.m2.subject',
      bodyKey: 'email.m2.body', fake: true, time: '09:12' },
    { id: 'm1', folder: 'inbox', fromKey: 'email.m1.from', addr: 'teacher@school.example', subjectKey: 'email.m1.subject',
      bodyKey: 'email.m1.body', time: '08:30' },
    { id: 'm3', folder: 'inbox', fromKey: 'email.m3.from', addr: 'library@school.example', subjectKey: 'email.m3.subject',
      bodyKey: 'email.m3.body', time: 'Mon' },
  ];
  let folder = 'inbox', open = null, compose = null;

  const folderNav = h('nav', { class: 'ls-mail-folders' });
  const listEl = h('div', { class: 'ls-mail-list', role: 'list' });
  const pane = h('div', { class: 'ls-mail-pane' });

  function draw() {
    folderNav.replaceChildren(
      h('button', { class: 'k-btn k-btn--primary ls-mail-new', 'data-test': 'mail-new', onclick: () => startCompose() }, ic('pencil'), tx('email.new')),
      ...['inbox', 'sent', 'spam'].map(f => h('button', { class: 'ls-mail-folder', 'aria-pressed': String(folder === f),
        'data-test': `mail-folder-${f}`, onclick: () => { folder = f; open = null; compose = null; draw(); } },
      tx(`email.${f}`), h('span', { class: 'ls-mail-n' }, String(mails.filter(m => m.folder === f).length)))));
    const items = mails.filter(m => m.folder === folder);
    listEl.replaceChildren(...(items.length ? items.map(m => h('button', {
      class: `ls-mail-item ${open === m ? 'is-open' : ''}`, role: 'listitem', 'data-test': `mail-${m.id}`,
      onclick: () => { open = m; compose = null; draw(); },
    }, h('span', { class: 'ls-mail-who' }, m.fromKey ? tx(m.fromKey) : m.to),
    h('span', { class: 'ls-mail-subj' }, m.subjectKey ? tx(m.subjectKey) : m.subject),
    h('span', { class: 'ls-mail-time' }, m.time))) : [tx('email.empty', 'p', { class: 'ls-mail-none' })]));
    if (compose) pane.replaceChildren(compose);
    else if (open) pane.replaceChildren(reader(open));
    else pane.replaceChildren(tx('email.pick', 'p', { class: 'ls-mail-none' }));
  }

  function reader(m) {
    const body = h('div', { class: 'ls-mail-body k-selectable' }, m.bodyKey ? t(m.bodyKey) : m.body);
    if (m.fake) {
      body.append(h('p', {}, h('button', { class: 'ls-fake-link', 'data-test': 'phish-link', onclick: trap }, tx('email.m2.link'))));
    }
    const actions = m.folder === 'inbox' ? h('div', { class: 'ls-mail-actions' },
      h('button', { class: 'k-btn', 'data-test': 'mail-reply', onclick: () => startCompose(m) }, ic('reply'), tx('email.reply')),
      h('button', { class: 'k-btn k-btn--quiet', 'data-test': 'mail-report', onclick: () => report(m) }, ic('flag'), tx('email.report'))) : null;
    return h('article', { class: 'ls-mail-read' },
      h('h3', { class: 'ls-mail-h' }, m.subjectKey ? tx(m.subjectKey) : m.subject),
      h('p', { class: 'ls-mail-meta' }, tx(m.folder === 'sent' ? 'email.to' : 'email.from', 'span', { class: 'ls-mail-label' }), ' ',
        m.fromKey ? h('span', {}, tx(m.fromKey), ' ') : null,
        h('span', { class: 'ls-mail-addr' }, `<${m.addr || m.to}>`)),
      m.files?.length ? h('p', { class: 'ls-mail-files' }, ic('clip'), m.files.join(', ')) : null,
      body, actions);
  }

  function report(m) {
    if (!m.fake) { note({ kind: 'warn', title: t('email.notfake'), timeout: 5000 }); return; }
    m.folder = 'spam';
    open = null;
    note({ title: t('email.reported'), iconName: 'check', timeout: 4000 });
    api.complete('phish');
    draw();
  }

  function trap() {
    pane.replaceChildren(h('div', { class: 'ls-trap', role: 'alert', 'data-test': 'phish-trap' },
      ic('alert', 'ls-trap-icon'), tx('email.trap.h', 'h3', { class: 'ls-mail-h' }), tx('email.trap.body', 'p'),
      h('button', { class: 'k-btn k-btn--primary', onclick: () => draw() }, tx('email.trap.back'))));
  }

  function startCompose(replyTo) {
    open = null;
    const files = [];
    const to = h('input', { class: 'k-input', id: 'c-to', autocomplete: 'off', 'data-test': 'c-to', value: replyTo ? replyTo.addr : '' });
    const subject = h('input', { class: 'k-input', id: 'c-subject', autocomplete: 'off', 'data-test': 'c-subject',
      value: replyTo ? `Re: ${t(replyTo.subjectKey)}` : '' });
    const body = h('textarea', { class: 'k-input ls-mail-text', id: 'c-body', rows: '6', 'data-test': 'c-body' });
    const err = h('p', { class: 'k-field-error', role: 'alert', hidden: true, 'data-test': 'c-error' });
    const fileList = h('div', { class: 'ls-mail-attached' });
    const picker = h('div', { class: 'ls-picker', hidden: true },
      tx('email.files', 'p', { class: 'k-field-label' }),
      ...FILES.map(f => h('button', { type: 'button', class: 'ls-picker-file', 'data-test': `pick-${f}`,
        onclick: () => { if (!files.includes(f)) files.push(f); picker.hidden = true; drawFiles(); } },
      ic(f.endsWith('.pdf') ? 'pdf' : 'photo'), f)));
    const drawFiles = () => fileList.replaceChildren(...files.map(f => h('span', { class: 'ls-file-chip' }, ic('clip'), f,
      h('button', { type: 'button', class: 'k-btn k-btn--quiet ls-chip-x', 'aria-label': t('email.remove'),
        onclick: () => { files.splice(files.indexOf(f), 1); drawFiles(); } }, ic('close')))));
    const row = (id, key, el) => h('div', { class: 'ls-mail-row' }, h('label', { for: id, class: 'ls-mail-label' }, tx(key)), el);
    const fail = key => { err.textContent = t(key); err.hidden = false; };
    const send = e => {
      e.preventDefault();
      err.hidden = true;
      const toV = to.value.trim(), subj = subject.value.trim(), text = body.value.trim();
      if (!EMAIL_RE.test(toV)) return fail('email.e.to');
      if (!subj) return fail('email.e.subject');
      if (!text) return fail('email.e.body');
      if (MENTIONS_FILE.test(text) && !files.length) return fail('email.e.forgot');
      if (replyTo?.id === 'm1' && !files.includes('Science_Project.pdf')) return fail('email.e.needfile');
      if (!replyTo && toV.toLowerCase() !== OFFICE && !api.isDone('compose')) return fail('email.e.office');
      mails.unshift({ id: `s${mails.length}`, folder: 'sent', to: toV, addr: toV, subject: subj, body: text, files: [...files], time: t('email.sent') });
      if (replyTo?.id === 'm1') api.complete('reply');
      else if (!replyTo && toV.toLowerCase() === OFFICE) api.complete('compose');
      note({ title: t('email.sent.toast'), iconName: 'check', timeout: 3000 });
      compose = null;
      folder = 'sent';
      draw();
    };
    compose = h('form', { class: 'ls-compose', onsubmit: send, novalidate: true },
      row('c-to', 'email.to', to), row('c-subject', 'email.subject', subject),
      h('label', { for: 'c-body', class: 'k-visually-hidden' }, tx('email.body')), body,
      fileList, picker, err,
      h('div', { class: 'ls-mail-actions' },
        h('button', { class: 'k-btn k-btn--primary', type: 'submit', 'data-test': 'c-send' }, ic('send'), tx('email.send')),
        h('button', { class: 'k-btn', type: 'button', 'data-test': 'c-attach', onclick: () => { picker.hidden = !picker.hidden; } }, ic('clip'), tx('email.attach')),
        h('button', { class: 'k-btn k-btn--quiet', type: 'button', onclick: () => { compose = null; draw(); } }, tx('email.cancel'))));
    draw();
    (replyTo ? body : to).focus();
  }

  const app = h('div', { class: 'ls-mail' }, h('div', { class: 'ls-mail-me' }, ME), folderNav, listEl, pane);
  stage.replaceChildren(practiceFrame('email.brand', app, { tone: 'indigo', address: 'dakiya-mail.example/inbox' }));
  draw();
}

export default {
  id: 'email', icon: 'mail', minutes: 10, tone: 'indigo', strings,
  tasks: ['compose', 'reply', 'phish'],
  quiz: [
    { q: 'email.q1', options: ['email.q1.a', 'email.q1.b', 'email.q1.c'], answer: 1, why: 'email.q1.why' },
    { q: 'email.q2', options: ['email.q2.a', 'email.q2.b', 'email.q2.c'], answer: 0, why: 'email.q2.why' },
    { q: 'email.q3', options: ['email.q3.a', 'email.q3.b', 'email.q3.c'], answer: 0, why: 'email.q3.why' },
  ],
  render,
};
