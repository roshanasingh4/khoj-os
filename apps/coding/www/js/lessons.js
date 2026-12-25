// Starter lessons. Each has English and Hindi text.
// "starter" is what the untouched starter code prints: that never counts as done.
// "expected" is the exact output of the finished task; open tasks ("your own name") have a "rule" instead, which gets
// the printed lines and says whether they have the right shape.
const lines = (n, f) => Array.from({ length: n }, (_, k) => f(k + 1)).join("\n");
const table = (n) => lines(10, (i) => `${n} x ${i} = ${n * i}`);
const twoLines = (first) => (out) => out.length >= 2 && out[0] === first && out.slice(1).some((l) => l.trim() !== "");
export const pythonLessons = [
  {
    id: "namaste",
    title: { en: "Say namaste", hi: "नमस्ते बोलो" },
    body: {
      en: "print() shows words on the screen. Put the words inside quotes, then press Run.",
      hi: "print() स्क्रीन पर शब्द दिखाता है। शब्दों को उल्टे कॉमा \" \" के अंदर लिखो, फिर चलाओ दबाओ।",
    },
    task: {
      en: "Add a second line that prints your own name.",
      hi: "एक और लाइन जोड़ो जो तुम्हारा नाम छापे।",
    },
    code: 'print("namaste")\n',
    starter: "namaste",
    rule: twoLines("namaste"),
  },
  {
    id: "variables",
    title: { en: "Boxes with names", hi: "नाम वाले डिब्बे" },
    body: {
      en: "A variable is a box with a name. name = \"Asha\" puts the word Asha in a box called name.",
      hi: "वेरिएबल (variable) एक नाम वाला डिब्बा है। name = \"Asha\" से Asha शब्द name नाम के डिब्बे में चला जाता है।",
    },
    task: { en: "Change the name and the age to your own.", hi: "नाम और उम्र बदलकर अपनी लिखो।" },
    code: 'name = "Asha"\nage = 12\nprint("My name is", name)\nprint("Next year I will be", age + 1)\n',
    starter: "My name is Asha\nNext year I will be 13",
    rule: (out) => out.length === 2 && /^My name is \S/.test(out[0]) && /^Next year I will be -?\d+$/.test(out[1]),
  },
  {
    id: "area",
    title: { en: "Area of a room", hi: "कमरे का क्षेत्रफल" },
    body: {
      en: "Python can do maths. * multiplies and + adds. A room 8 m long and 5 m wide has area 8 × 5.",
      hi: "Python गणित कर सकता है। * गुणा करता है और + जोड़ता है। 8 मीटर लंबे और 5 मीटर चौड़े कमरे का क्षेत्रफल 8 × 5 है।",
    },
    task: { en: "Measure your classroom and put in its size.", hi: "अपनी कक्षा नापो और उसका माप लिखो।" },
    code: 'length = 8\nwidth = 5\nprint("Area:", length * width)\nprint("Perimeter:", 2 * (length + width))\n',
    starter: "Area: 40\nPerimeter: 26",
    rule: (out) => out.length === 2 && /^Area: \d+(\.\d+)?$/.test(out[0]) && /^Perimeter: \d+(\.\d+)?$/.test(out[1]),
  },
  {
    id: "table",
    title: { en: "Times table", hi: "पहाड़ा" },
    body: {
      en: "for repeats the lines under it. range(1, 11) counts 1, 2, 3 … 10, and i holds each number in turn.",
      hi: "for अपने नीचे की लाइनें दोहराता है। range(1, 11) 1, 2, 3 … 10 गिनता है, और i में बारी-बारी हर संख्या आती है।",
    },
    task: { en: "Make the table of 12 instead of 7.", hi: "7 की जगह 12 का पहाड़ा बनाओ।" },
    code: 'for i in range(1, 11):\n    print(7, "x", i, "=", 7 * i)\n',
    starter: table(7),
    expected: table(12),
  },
  {
    id: "marks",
    title: { en: "Pass or try again", hi: "पास या फिर से कोशिश" },
    body: {
      en: "if checks something. When it is true, the lines under if run; otherwise the lines under else run.",
      hi: "if कुछ जाँचता है। अगर बात सच है तो if के नीचे की लाइनें चलती हैं, नहीं तो else के नीचे की।",
    },
    task: { en: "Try marks = 20 and run it again.", hi: "marks = 20 करके फिर से चलाओ।" },
    code: 'marks = 72\nif marks >= 33:\n    print("Pass")\nelse:\n    print("Try again")\n',
    starter: "Pass",
    expected: "Try again",
  },
];

const num = (n) => ({ shadow: { type: "math_number", fields: { NUM: n } } });
const text = (s) => ({ block: { type: "text", fields: { TEXT: s } } });
const print = (input, next) => ({ type: "text_print", inputs: { TEXT: input }, ...(next ? { next } : {}) });

export const blockLessons = [
  {
    id: "say",
    title: { en: "Say namaste", hi: "नमस्ते बोलो" },
    body: {
      en: "The print block shows what is inside it. Press Run to see namaste.",
      hi: "\"प्रिंट करें\" ब्लॉक अपने अंदर की चीज़ दिखाता है। namaste देखने के लिए चलाओ दबाओ।",
    },
    task: { en: "Drag another print block under it and write your name.", hi: "उसके नीचे एक और \"प्रिंट करें\" ब्लॉक लगाओ और उसमें अपना नाम लिखो।" },
    blocks: { blocks: { languageVersion: 0, blocks: [{ ...print(text("namaste")), x: 40, y: 40 }] } },
    starter: "namaste",
    rule: twoLines("namaste"),
  },
  {
    id: "repeat",
    title: { en: "Repeat", hi: "दोहराओ" },
    body: {
      en: "The repeat block runs the blocks inside it again and again. Here it prints a star 5 times.",
      hi: "\"बार दोहराएँ\" ब्लॉक अपने अंदर के ब्लॉक बार-बार चलाता है। यहाँ यह 5 बार तारा छापता है।",
    },
    task: { en: "Make it repeat 10 times.", hi: "5 को 10 करो, ताकि यह 10 बार दोहराए।" },
    blocks: {
      blocks: {
        languageVersion: 0,
        blocks: [{ type: "controls_repeat_ext", x: 40, y: 40, inputs: { TIMES: num(5), DO: { block: print(text("⭐")) } } }],
      },
    },
    starter: lines(5, () => "⭐"),
    expected: lines(10, () => "⭐"),
  },
  {
    id: "table",
    title: { en: "Times table", hi: "पहाड़ा" },
    body: {
      en: "count with i from 1 to 10 gives i the numbers 1 to 10. Each time, print joins 7, i and 7 × i into one line.",
      hi: "\"गिनती करें\" ब्लॉक i को बारी-बारी 1 से 10 तक की संख्याएँ देता है। हर बार \"इसके साथ टेक्स्ट बनाएँ\" ब्लॉक 7, i और 7 × i को एक लाइन में जोड़ता है, और \"प्रिंट करें\" उसे दिखाता है।",
    },
    task: { en: "Change both 7s to 9 to make the table of 9.", hi: "दोनों 7 को 9 करके 9 का पहाड़ा बनाओ।" },
    blocks: {
      variables: [{ name: "i", id: "var_i" }],
      blocks: {
        languageVersion: 0,
        blocks: [{
          type: "controls_for", x: 40, y: 40,
          fields: { VAR: { id: "var_i" } },
          inputs: {
            FROM: num(1), TO: num(10), BY: num(1),
            DO: {
              block: print({
                block: {
                  type: "text_join", extraState: { itemCount: 4 },
                  inputs: {
                    ADD0: text("7 x "),
                    ADD1: { block: { type: "variables_get", fields: { VAR: { id: "var_i" } } } },
                    ADD2: text(" = "),
                    ADD3: {
                      block: {
                        type: "math_arithmetic", fields: { OP: "MULTIPLY" },
                        inputs: { A: num(7), B: { block: { type: "variables_get", fields: { VAR: { id: "var_i" } } } } },
                      },
                    },
                  },
                },
              }),
            },
          },
        }],
      },
    },
    starter: table(7),
    expected: table(9),
  },
];
