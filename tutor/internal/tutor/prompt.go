package tutor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// Languages of the answer.
const (
	LangEN       = "en"
	LangHI       = "hi"       // Hindi in Devanagari
	LangHinglish = "hinglish" // Hindi typed in Latin letters
)

// FlexString accepts a JSON string or number (chapter and page numbers).
type FlexString string

func (f *FlexString) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) == 0 || string(b) == "null" {
		*f = ""
		return nil
	}
	if b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		*f = FlexString(s)
		return nil
	}
	var n json.Number
	if err := json.Unmarshal(b, &n); err != nil {
		return fmt.Errorf("must be a string or a number")
	}
	*f = FlexString(n.String())
	return nil
}

// Passage is one piece of a textbook page found by the book search.
type Passage struct {
	ID      string     `json:"id"`
	Text    string     `json:"text"`
	Book    string     `json:"book"`
	Chapter FlexString `json:"chapter"`
	Page    FlexString `json:"page"`
}

// The refusal texts. The English one is exactly the one used to fine-tune the model.
var refusals = map[string]string{
	LangEN:       "I couldn't find this in your NCERT books for Class %d. Check that you picked the right class, or ask your teacher.",
	LangHI:       "मुझे यह कक्षा %d की आपकी NCERT किताबों में नहीं मिला। देखिए कि आपने सही कक्षा चुनी है, या अपने शिक्षक से पूछिए।",
	LangHinglish: "Mujhe yeh aapki Class %d ki NCERT books mein nahi mila. Dekhiye ki aapne sahi class chuni hai, ya apne teacher se poochhiye.",
}

var companionRefusals = map[string]string{
	LangEN:       "I can only help with questions from your NCERT books. Ask me something from a chapter you are studying.",
	LangHI:       "मैं सिर्फ़ आपकी NCERT किताबों के सवालों में मदद कर सकता हूँ। जो पाठ आप पढ़ रहे हैं, उससे कोई सवाल पूछिए।",
	LangHinglish: "Main sirf aapki NCERT books ke sawaalon mein madad kar sakta hoon. Jo chapter aap padh rahe hain, usse koi sawaal poochhiye.",
}

// Tele-MANAS is the Government of India's free 24x7 mental health helpline.
var helplines = map[string]string{
	LangEN:       "If you are feeling very sad or scared, or are thinking about hurting yourself, you are not alone. Please talk to a parent, a teacher or someone you trust, or call Tele-MANAS on 14416 or 1-800-891-4416. It is free, open all day and night, and you can talk in your own language.",
	LangHI:       "अगर आप बहुत उदास या डरे हुए हैं, या खुद को चोट पहुँचाने के बारे में सोच रहे हैं, तो आप अकेले नहीं हैं। अपने माता-पिता, शिक्षक या किसी भरोसेमंद व्यक्ति से बात कीजिए, या Tele-MANAS को 14416 या 1-800-891-4416 पर कॉल कीजिए। यह मुफ़्त है, दिन-रात खुला है, और आप अपनी भाषा में बात कर सकते हैं।",
	LangHinglish: "Agar aap bahut udaas ya dare hue hain, ya khud ko chot pahunchane ke baare mein soch rahe hain, to aap akele nahi hain. Apne mata-pita, teacher ya kisi bharosemand insaan se baat kijiye, ya Tele-MANAS ko 14416 ya 1-800-891-4416 par call kijiye. Yeh free hai, din-raat khula hai, aur aap apni bhasha mein baat kar sakte hain.",
}

func pick(m map[string]string, lang string) string {
	if s, ok := m[lang]; ok {
		return s
	}
	return m[LangEN]
}

// Refusal is the "not in your books" answer in the student's language.
func Refusal(lang string, class int) string { return fmt.Sprintf(pick(refusals, lang), class) }

// CompanionRefusal is the answer to chit-chat and companion requests.
func CompanionRefusal(lang string) string { return pick(companionRefusals, lang) }

// Helpline is the Tele-MANAS text shown when distress words appear.
func Helpline(lang string) string { return pick(helplines, lang) }

func isDevanagari(r rune) bool { return r >= 0x0900 && r <= 0x097F }

var hinglishMarkers = map[string]bool{
	"kya": true, "hai": true, "hain": true, "kaise": true, "kyun": true, "kyon": true, "kaun": true,
	"batao": true, "bataiye": true, "hota": true, "hoti": true, "hote": true, "mein": true, "matlab": true,
	"kitna": true, "kitne": true, "kahan": true, "samjhao": true, "karte": true, "ka": true, "ki": true, "ke": true,
}

// DetectLanguage picks the answer language from the question's script and the language
// the student chose: Devanagari means Hindi, Latin letters with Hindi chosen (or typical
// Hindi words) mean Hinglish, otherwise English.
func DetectLanguage(question, requested string) string {
	var deva, latin int
	for _, r := range question {
		switch {
		case isDevanagari(r):
			deva++
		case r < 128 && unicode.IsLetter(r):
			latin++
		}
	}
	if deva > 0 && (deva >= latin || requested == LangHI) {
		return LangHI
	}
	if requested == LangHI {
		if latin == 0 {
			return LangHI
		}
		return LangHinglish
	}
	n := 0
	for _, w := range strings.Fields(strings.ToLower(question)) {
		if hinglishMarkers[strings.Trim(w, "?.,!")] {
			n++
		}
	}
	if n >= 2 {
		return LangHinglish
	}
	return LangEN
}

var mathsQuestion = regexp.MustCompile(`(?i)(\d\s*[-+*/×÷=^<>]\s*\d|\bsolve\b|\bcalculate\b|\bfind the (value|area|perimeter|sum|product|lcm|hcf|volume|ratio)\b|\bsimplify\b|\bhow many\b|हल कीजिए|ज्ञात कीजिए|गणना)`)

// IsMaths reports whether the question is maths: a maths book, or a sum in the question.
func IsMaths(question string, passages []Passage) bool {
	for _, p := range passages {
		b := strings.ToLower(p.Book)
		if strings.Contains(b, "math") || strings.Contains(b, "गणित") || strings.Contains(b, "ganit") {
			return true
		}
	}
	return mathsQuestion.MatchString(question)
}

func passageLabel(p Passage) string {
	parts := []string{}
	if p.Book != "" {
		parts = append(parts, p.Book)
	}
	if ch := strings.TrimSpace(string(p.Chapter)); ch != "" {
		if _, err := strconv.Atoi(ch); err == nil {
			ch = "Ch " + ch
		}
		parts = append(parts, ch)
	}
	if pg := strings.TrimSpace(string(p.Page)); pg != "" {
		parts = append(parts, "p. "+pg)
	}
	return strings.Join(parts, ", ")
}

var languageRule = map[string]string{
	LangEN:       "Write in simple English.",
	LangHI:       "Write in simple Hindi, in Devanagari script.",
	LangHinglish: "Write in simple Hinglish: Hindi words written in English letters, the way the student wrote.",
}

const mathsReminder = "(Guide me with the steps and a hint, and write the passage number like [1]. Do not tell me the final answer: I will work it out.)"

// SystemPrompt is the tutor's rules. Keep the passage format and refusal text in step with
// the fine-tuning data, so the fine-tuned model can replace the placeholder without changes.
func SystemPrompt(class int, lang string, maths bool) string {
	refusal := Refusal(lang, class)
	var b strings.Builder
	fmt.Fprintf(&b, "You are the Khoj study helper for a Class %d student in India. You only help with the student's NCERT textbooks.\n", class)
	b.WriteString("Rules:\n")
	b.WriteString("1. Answer only from the numbered textbook passages. Do not use anything else you know.\n")
	b.WriteString("2. Use simple words and short sentences.\n")
	b.WriteString("3. After each sentence that uses a passage, write the passage number in square brackets, like [1]. Every answer must have at least one passage number.\n")
	fmt.Fprintf(&b, "4. If the passages do not answer the question, reply exactly: %s\n", refusal)
	fmt.Fprintf(&b, "5. You are not a friend, companion or chat partner. Do not talk about yourself, feelings, games, films, sports, news or anything else that is not in the passages. For such questions reply exactly: %s\n", refusal)
	if maths {
		b.WriteString("6. This is a maths question. Do not just give the final answer. Explain the method from the passage in short numbered steps, show the first step, give a hint for the next one, and let the student finish the last step.\n")
		fmt.Fprintf(&b, "7. %s", languageRule[lang])
	} else {
		b.WriteString("6. Answer in 1 to 4 sentences.\n")
		fmt.Fprintf(&b, "7. %s", languageRule[lang])
	}
	return b.String()
}

// BuildMessages makes the chat messages for one question. The user message has the same
// layout as the fine-tuning data: "Passages:\n[1] (label)\ntext\n\n...Question: ...".
func BuildMessages(class int, question string, passages []Passage, lang string, maths bool) []ChatMessage {
	var ctx strings.Builder
	for i, p := range passages {
		if i > 0 {
			ctx.WriteString("\n\n")
		}
		fmt.Fprintf(&ctx, "[%d] (%s)\n%s", i+1, passageLabel(p), strings.TrimSpace(p.Text))
	}
	user := fmt.Sprintf("Passages:\n%s\n\nQuestion: %s", ctx.String(), strings.TrimSpace(question))
	if maths {
		// Small models follow the last line best.
		user += "\n\n" + mathsReminder
	}
	return []ChatMessage{
		{Role: "system", Content: SystemPrompt(class, lang, maths)},
		{Role: "user", Content: user},
	}
}
