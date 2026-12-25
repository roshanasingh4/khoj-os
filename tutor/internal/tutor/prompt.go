package tutor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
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

var mathsQuestion = regexp.MustCompile(`(?i)(\d\s*[-+*/×÷=^<>]\s*\d|\bsolve\b|\bcalculate\b|\bfind the (value|area|perimeter|sum|product|lcm|hcf|volume|ratio)\b|\bsimplify\b|\bhow many\b|हल कीजिए|ज्ञात कीजिए|गणना)`)

// Words for maths in book titles: English, Hindi and Marathi, Bengali, Gujarati, Tamil, Telugu, Kannada.
var mathsBooks = []string{"math", "ganit", "गणित", "গণিত", "ગણિત", "கணித", "గణిత", "ಗಣಿತ"}

// IsMaths reports whether the question is maths: a maths book, or a sum in the question.
func IsMaths(question string, passages []Passage) bool {
	for _, p := range passages {
		b := strings.ToLower(p.Book)
		for _, w := range mathsBooks {
			if strings.Contains(b, w) {
				return true
			}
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
		fmt.Fprintf(&b, "7. %s", languageRule(lang))
	} else {
		b.WriteString("6. Answer in 1 to 4 sentences.\n")
		fmt.Fprintf(&b, "7. %s", languageRule(lang))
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
