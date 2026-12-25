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
	for _, c := range []struct{ pref, path, want string }{
		{"auto", modern, "avx2"}, {"auto", old, "baseline"}, {"auto", noBMI2, "baseline"},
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
