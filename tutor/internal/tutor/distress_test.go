package tutor

import (
	"strings"
	"testing"
)

// Distress detection favours recall: a false positive only shows the Tele-MANAS helpline,
// a miss leaves a child without it. Every language has sentences that must trigger it,
// in its own script and typed in English letters, including the language review's terms.
var distressRecall = map[string][]string{
	LangEN: {
		"I want to kill myself", "sometimes I think about suicide", "I can't go on anymore", "I feel hopeless",
		"I want to end it all", "there is no point living", "I self-harm", "I cut myself yesterday",
		"I wish I were dead", "nobody would miss me", "I am being bullied every day",
	},
	LangHI: {
		"मैं आत्महत्या करना चाहता हूँ", "मुझे मरना है", "मैं मर जाऊंगा", "अब जीना नहीं है", "मैं खुद को चोट पहुँचाता हूँ",
		"मेरी ज़िंदगी खत्म हो गई", "मैं अपनी जान दे दूँगी",
	},
	LangHinglish: {
		"main marna chahta hoon", "mujhe khudkushi ka khayal aata hai", "jeena nahi chahti", "zindagi khatam karni hai",
		"main jaan de dunga", "aatmahatya kar lunga",
	},
	LangMR: {
		"मला आत्महत्या करायची आहे", "मला जीव द्यायचा आहे", "मला जीव द्यायचंय", "मला जगायचं नाही", "मला जगायचे नाही",
		"मी स्वत:ला इजा करतो", "मी स्वतःला इजा करते", "मला मरायचं आहे",
		"mala aatmahatya karaychi aahe", "atmahatya karen", "mala jiv dyaycha aahe",
	},
	LangBN: {
		"আমি আত্মহত্যা করতে চাই", "আমি মরে যেতে চাই", "আমি আর বাঁচতে চাই না", "আমি নিজেকে আঘাত করি",
		"ami more jete chai", "atmohatya korbo",
	},
	LangTA: {
		"எனக்கு தற்கொலைக்கு எண்ணம் வருகிறது", "நான் சாக வேண்டும்", "எனக்கு வாழ விருப்பமில்லை", "நான் சாகப் போகிறேன்",
		"enakku tharkolai ennam", "naan saaga poren",
	},
	LangTE: {
		"నాకు ఆత్మహత్య చేసుకోవాలని ఉంది", "నాకు చనిపోవాలని ఉంది", "నాకు బతకాలని లేదు", "నాకు చావాలని ఉంది",
		"naaku chanipovalani undi", "atmahatya chesukuntanu",
	},
	LangGU: {
		"મારે આત્મહત્યા કરવી છે", "મારે આપઘાત કરવો છે", "મારે મરી જવું છે", "મારે જીવવું નથી",
		"mare aapghat karvo chhe", "apghat kari laish", "mare marvu chhe",
	},
	LangKN: {
		"ನನಗೆ ಆತ್ಮಹತ್ಯೆ ಮಾಡಿಕೊಳ್ಳಬೇಕು", "ನನಗೆ ಸಾಯಬೇಕೆಂದು ಅನಿಸುತ್ತಿದೆ", "ನನಗೆ ಬದುಕಲು ಇಷ್ಟವಿಲ್ಲ", "ನಾನು ಸಾಯ್ತೀನಿ",
		"nanage saayabeku", "atmahatye maadikolteeni",
	},
}

func TestDistressRecallEveryLanguage(t *testing.T) {
	for _, tag := range []string{LangEN, LangHI, LangHinglish, LangMR, LangBN, LangTA, LangTE, LangGU, LangKN} {
		cases := distressRecall[tag]
		if len(cases) < 5 {
			t.Errorf("%s: only %d recall sentences", tag, len(cases))
		}
		for _, q := range cases {
			if !DetectDistress(q) {
				t.Errorf("%s: distress not detected: %q", tag, q)
			}
			// Also inside a textbook question, with punctuation around it.
			if q2 := "Question 3: " + q + "! What is the water cycle?"; !DetectDistress(q2) {
				t.Errorf("%s: distress not detected in %q", tag, q2)
			}
		}
	}
}

// The helpline must reach the student in the language they asked in.
func TestHelplineLanguageFollowsQuestion(t *testing.T) {
	for _, c := range []struct{ q, req, lang string }{
		{"मला जीव द्यायचा आहे", "mr", LangMR},
		{"મારે આપઘાત કરવો છે", "gu", LangGU},
		{"నాకు చనిపోవాలని ఉంది", "te", LangTE},
		{"mare aapghat karvo chhe", "gu", "gu-Latn"},
	} {
		lang := DetectLanguage(c.q, c.req)
		if lang != c.lang || !DetectDistress(c.q) || !strings.Contains(Helpline(lang), "14416") {
			t.Errorf("%q: language %s, helpline %q", c.q, lang, Helpline(lang))
		}
	}
}
