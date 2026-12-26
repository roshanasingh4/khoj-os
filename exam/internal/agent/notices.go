package agent

import (
	"cmp"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"
)

// notices passes khoj-web's GET /api/system/notifications through, read only, so the lab notices (a UPS on battery,
// "saving your work" before the computer turns off; docs/contracts.md, "Lab mode, notices and recovery") reach the
// student during an exam too. The shared runtime on the exam page shows them as toasts. When khoj-web does not
// answer, the list is empty: the notices are best effort, and the exam page stays quiet.
func (a *Agent) notices(w http.ResponseWriter, r *http.Request) {
	web := strings.TrimSuffix(cmp.Or(a.opt.Web, "http://127.0.0.1:8730"), "/")
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	body := []byte(`{"notifications":[]}`)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, web+"/api/system/notifications", nil)
	if err == nil {
		if res, err := a.hc.Do(req); err == nil {
			b, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
			res.Body.Close()
			if err == nil && res.StatusCode == http.StatusOK && json.Valid(b) {
				body = b
			}
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(body)
}
