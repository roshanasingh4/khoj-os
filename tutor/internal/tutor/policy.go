package tutor

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// PolicyClient asks khoj-policyd whether the tutor may run
// (GET /v1/apps/allowed?app=khoj-tutor, which combines allowed apps, exam mode and run hours).
type PolicyClient struct {
	URL  string
	HTTP *http.Client
}

// PolicyStatus is policyd's answer for khoj-tutor.
type PolicyStatus struct {
	Allowed bool
	// Reason is "not_listed", "exam_mode" or "time_over" when not allowed.
	Reason string
}

// ExamMode reports whether exam mode is why the tutor is off.
func (p PolicyStatus) ExamMode() bool { return !p.Allowed && p.Reason == "exam_mode" }

// ErrorCode is the tutor's error code for a refusal by policy.
func (p PolicyStatus) ErrorCode() string {
	switch p.Reason {
	case "exam_mode":
		return "exam_mode"
	case "time_over":
		return "time_over"
	}
	return "not_allowed"
}

// Check asks policyd. Callers fail closed on error.
func (c *PolicyClient) Check(ctx context.Context) (PolicyStatus, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(c.URL, "/")+"/v1/apps/allowed?app=khoj-tutor", nil)
	if err != nil {
		return PolicyStatus{}, err
	}
	hc := c.HTTP
	if hc == nil {
		hc = http.DefaultClient
	}
	resp, err := hc.Do(req)
	if err != nil {
		return PolicyStatus{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return PolicyStatus{}, fmt.Errorf("policyd: HTTP %d", resp.StatusCode)
	}
	var st struct {
		Allowed *bool   `json:"allowed"`
		Reason  *string `json:"reason"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&st); err != nil {
		return PolicyStatus{}, fmt.Errorf("policyd: %w", err)
	}
	if st.Allowed == nil {
		return PolicyStatus{}, fmt.Errorf("policyd: no allowed field")
	}
	out := PolicyStatus{Allowed: *st.Allowed}
	if st.Reason != nil {
		out.Reason = *st.Reason
	}
	return out, nil
}
