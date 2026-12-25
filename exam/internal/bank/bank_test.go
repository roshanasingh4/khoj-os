package bank

import (
	"fmt"
	"strings"
	"testing"
)

func ids(n int) string { return fmt.Sprintf("q%d", n) }

func TestCSV(t *testing.T) {
	in := "\ufeffid,type,class,subject,chapter,marks,text_en,text_hi,option1_en,option1_hi,option2_en,option2_hi,answer,rubric\n" +
		"c1,mcq,10,IT,Python,1,Which keyword starts a loop?,कौन-सा शब्द लूप शुरू करता है?,if,if,for,for,B,\n" +
		",numeric,10,Maths,Squares,2,Square of 12?,12 का वर्ग?,,,,,144,\n" +
		"c3,practical,10,IT,Python,5,\"Print 1 to 10, one per line\",,,,,,,\"Uses a loop | 2; Correct output / सही आउटपुट | 3\"\n" +
		"c4,mcq,10,IT,Python,1,No options,,,,,,A,\n"
	qs, probs := Parse("csv", []byte(in), ids)
	if len(qs) != 3 || len(probs) != 1 || probs[0].Line != 5 {
		t.Fatalf("got %d questions, problems %+v", len(qs), probs)
	}
	if *qs[0].Correct != 1 || qs[0].Text.Hi == "" || qs[0].Tags.Subject != "IT" || qs[0].Tags.Class != 10 {
		t.Errorf("mcq: %+v", qs[0])
	}
	if qs[1].ID == "" || *qs[1].Value != 144 || qs[1].Marks != 2 {
		t.Errorf("numeric: %+v", qs[1])
	}
	if len(qs[2].Rubric) != 2 || qs[2].Rubric[1].Marks != 3 || qs[2].Rubric[1].Text.Hi != "सही आउटपुट" || qs[2].Marks != 5 {
		t.Errorf("rubric: %+v", qs[2].Rubric)
	}
}

func TestJSON(t *testing.T) {
	in := `{"questions":[{"id":"j1","type":"mcq","text":{"en":"2+2","hi":"२+२"},"options":[{"en":"3"},{"en":"4"}],"correct":1,"marks":1,"tags":{"class":6,"subject":"Maths"}},
	{"id":"j2","type":"short","text":{"en":"Define a noun."},"marks":2}]}`
	qs, probs := Parse("json", []byte(in), ids)
	if len(qs) != 2 || len(probs) != 0 {
		t.Fatalf("%d %+v", len(qs), probs)
	}
	// A bare array works too.
	qs, probs = Parse("json", []byte(`[{"id":"j3","type":"numeric","text":{"en":"pi"},"value":3.14,"tolerance":0.01,"marks":1}]`), ids)
	if len(qs) != 1 || len(probs) != 0 {
		t.Fatalf("array: %d %+v", len(qs), probs)
	}
}

func TestMarkdown(t *testing.T) {
	in := strings.Join([]string{
		"## m1", "type: mcq", "class: 10", "subject: IT", "chapter: Python", "marks: 1",
		"en: Which keyword starts a loop?", "hi: कौन-सा शब्द लूप शुरू करता है?",
		"- [ ] if | if", "- [x] for | for", "",
		"## m2", "type: practical", "marks: 4", "en: Write a program that adds two numbers.",
		"rubric: Reads input | 1", "rubric: Correct sum | 3", "starter:", "```", "a = int(input())", "```", "",
		"## m3", "type: mcq", "en: Two right answers", "- [x] a", "- [x] b",
	}, "\n")
	qs, probs := Parse("md", []byte(in), ids)
	if len(qs) != 2 || len(probs) != 1 {
		t.Fatalf("%d %+v", len(qs), probs)
	}
	if *qs[0].Correct != 1 || qs[0].Options[1].Hi != "for" || qs[0].Tags.Chapter != "Python" {
		t.Errorf("m1: %+v", qs[0])
	}
	if !strings.Contains(qs[1].Starter, "int(input())") || len(qs[1].Rubric) != 2 {
		t.Errorf("m2: %+v", qs[1])
	}
}

func TestRejects(t *testing.T) {
	if _, p := Parse("csv", []byte{0xff, 0xfe}, ids); len(p) == 0 {
		t.Error("binary accepted")
	}
	if _, p := Parse("xml", []byte("x"), ids); len(p) == 0 {
		t.Error("unknown format accepted")
	}
}
