// Government schemes: links to official government portals only (gov.in / nic.in), grouped by need.
import { esc, getLang, onLang, t } from '/shared/khoj-os.js';
import { wirePage } from '/p/page.js';
import { ready } from '/p/common.js';

await ready; // the strings (i18n catalogs)

wirePage();

// Every URL here must be an official portal of the Government of India. profiles/ci/check-links.sh refuses any
// host that does not end in .gov.in or .nic.in.
export const GROUPS = [
  ['sc.find', [
    ['https://www.myscheme.gov.in/', 'myScheme', 'मायस्कीम', 'Answer a few questions to find the schemes your family can get.', 'कुछ सवालों के जवाब दें और जानें कि आपके परिवार को कौन-सी योजनाएँ मिल सकती हैं।'],
    ['https://www.india.gov.in/', 'National Portal of India', 'भारत का राष्ट्रीय पोर्टल', 'Every government service in one place.', 'सरकार की सभी सेवाएँ एक जगह।'],
  ]],
  ['sc.money', [
    ['https://pmkisan.gov.in/', 'PM-KISAN', 'पीएम-किसान', 'Income support for farmer families: check your status.', 'किसान परिवारों के लिए आय सहायता: अपनी स्थिति देखें।'],
    ['https://pmjdy.gov.in/', 'Pradhan Mantri Jan Dhan Yojana', 'प्रधानमंत्री जन धन योजना', 'A free bank account with RuPay card and insurance.', 'मुफ़्त बैंक खाता, रुपे कार्ड और बीमा के साथ।'],
    ['https://eshram.gov.in/', 'e-Shram', 'ई-श्रम', 'Register as an unorganised worker for social security.', 'असंगठित कामगार के रूप में पंजीकरण, सामाजिक सुरक्षा के लिए।'],
  ]],
  ['sc.health', [
    ['https://pmjay.gov.in/', 'Ayushman Bharat PM-JAY', 'आयुष्मान भारत पीएम-जय', 'Free hospital care up to Rs 5 lakh a year for eligible families.', 'पात्र परिवारों के लिए हर साल 5 लाख रुपये तक का मुफ़्त अस्पताल इलाज।'],
  ]],
  ['sc.docs', [
    ['https://uidai.gov.in/', 'Aadhaar (UIDAI)', 'आधार (यूआईडीएआई)', 'Update your Aadhaar details or find an enrolment centre.', 'अपना आधार अपडेट करें या नामांकन केंद्र खोजें।'],
    ['https://www.digilocker.gov.in/', 'DigiLocker', 'डिजीलॉकर', 'Keep official copies of your certificates and documents.', 'अपने प्रमाणपत्रों और दस्तावेज़ों की सरकारी प्रतियाँ रखें।'],
    ['https://web.umang.gov.in/', 'UMANG', 'उमंग', 'Many central and state services in one app.', 'केंद्र और राज्य की कई सेवाएँ एक ऐप में।'],
  ]],
  ['sc.study', [
    ['https://scholarships.gov.in/', 'National Scholarship Portal', 'राष्ट्रीय छात्रवृत्ति पोर्टल', 'Apply for scholarships for school and college students.', 'स्कूल और कॉलेज के विद्यार्थियों की छात्रवृत्ति के लिए आवेदन करें।'],
  ]],
  ['sc.jobs', [
    ['https://www.ncs.gov.in/', 'National Career Service', 'राष्ट्रीय करियर सेवा', 'Search for jobs and job fairs near you.', 'अपने पास की नौकरियाँ और रोज़गार मेले खोजें।'],
    ['https://www.skillindiadigital.gov.in/', 'Skill India Digital', 'स्किल इंडिया डिजिटल', 'Free courses to learn a trade or skill.', 'कोई काम या हुनर सीखने के मुफ़्त कोर्स।'],
  ]],
  ['sc.home', [
    ['https://pmayg.nic.in/', 'PM Awas Yojana (Gramin)', 'प्रधानमंत्री आवास योजना (ग्रामीण)', 'Help to build a pucca house in villages.', 'गाँवों में पक्का घर बनाने में मदद।'],
    ['https://nfsa.gov.in/', 'Ration card (NFSA)', 'राशन कार्ड (एनएफ़एसए)', 'Food grains under the National Food Security Act.', 'राष्ट्रीय खाद्य सुरक्षा कानून के तहत अनाज।'],
  ]],
];

function render() {
  const hi = getLang() === 'hi';
  document.getElementById('groups').innerHTML = GROUPS.map(([key, links]) => `<section class="kp-group">
    <h2>${esc(t(key))}</h2>
    <ul class="kp-links">${links.map(([url, en, hiName, enBody, hiBody]) => `<li><a href="${esc(url)}" rel="noreferrer">
      <span class="kp-link-title">${esc(hi ? hiName : en)}</span>
      <span class="kp-link-body">${esc(hi ? hiBody : enBody)}</span>
      <span class="kp-link-host">${esc(new URL(url).host)}</span>
      <svg class="k-icon" aria-hidden="true"><use href="/shared/icons.svg#chevron-right"></use></svg></a></li>`).join('')}</ul>
  </section>`).join('');
}
onLang(render);
render();
