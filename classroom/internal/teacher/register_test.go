package teacher

import (
	"encoding/json"
	"net/http/httptest"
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
