package teacher

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/roshanasingh4/khoj-os/classroom/internal/proto"
)

func testServer(t *testing.T) *Server {
	t.Helper()
	s, err := New(Config{StateDir: t.TempDir(), NoMDNS: true})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// call runs a remote handler with a JSON body and decodes its answer.
func call(t *testing.T, h func(w *httptest.ResponseRecorder), out any) {
	t.Helper()
	w := httptest.NewRecorder()
	h(w)
	if w.Code != 200 {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	if out != nil {
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			t.Fatal(err)
		}
	}
}

func setRoster(t *testing.T, s *Server, students []proto.Student) []proto.Student {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"students": students})
	var res struct{ Students []proto.Student }
	call(t, func(w *httptest.ResponseRecorder) {
		s.rRosterSet(w, httptest.NewRequest("POST", "/classroom/api/remote/roster", nil), body)
	}, &res)
	return res.Students
}

func TestRegisterAllAndUndo(t *testing.T) {
	s := testServer(t)
	st := setRoster(t, s, []proto.Student{{Roll: "1", Name: "Asha"}, {Roll: "2", Name: "Bilal"}, {Roll: "3", Name: "Chitra"}})
	day := s.today()
	s.mu.Lock()
	s.st.Seen[day] = map[string]bool{st[0].ID: true}      // signed in at a PC
	s.st.Register[day] = map[string]string{st[1].ID: "A"} // marked absent by hand
	s.mu.Unlock()

	var all struct {
		Previous       map[string]string
		Present, Total int
	}
	call(t, func(w *httptest.ResponseRecorder) {
		s.rRegisterAll(w, httptest.NewRequest("POST", "/", nil), []byte(`{"date":"`+day+`"}`))
	}, &all)
	if all.Present != 3 || all.Total != 3 {
		t.Fatalf("present %d of %d", all.Present, all.Total)
	}
	if len(all.Previous) != 2 || all.Previous[st[1].ID] != "A" || all.Previous[st[2].ID] != "" {
		t.Fatalf("previous marks: %v", all.Previous)
	}
	if _, ok := all.Previous[st[0].ID]; ok {
		t.Fatal("a student already present was changed")
	}

	undo, _ := json.Marshal(map[string]any{"date": day, "marks": all.Previous})
	var back struct{ Present int }
	call(t, func(w *httptest.ResponseRecorder) {
		s.rRegisterRestore(w, httptest.NewRequest("POST", "/", nil), undo)
	}, &back)
	if back.Present != 1 {
		t.Fatalf("after undo %d present, want 1", back.Present)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.st.Register[day][st[1].ID] != "A" {
		t.Fatal("undo lost the hand-made absent mark")
	}
	if _, ok := s.st.Register[day][st[2].ID]; ok {
		t.Fatal("undo left a mark where there was none")
	}
}

func TestRosterEditKeepsIDs(t *testing.T) {
	s := testServer(t)
	st := setRoster(t, s, []proto.Student{{Roll: "1", Name: "Asha Kumari"}, {Roll: "2", Name: "Bilal Khan"}, {Roll: "3", Name: "Chitra Devi"}})
	ids := map[string]string{}
	for _, x := range st {
		ids[x.Name] = x.ID
	}
	// The phone sends no IDs: a name spelt again under the same roll, a roll number changed, one student gone, one new.
	st = setRoster(t, s, []proto.Student{{Roll: "1", Name: "Asha Kumari Singh"}, {Roll: "7", Name: "Bilal Khan"}, {Roll: "4", Name: "Dev Sharma"}})
	got := map[string]string{}
	for _, x := range st {
		got[x.Name] = x.ID
	}
	if got["Asha Kumari Singh"] != ids["Asha Kumari"] {
		t.Fatal("renaming a student (same roll number) gave them a new ID")
	}
	if got["Bilal Khan"] != ids["Bilal Khan"] {
		t.Fatal("changing a roll number (same name) gave the student a new ID")
	}
	if d := got["Dev Sharma"]; d == "" || d == ids["Chitra Devi"] || d == ids["Asha Kumari"] || d == ids["Bilal Khan"] {
		t.Fatalf("a new student got an old ID: %q", d)
	}
	// An ID the phone sends wins over a roll number match.
	st = setRoster(t, s, []proto.Student{{ID: got["Bilal Khan"], Roll: "1", Name: "Bilal Khan"}, {Roll: "1", Name: "Asha"}})
	if st[0].ID == st[1].ID {
		t.Fatal("two students share an ID")
	}
	for _, x := range st {
		if x.Name == "Bilal Khan" && x.ID != ids["Bilal Khan"] {
			t.Fatal("the ID the phone sent was not kept")
		}
	}
}

func TestQuizLiveHasJoinQR(t *testing.T) {
	s := testServer(t)
	call(t, func(w *httptest.ResponseRecorder) {
		s.rQuizStart(w, httptest.NewRequest("POST", "/", nil), []byte(`{"id":"bank-sci6-food"}`))
	}, nil)
	var live struct {
		Active    bool
		JoinCode  string `json:"join_code"`
		JoinQRSVG string `json:"join_qr_svg"`
	}
	call(t, func(w *httptest.ResponseRecorder) {
		s.rQuizLive(w, httptest.NewRequest("GET", "/", nil), nil)
	}, &live)
	if !live.Active || live.JoinCode == "" || !strings.HasPrefix(live.JoinQRSVG, "<svg") {
		t.Fatalf("live quiz without a join QR code: active=%v code=%q svg=%.20q", live.Active, live.JoinCode, live.JoinQRSVG)
	}
}
