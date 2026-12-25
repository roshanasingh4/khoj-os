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

// PolicyClient reads exam mode and the allowed apps from khoj-policyd (GET /v1/state).
type PolicyClient struct {
	URL  string
	HTTP *http.Client
}

// PolicyStatus is what the tutor needs from the device policy.
type PolicyStatus struct {
	ExamMode bool
	// Allowed is false when the policy lists allowed apps and khoj-tutor is not one of them.
	Allowed bool
}

// Check asks policyd for the current state. Callers fail closed on error.
func (c *PolicyClient) Check(ctx context.Context) (PolicyStatus, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(c.URL, "/")+"/v1/state", nil)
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
		Policy *struct {
			ExamMode    bool      `json:"exam_mode"`
			AllowedApps *[]string `json:"allowed_apps"`
		} `json:"policy"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&st); err != nil {
		return PolicyStatus{}, fmt.Errorf("policyd: %w", err)
	}
	out := PolicyStatus{Allowed: true}
	if st.Policy != nil {
		out.ExamMode = st.Policy.ExamMode
		if st.Policy.AllowedApps != nil {
			out.Allowed = false
			for _, a := range *st.Policy.AllowedApps {
				if a == "khoj-tutor" {
					out.Allowed = true
				}
			}
		}
	}
	return out, nil
}
