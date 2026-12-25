package system

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"
)

// PolicydVolume asks khoj-policyd for the volume of the student's session: policyd runs as root and sets the
// default PipeWire sink there (`wpctl set-volume @DEFAULT_AUDIO_SINK@`), which khoj-web, a system service with a
// dynamic user, cannot reach. GET and POST /v1/volume with { "percent"?, "muted"? } answer { "percent", "muted" };
// 404 (an older policyd) means ErrUnsupported, remembered for a minute; 503 no_session means ErrUnavailable.
type PolicydVolume struct {
	Base   *url.URL // http://127.0.0.1:8731
	Client *http.Client

	mu          sync.Mutex
	unsupported time.Time
}

func (p *PolicydVolume) Volume(ctx context.Context) (Volume, error) {
	return p.do(ctx, http.MethodGet, nil)
}

func (p *PolicydVolume) SetVolume(ctx context.Context, percent *int, muted *bool) (Volume, error) {
	body := map[string]any{}
	if percent != nil {
		body["percent"] = *percent
	}
	if muted != nil {
		body["muted"] = *muted
	}
	return p.do(ctx, http.MethodPost, body)
}

func (p *PolicydVolume) do(ctx context.Context, method string, body map[string]any) (Volume, error) {
	p.mu.Lock()
	skip := !p.unsupported.IsZero() && time.Since(p.unsupported) < time.Minute
	p.mu.Unlock()
	if skip {
		return Volume{}, ErrUnsupported
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	var rd *bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	u := p.Base.JoinPath("/v1/volume")
	var req *http.Request
	var err error
	if rd != nil {
		req, err = http.NewRequestWithContext(ctx, method, u.String(), rd)
	} else {
		req, err = http.NewRequestWithContext(ctx, method, u.String(), nil)
	}
	if err != nil {
		return Volume{}, err
	}
	if rd != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	c := p.Client
	if c == nil {
		c = http.DefaultClient
	}
	res, err := c.Do(req)
	if err != nil {
		return Volume{}, ErrUnsupported // policyd down: the card mixer still works
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusMethodNotAllowed:
		p.mu.Lock()
		p.unsupported = time.Now()
		p.mu.Unlock()
		return Volume{}, ErrUnsupported
	case res.StatusCode == http.StatusBadRequest:
		return Volume{}, ErrInvalid
	case res.StatusCode != http.StatusOK:
		return Volume{}, fmt.Errorf("%w: policyd volume %d", ErrUnavailable, res.StatusCode)
	}
	var v Volume
	if err := json.NewDecoder(res.Body).Decode(&v); err != nil || v.Percent < 0 || v.Percent > 100 {
		return Volume{}, ErrUnavailable
	}
	return v, nil
}
