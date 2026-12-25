package report

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/beta/scrub"
)

// Everything planted in testdata/journal-sample.jsonl that must never reach a report.
var planted = []string{
	"Sharma", "HomeNet", "a4:2b:b0", "dashboard.myschool", "abc123def456", "192.0.2.44", "kp-asha", "rahul", "Secret#2026",
	"Riya", "RIYA", "3f2504e0", "fe80::1c2b", "2001:db8", "priya", "mail.example", "eyJhbGci", "4f1c2d3e4a5b",
	"Asha", "98765", "43210", "91234", "56789", "2345 6789", "ABCDE1234F", "192.168.1.1", "my+secret", "videos.example",
	"private-thing", "hunter22",
}

// Things that help a developer and are not personal; they must stay.
var kept = []string{"2026.12.24.3", "10.42.0.1", "status 139", "Microcode SW error", "wrong fs type", "WRONG_KEY", // gitleaks:allow (a made-up hash the scrubber must keep)
	"3b5f1e0c9a8d7c6b5a4f3e2d1c0b9a8f7e6d5c4b3a2f1e0d9c8b7a6f5e4d3c2b1", "http://127.0.0.1:8730/books/"}

func deviceScrubber() *scrub.Scrubber {
	// What the device knows: its name, machine id, profile names, saved Wi-Fi names.
	return scrub.New([]scrub.Known{{Value: "Asha's laptop", Kind: "computer"}, {Value: "Asha", Kind: "name"},
		{Value: "4f1c2d3e4a5b6c7d8e9f0a1b2c3d4e5f", Kind: "id"}, {Value: "Sharma Family 5G", Kind: "wifi"}})
}

func TestJournalSampleHasNoPersonalData(t *testing.T) {
	for _, tc := range []struct {
		name string
		sc   *scrub.Scrubber
	}{{"device", deviceScrubber()}, {"receiver (knows nothing)", scrub.New(nil)}} {
		t.Run(tc.name, func(t *testing.T) {
			f, err := os.Open("../scrub/testdata/journal-sample.jsonl")
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			hidden := scrub.Counts{}
			entries := ParseJournal(f, tc.sc, 100, hidden)
			out, _ := json.MarshalIndent(entries, "", " ")
			text := string(out)
			t.Logf("scrubbed journal:\n%s\nhidden: %v", text, hidden)
			for _, p := range planted {
				if tc.name != "device" && (p == "Asha" || p == "4f1c2d3e4a5b") {
					continue // only the device knows these; the receiver still hides the ids it can see
				}
				if strings.Contains(text, p) {
					t.Errorf("personal data %q reached the report", p)
				}
			}
			for _, k := range kept {
				if !strings.Contains(text, k) {
					t.Errorf("useful text %q was removed", k)
				}
			}
			if hidden["dropped_line"] != 2 {
				t.Errorf("browser and sudo lines: dropped %d, want 2", hidden["dropped_line"])
			}
			if len(entries) != 17 {
				t.Errorf("%d entries, want 17", len(entries))
			}
		})
	}
}

func TestJournalFoldsRepeatsAndKeepsNewest(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 5; i++ {
		b.WriteString(`{"__REALTIME_TIMESTAMP":"1766650000000000","PRIORITY":"3","_SYSTEMD_UNIT":"khoj-web.service","MESSAGE":"same"}` + "\n")
	}
	for i := 0; i < 50; i++ {
		b.WriteString(`{"PRIORITY":"3","_SYSTEMD_UNIT":"khoj-web.service","MESSAGE":"msg ` + strings.Repeat("x", i) + `"}` + "\n")
	}
	got := ParseJournal(strings.NewReader(b.String()), scrub.New(nil), MaxJournal, scrub.Counts{})
	if len(got) != MaxJournal {
		t.Fatalf("%d entries", len(got))
	}
	if !strings.HasSuffix(got[len(got)-1].Message, strings.Repeat("x", 49)) {
		t.Errorf("newest not kept: %q", got[len(got)-1].Message)
	}
	all := ParseJournal(strings.NewReader(b.String()), scrub.New(nil), 1000, scrub.Counts{})
	if all[0].Count != 5 || all[0].Time != "2025-12-25T08:06:00Z" {
		t.Errorf("fold: %+v", all[0])
	}
}

func sample() *Feedback {
	png := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 32)...)
	return &Feedback{
		Schema: Schema, Kind: KindFeedback, ID: "0b9f1c2e-3d4a-4b5c-8d6e-7f8091a2b3c4",
		Created: time.Now().UTC().Truncate(time.Minute).Format(time.RFC3339), Category: "books", Role: "student",
		HowOften: "always", Language: "hi", Description: "किताब नहीं खुलती, मेरा फ़ोन 98765 43210",
		System: &System{Version: "2026.12.24.3", Commit: "3b5f1e0c9a8d", Channel: "beta", UpdateState: "idle",
			Mode: "school", Hardware: json.RawMessage(`{"ram_gb":4}`), FailedUnits: []string{"khoj-tutor.service"},
			Journal: []JournalEntry{{Time: "2026-12-25T08:06:00Z", Unit: "khoj-web.service", Priority: 3, Message: "x", Count: 1}}},
		Screenshot: &Screenshot{Type: "image/png", Width: 10, Height: 10, Data: base64.StdEncoding.EncodeToString(png)},
	}
}

func TestValidate(t *testing.T) {
	if err := sample().Validate(); err != nil {
		t.Fatal(err)
	}
	bad := map[string]func(f *Feedback){
		"bad_category": func(f *Feedback) { f.Category = "spam" },
		"bad_id":       func(f *Feedback) { f.ID = "1" },
		"bad_language": func(f *Feedback) { f.Language = "fr" },
		"bad_channel":  func(f *Feedback) { f.System.Channel = "dev" },
		"bad_version":  func(f *Feedback) { f.System.Version = "<script>" },
		"bad_screenshot": func(f *Feedback) {
			f.Screenshot.Data = base64.StdEncoding.EncodeToString([]byte("GIF89a not a png file"))
		},
		"bad_unit":    func(f *Feedback) { f.System.FailedUnits = []string{"a b"} },
		"bad_journal": func(f *Feedback) { f.System.Journal[0].Priority = 9 },
		"bad_description": func(f *Feedback) {
			f.Description = strings.Repeat("a", MaxDescription+1)
		},
		"empty": func(f *Feedback) { f.Description, f.System, f.Screenshot = " ", nil, nil },
	}
	for code, mut := range bad {
		f := sample()
		mut(f)
		if err := f.Validate(); Code(err) != code {
			t.Errorf("%s: got %v", code, err)
		}
	}
}

func TestDecodeRefusesUnknownFields(t *testing.T) {
	b, _ := json.Marshal(sample())
	b = []byte(strings.Replace(string(b), `"schema":1`, `"schema":1,"device_id":"x"`, 1))
	if _, err := DecodeFeedback(b); err == nil {
		t.Fatal("unknown field accepted")
	}
}

func TestScrubAgain(t *testing.T) {
	f := sample()
	f.System.Journal[0].Message = "from 192.0.2.9"
	f.Scrub(scrub.New(nil))
	if strings.Contains(f.Description, "98765") || f.System.Journal[0].Message != "from <ip>" {
		t.Errorf("not scrubbed: %q %q", f.Description, f.System.Journal[0].Message)
	}
	if f.Hidden["phone"] != 1 || f.Hidden["ip"] != 1 {
		t.Errorf("hidden %v", f.Hidden)
	}
}

func TestFileRoundTrip(t *testing.T) {
	payload, _ := json.Marshal(sample())
	file, err := NewFile(payload)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ReadFile(file)
	if err != nil || string(got) != string(payload) {
		t.Fatalf("round trip: %v", err)
	}
	tampered := strings.Replace(string(file), "books", "ask", 1)
	if _, err := ReadFile([]byte(tampered)); Code(err) != "bad_checksum" {
		t.Errorf("tampered file: %v", err)
	}
}

func TestHealth(t *testing.T) {
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	ok := `{"schema":1,"kind":"khoj-health","day":"2026-12-24","channel":"beta","version":"2026.12.24.3","boots":3,` +
		`"boots_good":2,"trials":{"2026.12.24.3":1},"rollbacks":{"2026.12.23.1":1},"crashes":{"khoj-tutor":2}}`
	if _, err := DecodeHealth([]byte(ok), now); err != nil {
		t.Fatal(err)
	}
	for _, b := range []string{
		strings.Replace(ok, `"boots_good":2`, `"boots_good":4`, 1),
		strings.Replace(ok, `"khoj-tutor"`, `"firefox"`, 1),
		strings.Replace(ok, `"day":"2026-12-24"`, `"day":"2026-11-01"`, 1),
		strings.Replace(ok, `"schema":1`, `"schema":1,"machine_id":"x"`, 1),
	} {
		if _, err := DecodeHealth([]byte(b), now); err == nil {
			t.Errorf("accepted %s", b)
		}
	}
}

func TestVersionOK(t *testing.T) {
	for _, v := range []string{"2026.12.24.3", "2026.12.3", "2026.12.3-beta", "2026.12.3-dev", "2026.12.0-unreleased.3b5f1e0c", "unknown"} {
		if !VersionOK(v) {
			t.Errorf("%q refused", v)
		}
	}
	for _, v := range []string{"", "1.2", "2026.12.3-beta; rm", "2026.12.3-<x>", "Asha's laptop", "2026.12.0-unreleased.XYZ"} {
		if VersionOK(v) {
			t.Errorf("%q accepted", v)
		}
	}
}
