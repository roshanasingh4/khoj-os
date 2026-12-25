// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package notify_test

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/dashboard/internal/auth"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/notify"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/policy"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/store"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/store/sqlite"
)

// browser is one fake browser: its keys and what its push service got.
type browser struct {
	key  *ecdh.PrivateKey
	auth []byte
	path string
}

// pushService is a fake push service that decrypts what it receives with
// the browsers' keys, as a browser would.
type pushService struct {
	t        *testing.T
	srv      *httptest.Server
	mu       sync.Mutex
	browsers map[string]*browser
	got      map[string][]notify.Payload
	headers  map[string]http.Header
	status   map[string]int
}

func newPushService(t *testing.T) *pushService {
	p := &pushService{t: t, browsers: map[string]*browser{}, got: map[string][]notify.Payload{},
		headers: map[string]http.Header{}, status: map[string]int{}}
	p.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p.mu.Lock()
		defer p.mu.Unlock()
		if code := p.status[r.URL.Path]; code != 0 {
			w.WriteHeader(code)
			return
		}
		b := p.browsers[r.URL.Path]
		body, _ := io.ReadAll(r.Body)
		if b == nil || r.Header.Get("Content-Encoding") != "aes128gcm" || !strings.HasPrefix(r.Header.Get("Authorization"), "vapid t=") {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var pl notify.Payload
		if err := json.Unmarshal(open(t, b, body), &pl); err != nil {
			t.Errorf("payload: %v", err)
		}
		p.got[r.URL.Path] = append(p.got[r.URL.Path], pl)
		p.headers[r.URL.Path] = r.Header.Clone()
		w.WriteHeader(http.StatusCreated)
	}))
	t.Cleanup(p.srv.Close)
	return p
}

func (p *pushService) host() string { u, _ := url.Parse(p.srv.URL); return u.Host }

func (p *pushService) newBrowser(name string) *browser {
	k, _ := ecdh.P256().GenerateKey(rand.Reader)
	a := make([]byte, 16)
	_, _ = rand.Read(a)
	b := &browser{key: k, auth: a, path: "/push/" + name}
	p.mu.Lock()
	p.browsers[b.path] = b
	p.mu.Unlock()
	return b
}

func (p *pushService) received(b *browser) []notify.Payload {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]notify.Payload(nil), p.got[b.path]...)
}

func open(t *testing.T, b *browser, body []byte) []byte {
	salt, idlen := body[:16], int(body[20])
	asPub, ct := body[21:21+idlen], body[21+idlen:]
	pub, _ := ecdh.P256().NewPublicKey(asPub)
	shared, _ := b.key.ECDH(pub)
	info := append(append([]byte("WebPush: info\x00"), b.key.PublicKey().Bytes()...), asPub...)
	ikm, _ := hkdf.Key(sha256.New, shared, b.auth, string(info), 32)
	cek, _ := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	nonce, _ := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	block, _ := aes.NewCipher(cek)
	gcm, _ := cipher.NewGCM(block)
	pt, err := gcm.Open(nil, nonce, ct, nil)
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}
	return bytes.TrimSuffix(pt, []byte{2})
}

type family struct {
	st       *sqlite.DB
	svc      *notify.Service
	push     *pushService
	device   store.OSDevice
	obs      store.Store
	asha     store.User // guardian, two browsers
	ravi     store.User // guardian, one browser
	outsider store.User // in another family
	now      time.Time
}

func setup(t *testing.T) *family {
	t.Helper()
	ctx := context.Background()
	st, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC) // a Wednesday, 17:30 in India
	user := func(email string) store.User {
		id, err := st.CreateUser(ctx, email, "x", store.RoleViewer, now)
		if err != nil {
			t.Fatal(err)
		}
		u, _ := st.UserByID(ctx, id)
		return u
	}
	f := &family{st: st, push: newPushService(t), now: now,
		asha: user("asha@example.com"), ravi: user("ravi@example.com"), outsider: user("other@example.com")}
	gid, _ := st.CreateGroup(ctx, "Home", now)
	other, _ := st.CreateGroup(ctx, "Other", now)
	_ = st.AddMember(ctx, gid, f.asha.ID)
	_ = st.AddMember(ctx, gid, f.ravi.ID)
	_ = st.AddMember(ctx, other, f.outsider.ID)

	sender, err := notify.NewSender(notify.Config{Ephemeral: true, Subject: "mailto:ops@example.org", ExtraHosts: []string{f.push.host()}})
	if err != nil {
		t.Fatal(err)
	}
	sender.Now = func() time.Time { return f.now }
	f.svc = notify.New(st, sender, slog.New(slog.NewTextHandler(io.Discard, nil)))
	f.svc.Now = func() time.Time { return f.now }

	claim, link := auth.NewToken(), auth.NewToken()
	if err := st.CreateDeviceClaim(ctx, auth.HashToken(claim), auth.HashToken(link), "machine-0001", "khoj-pc", now, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := st.ApproveDeviceClaim(ctx, auth.HashToken(link), gid, "Asha's computer", f.asha.Email, now, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	// Through the observed store: linking is itself a notification.
	obs := notify.Observe(st, f.svc)
	f.obs = obs
	if f.device, err = obs.CollectDeviceClaim(ctx, auth.HashToken(claim), auth.HashToken(auth.NewToken()), auth.NewUUID(), policy.Default().JSON(), now); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *family) subscribe(t *testing.T, u store.User, b *browser, lang string) {
	t.Helper()
	err := f.st.SavePushSubscription(context.Background(), store.PushSubscription{UserID: u.ID, Endpoint: f.push.srv.URL + b.path,
		P256dh: b.key.PublicKey().Bytes(), Auth: b.auth, Lang: lang, CreatedAt: f.now}, notify.MaxSubscriptionsPerUser)
	if err != nil {
		t.Fatal(err)
	}
}

func TestFanOut(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	a1, a2, r1, o1 := f.push.newBrowser("asha-phone"), f.push.newBrowser("asha-laptop"), f.push.newBrowser("ravi"), f.push.newBrowser("outsider")
	f.subscribe(t, f.asha, a1, "en")
	f.subscribe(t, f.asha, a2, "hi")
	f.subscribe(t, f.ravi, r1, "en")
	f.subscribe(t, f.outsider, o1, "en")

	st, err := f.svc.Deliver(ctx, notify.Event{Kind: notify.KindTimeOver, DeviceID: f.device.ID})
	if err != nil {
		t.Fatal(err)
	}
	if st.Sent != 3 {
		t.Fatalf("sent %d, want 3 (two browsers of one guardian, one of the other): %+v", st.Sent, st)
	}
	if got := f.push.received(o1); len(got) != 0 {
		t.Fatalf("another family's guardian was told: %+v", got)
	}
	en, hi := f.push.received(a1), f.push.received(a2)
	if len(en) != 1 || en[0].Title != "Asha's computer: time is over" || en[0].Device != f.device.ID || en[0].Open != "computer" {
		t.Fatalf("english: %+v", en)
	}
	if len(hi) != 1 || hi[0].Title != "Asha's computer: समय पूरा हुआ" {
		t.Fatalf("hindi: %+v", hi)
	}
	f.push.mu.Lock()
	h := f.push.headers[a1.path]
	f.push.mu.Unlock()
	if h.Get("Urgency") != "high" || h.Get("TTL") != "3600" || len(h.Get("Topic")) != 32 {
		t.Fatalf("headers: %v", h)
	}

	// Ravi turns time notifications off; Asha sets quiet hours 17:00 to 07:00.
	if err := f.st.SaveNotifyPrefs(ctx, store.NotifyPrefs{UserID: f.ravi.ID, Off: []string{"time"}, QuietStart: -1, QuietEnd: -1}); err != nil {
		t.Fatal(err)
	}
	if err := f.st.SaveNotifyPrefs(ctx, store.NotifyPrefs{UserID: f.asha.ID, QuietStart: 17 * 60, QuietEnd: 7 * 60}); err != nil {
		t.Fatal(err)
	}
	st, _ = f.svc.Deliver(ctx, notify.Event{Kind: notify.KindTimeWarning, DeviceID: f.device.ID})
	if st.Sent != 0 || st.Skipped != 2 {
		t.Fatalf("time warning: %+v (Ravi has it off, Asha is in quiet hours)", st)
	}
	// A safety alert still arrives in quiet hours, silently.
	st, _ = f.svc.Deliver(ctx, notify.Event{Kind: notify.KindSafety, DeviceID: f.device.ID})
	if st.Sent != 3 {
		t.Fatalf("safety: %+v", st)
	}
	if got := f.push.received(a1); !got[len(got)-1].Silent {
		t.Fatalf("not silent in quiet hours: %+v", got[len(got)-1])
	}
	if got := f.push.received(r1); got[len(got)-1].Silent || got[len(got)-1].Kind != notify.KindSafety {
		t.Fatalf("ravi: %+v", got[len(got)-1])
	}

	// A subscription the push service says is gone is deleted.
	f.push.mu.Lock()
	f.push.status[a2.path] = http.StatusGone
	f.push.mu.Unlock()
	st, _ = f.svc.Deliver(ctx, notify.Event{Kind: notify.KindClock, DeviceID: f.device.ID})
	if st.Gone != 1 {
		t.Fatalf("gone: %+v", st)
	}
	subs, _ := f.st.PushSubscriptions(ctx, f.asha.ID)
	if len(subs) != 1 || subs[0].Endpoint != f.push.srv.URL+a1.path {
		t.Fatalf("subscriptions after 410: %+v", subs)
	}
}

// Nothing a notification carries is a website, a page title or content:
// only the fixed texts, the computer's name and ids.
func TestPayloadHasNoContent(t *testing.T) {
	f := setup(t)
	b := f.push.newBrowser("asha")
	f.subscribe(t, f.asha, b, "en")
	for _, kind := range []string{notify.KindTimeWarning, notify.KindTimeOver, notify.KindSafety, notify.KindWeekly, notify.KindUpdate, notify.KindClock, notify.KindLinked} {
		if _, err := f.svc.Deliver(context.Background(), notify.Event{Kind: kind, DeviceID: f.device.ID}); err != nil {
			t.Fatal(err)
		}
	}
	_, _ = f.svc.Deliver(context.Background(), notify.Event{Kind: notify.KindRequest, DeviceID: f.device.ID,
		Request: &notify.Request{ID: auth.NewUUID(), Kind: notify.RequestSite, ExpiresAt: f.now.Add(10 * time.Minute)}})
	_, _ = f.svc.Deliver(context.Background(), notify.Event{Kind: notify.KindRequest, DeviceID: f.device.ID,
		Request: &notify.Request{ID: auth.NewUUID(), Kind: notify.RequestAppInstall, App: "https://evil.example/x", ExpiresAt: f.now.Add(10 * time.Minute)}})
	for _, p := range f.push.received(b) {
		raw, _ := json.Marshal(p)
		for _, bad := range []string{"http", "www.", ".com", "evil"} {
			if strings.Contains(strings.ToLower(string(raw)), bad) {
				t.Errorf("%s payload contains %q: %s", p.Kind, bad, raw)
			}
		}
	}
	if n := len(f.push.received(b)); n != 9 {
		t.Fatalf("got %d notifications, want 9", n)
	}
}

func TestRequestButtons(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	a, r := f.push.newBrowser("asha"), f.push.newBrowser("ravi")
	f.subscribe(t, f.asha, a, "en")
	f.subscribe(t, f.ravi, r, "hi")
	req := notify.Request{ID: "k1", Kind: notify.RequestMoreTime, Minutes: 30, ExpiresAt: f.now.Add(10 * time.Minute),
		Buttons:   map[int64]notify.Buttons{f.asha.ID: {Approve: "asha-yes", Deny: "asha-no"}, f.ravi.ID: {Approve: "ravi-yes", Deny: "ravi-no"}},
		AnswerURL: "https://evil.example/steal"}
	if _, err := f.svc.Deliver(ctx, notify.Event{Kind: notify.KindRequest, DeviceID: f.device.ID, Request: &req}); err != nil {
		t.Fatal(err)
	}
	pa, pr := f.push.received(a)[0], f.push.received(r)[0]
	if len(pa.Actions) != 2 || pa.Actions[0] != (notify.Action{Action: "approve", Title: "Give 30 min", Token: "asha-yes"}) ||
		pa.Actions[1] != (notify.Action{Action: "deny", Title: "Say no", Token: "asha-no"}) {
		t.Fatalf("asha's buttons: %+v", pa.Actions)
	}
	if pr.Actions[0].Token != "ravi-yes" || pr.Actions[1].Title != "मना करें" || pr.Actions[0].Title != "30 मिनट दें" {
		t.Fatalf("ravi's buttons: %+v", pr.Actions)
	}
	if pa.Answer != notify.DefaultAnswerURL {
		t.Fatalf("answer URL %q: only same-origin /api/ paths are allowed", pa.Answer)
	}
	if !pa.Sticky || pa.Title != "More time asked on Asha's computer" || pa.Body != "30 more minutes. Give them, or say no." || pa.Tag != "req-k1" {
		t.Fatalf("request: %+v", pa)
	}
	if pa.Done["approved"] != "Asha's computer: 30 more minutes given" || pa.Done["used"] == "" || pa.Done["denied"] == "" {
		t.Fatalf("done texts: %v", pa.Done)
	}

	// A guardian Requests gave no buttons (not allowed to decide) is still told.
	delete(req.Buttons, f.ravi.ID)
	req.ID, req.AnswerURL = "k2", "/api/requests/v1/actions"
	_, _ = f.svc.Deliver(ctx, notify.Event{Kind: notify.KindRequest, DeviceID: f.device.ID, Request: &req})
	if got := f.push.received(r); len(got) != 2 || len(got[1].Actions) != 0 || got[1].Answer != "" {
		t.Fatalf("no buttons for ravi: %+v", got)
	}
	// An expired request has no buttons.
	f.now = f.now.Add(11 * time.Minute)
	req.ID = "k3"
	_, _ = f.svc.Deliver(ctx, notify.Event{Kind: notify.KindRequest, DeviceID: f.device.ID, Request: &req})
	if got := f.push.received(a); len(got[2].Actions) != 0 {
		t.Fatalf("buttons on an expired request: %+v", got[2])
	}

	// Closing replaces the notification (same tag), silently.
	_, _ = f.svc.Deliver(ctx, notify.Event{Kind: notify.KindAnswered, DeviceID: f.device.ID, Request: &notify.Request{ID: "k1", Kind: notify.RequestMoreTime},
		Outcome: &notify.Outcome{State: "denied"}})
	got := f.push.received(r)
	if c := got[len(got)-1]; c.Tag != "req-k1" || !c.Silent || c.Title != "Asha's computer: माँग से मना किया गया" {
		t.Fatalf("closed: %+v", c)
	}
}

func TestWeeklyOnce(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	if err := f.st.TouchOSDevice(ctx, f.device.ID, f.now); err != nil {
		t.Fatal(err)
	}
	if n, _ := f.svc.Weekly(ctx); n != 0 {
		t.Fatalf("weekly on a Wednesday: %d", n)
	}
	f.now = time.Date(2026, 12, 27, 13, 0, 0, 0, time.UTC) // Sunday 18:30 in India
	if n, err := f.svc.Weekly(ctx); n != 1 || err != nil {
		t.Fatalf("weekly: %d %v", n, err)
	}
	if n, _ := f.svc.Weekly(ctx); n != 0 {
		t.Fatalf("weekly twice: %d", n)
	}
}

func TestInQuiet(t *testing.T) {
	at := func(h, m int) time.Time { return time.Date(2026, 1, 1, h, m, 0, 0, time.UTC) }
	night := store.NotifyPrefs{QuietStart: 22 * 60, QuietEnd: 7 * 60}
	day := store.NotifyPrefs{QuietStart: 13 * 60, QuietEnd: 15 * 60}
	none := store.NotifyPrefs{QuietStart: -1, QuietEnd: -1}
	for _, c := range []struct {
		p    store.NotifyPrefs
		t    time.Time
		want bool
	}{
		{night, at(23, 0), true}, {night, at(3, 0), true}, {night, at(7, 0), false}, {night, at(21, 59), false},
		{day, at(14, 0), true}, {day, at(15, 0), false}, {none, at(3, 0), false},
	} {
		if got := notify.InQuiet(c.p, c.t); got != c.want {
			t.Errorf("%+v at %s: %v", c.p, c.t.Format("15:04"), got)
		}
	}
}

// The usage report's daily help count going up is pushed as a safety
// alert; the same report again is not.
func TestSafetyFromUsageReport(t *testing.T) {
	f := setup(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	b := f.push.newBrowser("asha")
	f.subscribe(t, f.asha, b, "en")
	f.svc.Start(ctx)
	day := []store.UsageDay{{Date: "2026-12-23", Minutes: 40, SafetyAlerts: 1}}
	for range 2 {
		if err := f.obs.ReplaceUsage(ctx, f.device.ID, day, f.now); err != nil {
			t.Fatal(err)
		}
	}
	count := func() (n int) {
		for _, p := range f.push.received(b) {
			if p.Kind == notify.KindSafety {
				n++
			}
		}
		return n
	}
	deadline := time.Now().Add(5 * time.Second)
	for count() == 0 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	time.Sleep(200 * time.Millisecond)
	if n := count(); n != 1 {
		t.Fatalf("%d safety alerts pushed, want 1", n)
	}
	for _, p := range f.push.received(b) {
		if p.Kind == notify.KindSafety && p.Body != "Your child may need you. What they saw is never sent." {
			t.Fatalf("safety text %q", p.Body)
		}
	}
}

// time_over on the usage report is pushed once per computer per date, and
// not for an old date sent late.
func TestTimeOverFromUsageReport(t *testing.T) {
	f := setup(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	b := f.push.newBrowser("asha")
	f.subscribe(t, f.asha, b, "en")
	f.svc.Start(ctx)
	today := f.now.In(f.svc.Location).Format(time.DateOnly)
	old := f.now.In(f.svc.Location).AddDate(0, 0, -3).Format(time.DateOnly)
	for range 2 {
		days := []store.UsageDay{{Date: today, Minutes: 120, TimeOver: true}, {Date: old, Minutes: 90, TimeOver: true}}
		if err := f.obs.ReplaceUsage(ctx, f.device.ID, days, f.now); err != nil {
			t.Fatal(err)
		}
	}
	count := func() (n int) {
		for _, p := range f.push.received(b) {
			if p.Kind == notify.KindTimeOver {
				n++
			}
		}
		return n
	}
	deadline := time.Now().Add(5 * time.Second)
	for count() == 0 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	time.Sleep(200 * time.Millisecond)
	if n := count(); n != 1 {
		t.Fatalf("%d time-over pushes, want 1", n)
	}
	for _, p := range f.push.received(b) {
		if p.Kind == notify.KindTimeOver && p.Body != "Computer time for today has ended." {
			t.Fatalf("time-over text %q", p.Body)
		}
	}
}
