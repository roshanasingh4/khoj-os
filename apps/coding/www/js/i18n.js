// Interface text in English and Hindi. The language comes from ?lang=en|hi (the shell passes the student's
// language), then from the last choice on this device, then English.
const STRINGS = {
  en: {
    coding: "Coding",
    homeTitle: "What do you want to make today?",
    pythonTitle: "Python",
    pythonBlurb: "Type real code and run it.",
    blocksTitle: "Blocks",
    blocksBlurb: "Snap blocks together to build a program.",
    otherLang: "हिन्दी",
    lesson: "Lesson",
    run: "Run",
    stop: "Stop",
    output: "Output",
    pythonCode: "Python code from your blocks",
    loading: "Getting Python ready…",
    ready: "Ready",
    running: "Running…",
    finished: "Finished",
    stopped: "Stopped",
    failed: "Python could not start on this computer.",
    noOutput: "The program ran but printed nothing. Use print() to show something.",
    noInput: "input() does not work here yet. Put the value in your code instead, like name = \"Asha\".",
    done: "Well done! Your output matches.",
    prev: "Previous",
    next: "Next",
    toolboxWords: "Words",
    toolboxMaths: "Maths",
    toolboxLoops: "Loops",
    toolboxLogic: "Logic",
    toolboxVariables: "Variables",
  },
  hi: {
    coding: "कोडिंग",
    homeTitle: "आज क्या बनाना है?",
    pythonTitle: "Python",
    pythonBlurb: "असली कोड लिखो और चलाओ।",
    blocksTitle: "ब्लॉक",
    blocksBlurb: "ब्लॉक जोड़कर प्रोग्राम बनाओ।",
    otherLang: "English",
    lesson: "पाठ",
    run: "चलाओ",
    stop: "रोको",
    output: "नतीजा",
    pythonCode: "तुम्हारे ब्लॉक का Python कोड",
    loading: "Python तैयार हो रहा है…",
    ready: "तैयार",
    running: "चल रहा है…",
    finished: "पूरा हुआ",
    stopped: "रोक दिया",
    failed: "इस कंप्यूटर पर Python शुरू नहीं हो सका।",
    noOutput: "प्रोग्राम चला, पर कुछ नहीं छपा। कुछ दिखाने के लिए print() लगाओ।",
    noInput: "input() यहाँ अभी काम नहीं करता। मान सीधे कोड में लिखो, जैसे name = \"Asha\"।",
    done: "शाबाश! तुम्हारा नतीजा सही है।",
    prev: "पिछला",
    next: "अगला",
    toolboxWords: "शब्द",
    toolboxMaths: "गणित",
    toolboxLoops: "दोहराना",
    toolboxLogic: "तर्क",
    toolboxVariables: "चर",
  },
};

export function currentLang() {
  const q = new URLSearchParams(location.search).get("lang");
  if (q === "en" || q === "hi") {
    try { localStorage.setItem("khoj.coding.lang", q); } catch {}
    return q;
  }
  try {
    const saved = localStorage.getItem("khoj.coding.lang");
    if (saved === "en" || saved === "hi") return saved;
  } catch {}
  return "en";
}

export const lang = currentLang();
export const t = (key) => STRINGS[lang][key] ?? STRINGS.en[key] ?? key;
export const pick = (value) => (value && typeof value === "object" ? value[lang] ?? value.en : value);

// Fills [data-t] elements, sets <html lang>, and wires the language switch.
export function applyStrings(root = document) {
  document.documentElement.lang = lang;
  for (const el of root.querySelectorAll("[data-t]")) el.textContent = t(el.dataset.t);
  const sw = document.getElementById("lang-switch");
  if (sw) {
    sw.textContent = t("otherLang");
    sw.lang = lang === "en" ? "hi" : "en";
    sw.addEventListener("click", () => {
      const u = new URL(location.href);
      u.searchParams.set("lang", lang === "en" ? "hi" : "en");
      location.replace(u);
    });
  }
}
