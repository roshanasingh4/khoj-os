package agent

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The exam page gets the lab notices from khoj-web, GET only, and an empty list when khoj-web does not answer.
func TestNoticesPassThrough(t *testing.T) {
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/system/notifications" || r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"notifications":[{"id":"saving-work","kind":"error","title":{"en":"Saving your work"}}]}`)
	}))
	defer web.Close()
	a, err := New(Options{State: t.TempDir(), WWW: t.TempDir(), Shared: t.TempDir(), RunDir: t.TempDir(), Web: web.URL})
	if err != nil {
		t.Fatal(err)
	}
	h := a.Handler()
	do := func(method string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "/api/system/notifications", nil)
		r.Host = "127.0.0.1:8760"
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := do("GET"); w.Code != 200 || !strings.Contains(w.Body.String(), `"saving-work"`) || w.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("GET: %d %s", w.Code, w.Body)
	}
	if w := do("DELETE"); w.Code == 200 {
		t.Errorf("DELETE was answered: %s", w.Body)
	}
	web.Close()
	if w := do("GET"); w.Code != 200 || strings.TrimSpace(w.Body.String()) != `{"notifications":[]}` {
		t.Errorf("khoj-web down: %d %s", w.Code, w.Body)
	}
}
