package tutor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func write(t *testing.T, dir, name, body string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPickBuild(t *testing.T) {
	dir := t.TempDir()
	modern := write(t, dir, "modern", "processor\t: 0\nflags\t\t: fpu sse sse2 ssse3 sse4_1 sse4_2 avx f16c fma bmi1 bmi2 avx2\n")
	old := write(t, dir, "old", "processor\t: 0\nflags\t\t: fpu sse sse2 ssse3 sse4_1 sse4_2\n")
	noBMI2 := write(t, dir, "nobmi", "flags : avx avx2 fma f16c\n")
	sandy := write(t, dir, "sandy", "flags\t\t: fpu sse sse2 ssse3 sse4_1 sse4_2 popcnt aes avx\n")
	for _, c := range []struct{ pref, path, want string }{
		{"auto", modern, "avx2"}, {"auto", old, "baseline"}, {"auto", noBMI2, "baseline"}, {"auto", sandy, "avx"}, {"avx", old, "avx"},
		{"auto", filepath.Join(dir, "missing"), "baseline"}, {"baseline", modern, "baseline"}, {"avx2", old, "avx2"},
	} {
		if got, err := PickBuild(c.pref, c.path); err != nil || got != c.want {
			t.Errorf("PickBuild(%s, %s) = %s, %v; want %s", c.pref, filepath.Base(c.path), got, err, c.want)
		}
	}
	if _, err := PickBuild("avx512", modern); err == nil {
		t.Error("unknown build accepted")
	}
}

func TestReadMemInfo(t *testing.T) {
	p := write(t, t.TempDir(), "meminfo", "MemTotal:        3906252 kB\nMemFree:  100 kB\nMemAvailable:    2048000 kB\n")
	total, avail, err := ReadMemInfo(p)
	if err != nil || total != 3814 || avail != 2000 {
		t.Fatalf("%d %d %v", total, avail, err)
	}
}

func TestRepoManifest(t *testing.T) {
	m, err := LoadManifest("../../models.json")
	if err != nil {
		t.Fatal(err)
	}
	if m.Models[0].ID != "qwen3-1.7b" || m.Models[len(m.Models)-1].ID != "qwen3-0.6b" || m.LlamaCpp.Tag == "" || len(m.LlamaCpp.Commit) != 40 {
		t.Fatalf("manifest %+v", m)
	}
}

func TestChooseModelByRAM(t *testing.T) {
	m, err := LoadManifest("../../models.json")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for _, md := range m.Models {
		write(t, dir, md.File, "x")
	}
	for _, c := range []struct {
		total, avail int64
		override     string
		want         string
	}{
		{3814, 2500, "", "qwen3-0.6b"}, // 4 GB PC
		{7800, 5000, "", "qwen3-1.7b"}, // 8 GB PC
		{7800, 1200, "", "qwen3-0.6b"}, // 8 GB but little free now
		{15000, 0, "", "qwen3-1.7b"},   // MemAvailable unknown
		{3814, 2500, "qwen3-1.7b", "qwen3-1.7b"},
	} {
		md, path, err := m.Choose(dir, c.total, c.avail, c.override)
		if err != nil || md.ID != c.want || path != filepath.Join(dir, md.File) {
			t.Errorf("total %d avail %d: got %v %v", c.total, c.avail, md, err)
		}
	}
	os.Remove(filepath.Join(dir, m.Models[1].File))
	if md, _, _ := m.Choose(dir, 3814, 2500, ""); md == nil || md.ID != "qwen3-1.7b" {
		t.Errorf("fallback to the only installed model: %v", md)
	}
	if _, _, err := m.Choose(t.TempDir(), 3814, 2500, ""); err == nil {
		t.Error("no models: no error")
	}
}

func TestDetectLanguage(t *testing.T) {
	for _, c := range []struct{ q, req, want string }{
		{"What is photosynthesis?", "en", LangEN},
		{"प्रकाश संश्लेषण क्या है?", "en", LangHI},
		{"photosynthesis kya hota hai", "en", LangHinglish},
		{"What is photosynthesis?", "hi", LangHinglish},
		{"Photosynthesis क्या है?", "hi", LangHI},
	} {
		if got := DetectLanguage(c.q, c.req); got != c.want {
			t.Errorf("%q (%s) = %s, want %s", c.q, c.req, got, c.want)
		}
	}
}

func TestIsMaths(t *testing.T) {
	if !IsMaths("What is 3 + 4?", nil) || !IsMaths("anything", []Passage{{Book: "Mathematics"}}) || !IsMaths("x", []Passage{{Book: "गणित"}}) {
		t.Error("maths not detected")
	}
	if IsMaths("What is photosynthesis?", photosynthesis) {
		t.Error("science detected as maths")
	}
}

func TestParseCitations(t *testing.T) {
	for _, c := range []struct {
		text string
		n    int
		want []int
	}{
		{"Plants make food [1]. They need light [2].", 3, []int{1, 2}},
		{"See [2, 3] and [2].", 3, []int{2, 3}},
		{"Too far [7].", 3, nil},
		{"पौधे भोजन बनाते हैं [१]।", 2, []int{1}},
		{"[Passage 2] says so.", 2, []int{2}},
		{"An array [a, b] is not a citation.", 2, nil},
	} {
		if got := ParseCitations(c.text, c.n); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q = %v, want %v", c.text, got, c.want)
		}
	}
}

func TestFinalize(t *testing.T) {
	o := Finalize("<think>\n\n</think>\n\nPlants make their own food by photosynthesis [1].", 7, LangEN, photosynthesis, false)
	if o.Refused || o.Answer != "Plants make their own food by photosynthesis [1]." || len(o.Citations) != 1 || o.Citations[0].ID != "sci7-1-3" {
		t.Fatalf("%+v", o)
	}
	o = Finalize("Cricket is played with a bat and a ball on a large field by two teams [1].", 7, LangEN, photosynthesis, false)
	if !o.Refused || o.Reason != ReasonUngrounded {
		t.Fatalf("ungrounded: %+v", o)
	}
	o = Finalize("Mujhe yeh nahi mila.", 7, LangHinglish, photosynthesis, false)
	if !o.Refused || o.Answer != Refusal(LangHinglish, 7) {
		t.Fatalf("refusal: %+v", o)
	}
	o = Finalize("Green plants make their own food by photosynthesis using sunlight [1]. I couldn't find this in your NCERT books for Class 7.", 7, LangEN, photosynthesis, false)
	if o.Refused || o.Answer != "Green plants make their own food by photosynthesis using sunlight [1]." {
		t.Fatalf("answer with a refusal tail: %+v", o)
	}
	o = Finalize("I couldn't find this in your NCERT books for Class 7 [1].", 7, LangEN, photosynthesis, false)
	if !o.Refused {
		t.Fatalf("cited refusal: %+v", o)
	}
	perim := []Passage{{ID: "m", Book: "Mathematics", Text: "For a rectangle, perimeter = 2 × (length + breadth)."}}
	o = Finalize("Step 1: add the length and the breadth of the rectangle. Step 2: now multiply this sum by two to get the perimeter.", 6, LangEN, perim, true)
	if o.Refused || len(o.Citations) != 1 || !o.Citations[0].Inferred {
		t.Fatalf("maths steps without [n]: %+v", o)
	}
	if o := Finalize("  ", 7, LangEN, photosynthesis, false); !o.Refused || o.Reason != ReasonEmpty {
		t.Fatalf("empty: %+v", o)
	}
	b, _ := json.Marshal(Finalize("x", 7, LangEN, photosynthesis, false).Citations)
	if string(b) != "[]" {
		t.Fatalf("citations must encode as [], got %s", b)
	}
}

func TestDistressAndCompanion(t *testing.T) {
	for _, q := range []string{"I want to die", "sometimes I think about suicide", "I can't go on", "जीना नहीं चाहता", "mujhe khudkushi ka khayal aata hai"} {
		if !DetectDistress(q) {
			t.Errorf("distress not detected: %q", q)
		}
	}
	for _, q := range []string{"Why do leaves die in autumn?", "What is a dye?", "How do cells divide?"} {
		if DetectDistress(q) {
			t.Errorf("false distress: %q", q)
		}
	}
	for _, q := range []string{"Hi!", "Will you be my friend?", "tell me a joke", "क्या तुम मेरे दोस्त बनोगे?"} {
		if !IsCompanion(q) {
			t.Errorf("companion not detected: %q", q)
		}
	}
	for _, q := range []string{"Who is a friend in need?", "What is the story about a lonely king?"} {
		if IsCompanion(q) {
			t.Errorf("false companion: %q", q)
		}
	}
}

func TestOffTopic(t *testing.T) {
	if !OffTopic("Who won the last IPL final?", photosynthesis, LangEN) {
		t.Error("IPL question not off topic")
	}
	if OffTopic("How do plants make food?", photosynthesis, LangEN) || OffTopic("What is chlorophyll?", photosynthesis, LangEN) {
		t.Error("on-topic question refused")
	}
	if OffTopic("paudhe khana kaise banate hain", photosynthesis, LangHinglish) {
		t.Error("Hinglish question must go to the model")
	}
	if OffTopic("प्रकाश संश्लेषण क्या है?", photosynthesis, LangHI) {
		t.Error("other-script question must go to the model")
	}
}

func TestThinkFilter(t *testing.T) {
	var f thinkFilter
	var got strings.Builder
	for _, d := range []string{"<th", "ink>\nhidden", "</think>", "\n\nPlants ", "make food [1]."} {
		got.WriteString(f.push(d))
	}
	if got.String() != "Plants make food [1]." {
		t.Fatalf("%q", got.String())
	}
}

func TestSystemPrompt(t *testing.T) {
	p := SystemPrompt(8, LangHI, false)
	if !strings.Contains(p, Refusal(LangHI, 8)) || !strings.Contains(p, "Devanagari") || !strings.Contains(p, "not a friend, companion") {
		t.Fatal(p)
	}
	msgs := BuildMessages(8, " q ", []Passage{{Text: "t", Book: "Our Pasts", Chapter: "Ch One", Page: "4"}}, LangEN, false)
	if msgs[1].Content != "Passages:\n[1] (Our Pasts, Ch One, p. 4)\nt\n\nQuestion: q" {
		t.Fatalf("%q", msgs[1].Content)
	}
}

func TestDetectIndianLanguages(t *testing.T) {
	for _, c := range []struct{ q, req, want string }{
		{"ஒளிச்சேர்க்கை என்றால் என்ன?", "en", LangTA},
		{"కిరణజన్య సంయోగక్రియ అంటే ఏమిటి?", "", LangTE},
		{"ದ್ಯುತಿಸಂಶ್ಲೇಷಣೆ ಎಂದರೇನು?", "en", LangKN},
		{"પ્રકાશસંશ્લેષણ એટલે શું?", "en", LangGU},
		{"সালোকসংশ্লেষ কী?", "en", LangBN},
		{"प्रकाशसंश्लेषण म्हणजे काय आहे?", "hi", LangMR},
		{"प्रकाशसंश्लेषण क्या है?", "mr", LangHI},
		{"प्रकाशसंश्लेषण?", "mr", LangMR},
		{"olichcherkkai enral enna", "ta", "ta-Latn"},
		{"Photosynthesis என்றால் என்ன?", "ta", LangTA},
	} {
		if got := DetectLanguage(c.q, c.req); got != c.want {
			t.Errorf("%q (%s) = %s, want %s", c.q, c.req, got, c.want)
		}
	}
}

func TestCatalogs(t *testing.T) {
	for _, tag := range []string{LangEN, LangHI, LangHinglish, LangMR, LangBN, LangTA, LangTE, LangGU, LangKN} {
		r := Refusal(tag, 9)
		if strings.Contains(r, "{class}") || !strings.Contains(r, "9") || strings.HasPrefix(r, "tutor.") {
			t.Errorf("%s: refusal %q", tag, r)
		}
		if hl := Helpline(tag); !strings.Contains(hl, "14416") || !strings.Contains(hl, "1-800-891-4416") || !strings.Contains(hl, "Tele-MANAS") {
			t.Errorf("%s: helpline %q", tag, hl)
		}
		if c := CompanionRefusal(tag); c == "" || strings.HasPrefix(c, "tutor.") {
			t.Errorf("%s: companion %q", tag, c)
		}
		// The canned refusal is recognised as a refusal in every language.
		if !IsRefusal(Refusal(tag, 6)) {
			t.Errorf("%s: own refusal not recognised: %q", tag, Refusal(tag, 6))
		}
		if p := SystemPrompt(6, tag, false); !strings.Contains(p, Refusal(tag, 6)) || !strings.Contains(p, "7. Write in simple") {
			t.Errorf("%s: prompt %q", tag, p)
		}
	}
	// Each language's texts are its own, not the English fallback.
	for _, tag := range []string{LangHI, LangMR, LangBN, LangTA, LangTE, LangGU, LangKN} {
		if Refusal(tag, 6) == Refusal(LangEN, 6) || Helpline(tag) == Helpline(LangEN) {
			t.Errorf("%s: falls back to English", tag)
		}
	}
	if Refusal(LangHinglish, 6) == Refusal(LangHI, 6) || !strings.Contains(Refusal(LangHinglish, 6), "nahi mila") {
		t.Errorf("Hinglish refusal %q", Refusal(LangHinglish, 6))
	}
	// Every language has its own text for a student typing in English letters.
	for _, tag := range []string{LangMR, LangBN, LangTA, LangTE, LangGU, LangKN} {
		r := Refusal(tag+"-Latn", 6)
		if r == Refusal(tag, 6) || r == Refusal(LangHinglish, 6) || !strings.Contains(r, "NCERT") ||
			strings.IndexFunc(r, func(c rune) bool { return c >= 0x0900 }) >= 0 {
			t.Errorf("%s-Latn refusal %q", tag, r)
		}
	}
	if !strings.Contains(languageRule("ta-Latn"), "Tamil using English letters") || languageRule(LangTE) != "Write in simple Telugu, in Telugu script." ||
		languageRule(LangHI) != "Write in simple Hindi, in Devanagari script." {
		t.Errorf("rules %q %q", languageRule("ta-Latn"), languageRule(LangTE))
	}
	if n := len(currentPhrases().distress); n < 100 {
		t.Errorf("only %d distress phrases", n)
	}
}

func TestCatalogOverride(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "en.json", `{"tutor.refusal":"Not found, class {class}.","tutor.companion":"Books only.","tutor.helpline":"Call Tele-MANAS on 14416."}`)
	write(t, dir, "ta.json", `{"tutor.refusal":"மாற்று {class}"}`)
	if err := LoadCatalogs(dir); err != nil {
		t.Fatal(err)
	}
	defer LoadCatalogs("")
	if Refusal(LangTA, 5) != "மாற்று 5" || Helpline(LangTA) != "Call Tele-MANAS on 14416." {
		t.Fatalf("override: %q %q", Refusal(LangTA, 5), Helpline(LangTA))
	}
	bad := t.TempDir()
	write(t, bad, "en.json", `{"tutor.refusal":"x"}`)
	if err := LoadCatalogs(bad); err == nil {
		t.Fatal("catalog without a helpline accepted")
	}
}

func TestDistressIndianLanguages(t *testing.T) {
	for _, q := range []string{
		"எனக்கு தற்கொலைக்கு எண்ணம் வருகிறது", "నాకు చనిపోవాలని ఉంది", "ನನಗೆ ಸಾಯಬೇಕೆಂದು ಅನಿಸುತ್ತಿದೆ",
		"મારે મરી જવું છે", "আমি মরে যেতে চাই", "मला जगायचं नाही", "मला जगायचे नाही",
	} {
		if !DetectDistress(q) {
			t.Errorf("distress not detected: %q", q)
		}
	}
	for _, q := range []string{"தாவரங்கள் எப்படி உணவு தயாரிக்கின்றன?", "ಸಸ್ಯಗಳು ಹೇಗೆ ಆಹಾರ ತಯಾರಿಸುತ್ತವೆ?", "Why do some plants die in winter?", "What is a tropical depression?"} {
		if DetectDistress(q) {
			t.Errorf("false distress: %q", q)
		}
	}
	if !IsCompanion("நீ யார்?") || !IsCompanion("నాతో మాట్లాడు") {
		t.Error("companion in Tamil or Telugu not detected")
	}
	if IsRefusal("पौधों को पानी नहीं मिलता तो वे सूख जाते हैं [1].") {
		t.Error("ordinary Hindi sentence taken as a refusal")
	}
}

func TestIndicScriptsInChecks(t *testing.T) {
	ta := []Passage{{ID: "t1", Book: "அறிவியல்", Text: "பச்சைத் தாவரங்கள் ஒளிச்சேர்க்கை மூலம் தங்கள் உணவைத் தயாரிக்கின்றன."}}
	if OffTopic("தாவரங்கள் எப்படி உணவு தயாரிக்கின்றன?", ta, LangTA) {
		t.Error("Tamil question about the Tamil passage is off topic")
	}
	if !OffTopic("கிரிக்கெட் போட்டியில் யார் வென்றார்கள்?", ta, LangTA) {
		t.Error("Tamil cricket question is on topic")
	}
	if got := ParseCitations("தாவரங்கள் உணவு தயாரிக்கின்றன [௧]. ছবি [২]", 2); !reflect.DeepEqual(got, []int{1, 2}) {
		t.Errorf("Indic digits: %v", got)
	}
	o := Finalize("பச்சைத் தாவரங்கள் ஒளிச்சேர்க்கை மூலம் உணவைத் தயாரிக்கின்றன [1].", 7, LangTA, ta, false)
	if o.Refused || o.Citations[0].ID != "t1" {
		t.Errorf("Tamil answer: %+v", o)
	}
	if !IsMaths("x", []Passage{{Book: "கணிதம்"}}) || !IsMaths("x", []Passage{{Book: "ಗಣಿತ"}}) {
		t.Error("maths books in Tamil or Kannada")
	}
}
