package tutor

import (
	"strings"
	"testing"
)

// Correct answers use everyday phrases like "did not get" or "could not be found". They are
// not refusals and must reach the student whole (language review U6).
var commonPhraseAnswers = map[string][2]string{
	LangEN:       {"The farmers could not find a fair price for their crop in the market", "At first the scientists did not find any water on the Moon at all."},
	LangHI:       {"किसानों को अपनी फसल का सही दाम नहीं मिला", "पौधों को पानी नहीं मिला तो वे मुरझा गए और सूख गए।"},
	LangHinglish: {"Kisanon ko apni fasal ka sahi daam nahi mila", "Paudhon ko paani nahi mila to woh murjha gaye aur sookh gaye."},
	LangMR:       {"शेतकऱ्यांना त्यांच्या पिकाला योग्य भाव मिळाले नाही", "त्यांना जंगलात पाणी सापडले नाही, म्हणून ते पुढच्या गावाला गेले."},
	LangGU:       {"ગામના લોકોને શુદ્ધ પીવાનું પાણી મળ્યું નથી", "છોડને પૂરતું પાણી મળ્યું નહીં, તેથી તે સુકાઈ ગયો અને પાંદડાં પીળાં થયાં."},
	LangBN:       {"সেই সময়ে এই রোগের কোনো প্রমাণ পাওয়া যায়নি", "গাছটি যথেষ্ট আলো পায়নি, তাই তার পাতা হলুদ হয়ে গেল।"},
	LangTA:       {"விவசாயிகளுக்கு தங்கள் பயிருக்கு சரியான விலை கிடைக்கவில்லை", "அக்காலத்தில் இந்த நோய்க்கு மருந்தைக் கண்டுபிடிக்க முடியவில்லை."},
	LangTE:       {"రైతులకు తమ పంటకు సరైన ధర దొరకలేదు", "మొక్కకు తగినంత నీరు దొరకలేదు కాబట్టి దాని ఆకులు ఎండిపోయాయి."},
	"ta-Latn":    {"Vivasayigalukku thangal payirukku sariyana vilai kidaikkavillai", "Andha kaalathil indha noikku marundhu kandupidikka mudiyavillai."},
	"te-Latn":    {"Raithulaku tama pantaku saraina dhara dorakaledu", "Mokkaku taginanta neeru dorakaledu kabatti daani aakulu endipoyayi."},
	LangKN:       {"ರೈತರಿಗೆ ತಮ್ಮ ಬೆಳೆಗೆ ಸರಿಯಾದ ಬೆಲೆ ಸಿಗಲಿಲ್ಲ", "ಆ ಕಾಲದಲ್ಲಿ ಈ ರೋಗಕ್ಕೆ ಔಷಧಿಯನ್ನು ಕಂಡುಹಿಡಿಯಲಾಗಲಿಲ್ಲ."},
}

var allTags = []string{LangEN, LangHI, LangHinglish, LangMR, LangBN, LangTA, LangTE, LangGU, LangKN,
	"mr-Latn", "gu-Latn", "bn-Latn", "ta-Latn", "te-Latn", "kn-Latn"}

func TestCommonPhrasesKeepCorrectAnswers(t *testing.T) {
	for tag, s := range commonPhraseAnswers {
		passages := []Passage{{ID: "p1", Book: "b", Chapter: "1", Page: "1", Text: s[0] + ". " + s[1]}}
		// The second sentence has no citation, so only the refusal markers decide whether it stays.
		for _, sent := range s {
			if IsRefusal(sent) {
				t.Errorf("%s: normal sentence taken for a refusal: %q", tag, sent)
			}
		}
		answer := s[0] + " [1]. " + s[1]
		o := Finalize(answer, 7, tag, passages, false)
		if o.Refused || !strings.Contains(o.Answer, strings.TrimSuffix(s[1], ".")) || !strings.Contains(o.Answer, s[0]) {
			t.Errorf("%s: answer changed: refused=%v reason=%s %q", tag, o.Refused, o.Reason, o.Answer)
		}
	}
}

func TestRefusalTemplatesStillCaught(t *testing.T) {
	for _, tag := range allTags {
		r := Refusal(tag, 7)
		if o := Finalize(r, 7, tag, photosynthesis, false); !o.Refused || o.Reason != ReasonNotInPassages {
			t.Errorf("%s: own refusal not caught: %+v", tag, o)
		}
		// A cited answer followed by the refusal keeps the answer and loses the refusal.
		content := "Green plants make their food from sunlight, water and carbon dioxide [1]. "
		o := Finalize(content+r, 7, tag, photosynthesis, false)
		if o.Refused || strings.Contains(o.Answer, r) || strings.Contains(o.Answer, "NCERT") || !strings.Contains(o.Answer, "Green plants make") {
			t.Errorf("%s: cited answer with refusal: %+v", tag, o)
		}
	}
}

// Companion phrases are only those addressed to the tutor; "my friend" is a school essay
// and letter topic (language review U7).
func TestCompanionPhrasesSpareEssays(t *testing.T) {
	for _, q := range []string{
		"Write an essay on my best friend.", "Write a letter to my friend about your holidays.",
		"मेरा दोस्त पर निबंध लिखो", "माता-पिता बच्चों से प्यार करते हैं, ऐसा कवि क्यों कहता है?", "mera dost par nibandh likho",
		"माझा मित्र या विषयावर निबंध लिहा", "माझी मैत्रीण निबंध", "મારો મિત્ર વિષય પર નિબંધ લખો",
		"আমার বন্ধু রচনা লেখো", "ನನ್ನ ಸ್ನೇಹಿತ ಪ್ರಬಂಧ ಬರೆಯಿರಿ", "என் நண்பன் கட்டுரை எழுதுக", "నా స్నేహితుడు వ్యాసం రాయండి",
	} {
		if IsCompanion(q) {
			t.Errorf("essay question refused as companion: %q", q)
		}
	}
	for _, q := range []string{
		"Will you be my best friend?", "be my friend please", "दोस्त बनोगे?", "mujhse baat karo", "माझा मित्र होशील का?",
		"મિત્ર બનીશ?", "বন্ধু হবে?", "ನನ್ನ ಸ್ನೇಹಿತನಾಗುತ್ತೀಯಾ?", "நண்பனாக இரு", "స్నేహితుడిగా ఉంటావా?",
	} {
		if !IsCompanion(q) {
			t.Errorf("companion request missed: %q", q)
		}
	}
}

// A Marathi or Gujarati child typing in English letters gets their own language (U8).
func TestRomanisedMarathiGujarati(t *testing.T) {
	if h := Helpline("mr-Latn"); !strings.HasPrefix(h, "Tumhala") || !strings.Contains(h, "14416") {
		t.Errorf("mr-Latn helpline %q", h)
	}
	if h := Helpline("gu-Latn"); !strings.HasPrefix(h, "Jo tame") || !strings.Contains(h, "1-800-891-4416") {
		t.Errorf("gu-Latn helpline %q", h)
	}
	if !strings.Contains(strings.ToLower(Refusal("mr-Latn", 8)), "iyatta 8") || !strings.Contains(strings.ToLower(Refusal("gu-Latn", 8)), "dhoran 8") {
		t.Errorf("romanised refusals %q %q", Refusal("mr-Latn", 8), Refusal("gu-Latn", 8))
	}
}

// Small models sometimes write a correct answer with no [n] and then add the refusal (seen
// from Qwen3-1.7B on a maths question in CI). The refusal goes, and the rest is checked like
// any uncited answer: kept when its words match a passage, refused when they do not.
func TestUncitedAnswerWithRefusal(t *testing.T) {
	perimeter := []Passage{{ID: "math6-10-2", Book: "Mathematics", Chapter: "10", Page: "2",
		Text: "The perimeter of a rectangle is the distance around it. Perimeter of a rectangle = 2 × (length + breadth). For a rectangle of length 6 cm and breadth 4 cm, the perimeter is 2 × (6 + 4) = 20 cm."}}
	steps := "To find the perimeter of a rectangle, recall that the perimeter of a rectangle is 2 × (length + breadth).\n\n" +
		"1. Add the length and breadth: 8 cm + 5 cm = 13 cm.\n2. Multiply the sum by 2 to get the perimeter.\n\n"
	for _, tag := range allTags {
		o := Finalize(steps+Refusal(tag, 6), 6, LangEN, perimeter, true)
		if o.Refused || len(o.Citations) != 1 || !o.Citations[0].Inferred || strings.Contains(o.Answer, "NCERT") {
			t.Errorf("%s: uncited maths answer with refusal: %+v", tag, o)
		}
	}
	// Off-passage text with a refusal stays a refusal.
	o := Finalize("The Eiffel Tower is in Paris and was built for a world fair exhibition long ago. "+Refusal(LangEN, 7), 7, LangEN, photosynthesis, false)
	if !o.Refused {
		t.Errorf("unrelated text with refusal kept: %+v", o)
	}
	// The refusal's second sentence is dropped too, even with a citation after it.
	o = Finalize("I couldn't find this in your NCERT books for Class 7. Check that you picked the right class, or ask your teacher. [1]", 7, LangEN, photosynthesis, false)
	if !o.Refused || o.Reason != ReasonNotInPassages {
		t.Errorf("refusal with a trailing citation: %+v", o)
	}
}
