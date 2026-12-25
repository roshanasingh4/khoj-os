// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package notify sends guardians Web Push notifications about their
// family's computers: time almost or over, a child's request (from the
// Requests component, with answer buttons), linking and unlinking, a
// safety alert, the weekly summary, an installed update and a changed
// clock. Each guardian turns kinds on or off and sets quiet hours.
//
// A notification says which computer and what kind of thing happened.
// It never carries a website, a page title, or anything the child typed
// or saw (docs/contracts.md, "Guardian notifications").
package notify

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/roshanasingh4/khoj-os/dashboard/internal/store"
)

// Event kinds.
const (
	KindTimeWarning = "time_warning"     // 5 minutes of computer time left
	KindTimeOver    = "time_over"        // computer time is over
	KindRequest     = "request"          // a child's request, from Requests
	KindAnswered    = "answered"         // a request was answered (replaces the request's notification)
	KindLinked      = "linked"           // a computer was linked
	KindUnlinked    = "unlinked"         // a computer was unlinked
	KindSafety      = "safety_alert"     // generic, no content
	KindWeekly      = "weekly_summary"   // the weekly summary is ready
	KindUpdate      = "update_installed" // an OS update was installed
	KindClock       = "clock_changed"    // the computer's clock was changed
	KindTest        = "test"             // "Send a test notification"
)

// Request kinds, as Requests (requests/) names them.
const (
	RequestMoreTime   = "more_time"
	RequestAppInstall = "app_install"
	RequestSite       = "site"
	RequestExtraHours = "extra_hours"
)

// Prefs are the kinds a guardian can turn on or off, in the order the
// settings page lists them. "time" is "time is over", from the usage
// report's time_over; "5 minutes left" and "update" have no source yet
// (the computer's events endpoint was retired, docs/contracts.md, C14),
// so "update" is left off the page until a contract gives it one; their
// kinds and texts are kept.
var Prefs = []string{"time", "time_request", "install_request", "site_request", "link", "safety", "weekly", "clock"}

// prefOf maps an event (and, for requests, the request kind) to its pref.
func prefOf(kind, reqKind string) string {
	switch kind {
	case KindTimeWarning, KindTimeOver:
		return "time"
	case KindRequest, KindAnswered:
		switch reqKind {
		case RequestAppInstall:
			return "install_request"
		case RequestSite:
			return "site_request"
		}
		return "time_request"
	case KindLinked, KindUnlinked:
		return "link"
	case KindSafety:
		return "safety"
	case KindWeekly:
		return "weekly"
	case KindUpdate:
		return "update"
	case KindClock:
		return "clock"
	}
	return ""
}

// quietDropped are the kinds not sent at all during quiet hours. Every
// other kind arrives silently then (no sound or vibration).
var quietDropped = map[string]bool{KindTimeWarning: true, KindTimeOver: true, KindWeekly: true, KindUpdate: true}

// Limits.
const (
	MaxSubscriptionsPerUser = 10
	queueSize               = 512
	workers                 = 4
)

// Request is a child's request as Requests (requests/) hands it over.
// Requests owns the request, who may answer it, and what an answer does;
// this package only shows it and carries the guardian's tap back.
type Request struct {
	ID        string    // Requests' key for the request
	Kind      string    // RequestMoreTime, RequestAppInstall, RequestSite, RequestExtraHours
	Minutes   int       // more_time and extra_hours: what the child asked for
	App       string    // app_install: the app's name or id from the store catalog (never a URL)
	ExpiresAt time.Time // when the request can no longer be answered
	// Buttons are each guardian's one-time answer tokens, by user id. A
	// guardian with none gets the notification without buttons.
	Buttons map[int64]Buttons
	// AnswerURL is the same-origin path the service worker posts
	// {"token"} to (default DefaultAnswerURL).
	AnswerURL string
}

// Buttons are one guardian's answer tokens for one request.
type Buttons struct{ Approve, Deny string }

// DefaultAnswerURL is Requests' quick action endpoint on the dashboard.
const DefaultAnswerURL = "/api/requests/v1/actions"

// Outcome is how a request ended, for RequestClosed.
type Outcome struct {
	State   string // "approved", "denied", "expired" or "cancelled"
	Minutes int
}

// ErrUnavailable means push is not set up on this dashboard.
var ErrUnavailable = errors.New("notify: not available")

// Event is something to tell a computer's guardians.
type Event struct {
	Kind     string
	DeviceID string
	// Name and GroupID are looked up from DeviceID when empty; the
	// unlinked event passes them because the computer is already gone.
	Name    string
	GroupID int64
	Request *Request // KindRequest and KindAnswered
	Outcome *Outcome // KindAnswered
	OnlyFor int64    // KindTest: one guardian
}

// Service fans events out to guardians' browsers.
type Service struct {
	Store    store.Store
	Sender   *Sender // nil: push is not set up (no VAPID key)
	Log      *slog.Logger
	Now      func() time.Time
	Location *time.Location // for quiet hours and the weekly summary

	queue chan Event
	once  sync.Once
}

// New returns a Service; call Start to run its workers.
func New(st store.Store, sender *Sender, log *slog.Logger) *Service {
	loc, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		loc = time.FixedZone("IST", 5*3600+1800)
	}
	return &Service{Store: st, Sender: sender, Log: log, Now: time.Now, Location: loc, queue: make(chan Event, queueSize)}
}

// Enabled reports whether push is set up.
func (s *Service) Enabled() bool { return s != nil && s.Sender != nil }

// PublicKey is the VAPID key browsers subscribe with, or "".
func (s *Service) PublicKey() string {
	if !s.Enabled() {
		return ""
	}
	return s.Sender.VAPID.PublicKey()
}

// Start runs the delivery workers and the weekly summary until ctx ends.
func (s *Service) Start(ctx context.Context) {
	s.once.Do(func() {
		for range workers {
			go func() {
				for {
					select {
					case <-ctx.Done():
						return
					case e := <-s.queue:
						if _, err := s.Deliver(ctx, e); err != nil && ctx.Err() == nil {
							s.Log.Error("notify", "kind", e.Kind, "err", err)
						}
					}
				}
			}()
		}
		go s.weeklyLoop(ctx)
	})
}

// Notify queues e. It never blocks: when the queue is full the event is
// dropped and logged.
func (s *Service) Notify(e Event) {
	if !s.Enabled() {
		return
	}
	select {
	case s.queue <- e:
	default:
		s.Log.Warn("notify queue full; event dropped", "kind", e.Kind)
	}
}

// RequestCreated tells the computer's guardians about a child's request.
// Requests calls it once per request.
func (s *Service) RequestCreated(deviceID string, r Request) {
	s.Notify(Event{Kind: KindRequest, DeviceID: deviceID, Request: &r})
}

// RequestClosed replaces the request's notification on every guardian's
// browser with how it ended. Requests calls it when a request is answered
// (from anywhere), cancelled or expires; its tokens stop working there.
func (s *Service) RequestClosed(deviceID string, r Request, o Outcome) {
	s.Notify(Event{Kind: KindAnswered, DeviceID: deviceID, Request: &r, Outcome: &o})
}

// Action is a notification button. The service worker posts {"token"} to
// the payload's Answer URL.
type Action struct {
	Action string `json:"action"` // "approve" or "deny"
	Title  string `json:"title"`
	Token  string `json:"token"`
}

// Payload is the JSON the service worker receives. It is encrypted for the
// browser (RFC 8291), so the push service cannot read it.
type Payload struct {
	V       int      `json:"v"`
	Kind    string   `json:"kind"`
	Tag     string   `json:"tag"`
	Title   string   `json:"title"`
	Body    string   `json:"body"`
	Device  string   `json:"device,omitempty"` // the dashboard's computer id, to open its page
	Open    string   `json:"open"`             // "computer", "computers" or "notifications"
	Actions []Action `json:"actions,omitempty"`
	// Answer is where the buttons post, and Done the titles the service
	// worker shows after a tap: by the request's new state ("approved",
	// "denied"), or "used" (already answered), "expired", "failed".
	Answer string            `json:"answer,omitempty"`
	Done   map[string]string `json:"done,omitempty"`
	Silent bool              `json:"silent,omitempty"`
	Sticky bool              `json:"sticky,omitempty"` // stays until the guardian acts
}

// Stats counts one delivery.
type Stats struct{ Sent, Skipped, Failed, Gone int }

// Deliver sends e to every subscription of every guardian it concerns,
// now. Notify queues it instead.
func (s *Service) Deliver(ctx context.Context, e Event) (Stats, error) {
	var st Stats
	if !s.Enabled() {
		return st, ErrUnavailable
	}
	var users []int64
	if e.Kind == KindTest {
		users = []int64{e.OnlyFor}
	} else {
		if e.Name == "" || e.GroupID == 0 {
			d, err := s.Store.OSDevice(ctx, e.DeviceID)
			if err != nil {
				return st, fmt.Errorf("device: %w", err)
			}
			e.Name, e.GroupID = d.Nickname, d.GroupID
		}
		var err error
		if users, err = s.Store.GroupMemberIDs(ctx, e.GroupID); err != nil {
			return st, err
		}
	}
	reqKind := ""
	if e.Request != nil {
		reqKind = e.Request.Kind
	}
	pref := prefOf(e.Kind, reqKind)
	now := s.Now()
	for _, uid := range users {
		p, err := s.Store.NotifyPrefs(ctx, uid)
		if err != nil {
			return st, err
		}
		if pref != "" && slices.Contains(p.Off, pref) {
			st.Skipped++
			continue
		}
		quiet := InQuiet(p, now.In(s.Location))
		if quiet && quietDropped[e.Kind] {
			st.Skipped++
			continue
		}
		subs, err := s.Store.PushSubscriptions(ctx, uid)
		if err != nil {
			return st, err
		}
		if len(subs) == 0 {
			continue
		}
		var b Buttons
		if e.Kind == KindRequest && e.Request != nil && now.Before(e.Request.ExpiresAt) {
			b = e.Request.Buttons[uid]
		}
		for _, sub := range subs {
			pl := build(e, sub.Lang, b)
			pl.Silent = pl.Silent || quiet
			body, _ := json.Marshal(pl)
			err := s.Sender.Send(ctx, Message{
				Endpoint: sub.Endpoint,
				Keys:     Keys{P256dh: sub.P256dh, Auth: sub.Auth},
				Payload:  body,
				TTL:      ttlOf(e, now),
				Urgency:  urgencyOf(e.Kind),
				Topic:    topic(pl.Tag),
			})
			switch {
			case errors.Is(err, ErrGone):
				st.Gone++
				if err := s.Store.DropPushSubscription(ctx, sub.Endpoint); err != nil {
					s.Log.Error("notify: drop subscription", "err", err)
				}
			case err != nil:
				st.Failed++
				s.Log.Warn("notify: push failed", "kind", e.Kind, "err", err)
			default:
				st.Sent++
				_ = s.Store.TouchPushSubscription(ctx, sub.ID, now)
			}
		}
	}
	return st, nil
}

// InQuiet reports whether local time t is inside the guardian's quiet
// hours. A range whose end is at or before its start runs past midnight.
func InQuiet(p store.NotifyPrefs, t time.Time) bool {
	if p.QuietStart < 0 || p.QuietEnd < 0 || p.QuietStart == p.QuietEnd {
		return false
	}
	m := t.Hour()*60 + t.Minute()
	if p.QuietStart < p.QuietEnd {
		return m >= p.QuietStart && m < p.QuietEnd
	}
	return m >= p.QuietStart || m < p.QuietEnd
}

func urgencyOf(kind string) string {
	switch kind {
	case KindRequest, KindSafety, KindTimeOver, KindTimeWarning:
		return UrgencyHigh
	}
	return UrgencyNormal
}

func ttlOf(e Event, now time.Time) time.Duration {
	switch e.Kind {
	case KindRequest:
		if e.Request != nil {
			return max(e.Request.ExpiresAt.Sub(now), 0)
		}
		return 10 * time.Minute
	case KindTimeWarning:
		return 5 * time.Minute
	case KindTimeOver, KindAnswered:
		return time.Hour
	}
	return 24 * time.Hour
}

// topic makes an RFC 8030 Topic (at most 32 URL-safe characters), so a
// newer message replaces an undelivered older one with the same tag.
func topic(tag string) string {
	sum := sha256.Sum256([]byte(tag))
	return base64.RawURLEncoding.EncodeToString(sum[:24])
}

func tagOf(e Event) string {
	switch e.Kind {
	case KindRequest, KindAnswered:
		return "req-" + e.Request.ID
	case KindTimeWarning, KindTimeOver:
		return "time-" + e.DeviceID
	case KindTest:
		return "test"
	}
	return e.Kind + "-" + e.DeviceID
}

// build makes the notification for one guardian in lang.
func build(e Event, lang string, b Buttons) Payload {
	if lang != "hi" {
		lang = "en"
	}
	v := map[string]string{"name": e.Name}
	p := Payload{V: 1, Kind: e.Kind, Tag: tagOf(e), Device: e.DeviceID, Open: "computer"}
	key := ""
	switch e.Kind {
	case KindTimeWarning:
		key = "time_warning"
	case KindTimeOver:
		key = "time_over"
	case KindLinked:
		key = "linked"
	case KindUnlinked:
		key, p.Open, p.Device = "unlinked", "computers", ""
	case KindSafety:
		key = "safety"
	case KindWeekly:
		key = "weekly"
	case KindUpdate:
		key = "update"
	case KindClock:
		key = "clock"
	case KindTest:
		key, p.Open, p.Device = "test", "notifications", ""
	case KindRequest:
		r := e.Request
		key = r.Kind
		if _, ok := texts["en"][key+".t"]; !ok {
			key = "request"
		}
		v["minutes"] = strconv.Itoa(r.Minutes)
		p.Title, p.Body = text(lang, key+".t", v), text(lang, key+".b", v)
		if r.Kind == RequestAppInstall {
			if validApp(r.App) {
				p.Body = text(lang, "app_install.b", map[string]string{"app": r.App})
			} else {
				p.Body = text(lang, "app_install.b0", nil)
			}
		}
		p.Sticky = true
		if b.Approve != "" && b.Deny != "" {
			mv := map[string]string{"name": e.Name, "minutes": strconv.Itoa(r.Minutes)}
			yes := text(lang, "act.yes", nil)
			if r.Minutes > 0 {
				yes = text(lang, "act.approve", mv)
			}
			p.Actions = []Action{{Action: "approve", Title: yes, Token: b.Approve}, {Action: "deny", Title: text(lang, "act.deny", nil), Token: b.Deny}}
			p.Answer = DefaultAnswerURL
			if sameOriginPath(r.AnswerURL) {
				p.Answer = r.AnswerURL
			}
			approved, _ := AnsweredText(lang, e.Name, Outcome{State: "approved", Minutes: r.Minutes})
			denied, _ := AnsweredText(lang, e.Name, Outcome{State: "denied"})
			expired, _ := AnsweredText(lang, e.Name, Outcome{State: "expired"})
			p.Done = map[string]string{"approved": approved, "denied": denied, "expired": expired,
				"used": text(lang, "answered.already", mv), "failed": text(lang, "answered.failed", nil)}
		}
		return p
	case KindAnswered:
		p.Title, p.Body = AnsweredText(lang, e.Name, *e.Outcome)
		p.Silent = true
		return p
	}
	p.Title, p.Body = text(lang, key+".t", v), text(lang, key+".b", v)
	return p
}

// AnsweredText is the title and body for an answered request.
func AnsweredText(lang, name string, o Outcome) (string, string) {
	v := map[string]string{"name": name, "minutes": strconv.Itoa(o.Minutes)}
	switch {
	case o.State == "approved" && o.Minutes > 0 && o.Minutes <= 24*60:
		return text(lang, "answered.approved", v), text(lang, "answered.b", nil)
	case o.State == "approved":
		return text(lang, "answered.yes", v), text(lang, "answered.b", nil)
	case o.State == "denied":
		return text(lang, "answered.denied", v), text(lang, "answered.b", nil)
	case o.State == "cancelled":
		return text(lang, "answered.cancelled", v), ""
	}
	return text(lang, "answered.expired", v), ""
}

var appIDRe = regexp.MustCompile(`^[\p{L}\p{N}][\p{L}\p{N} ._+-]{0,79}$`)

// validApp accepts an app's catalog name or id, never anything that looks
// like an address.
func validApp(s string) bool {
	return appIDRe.MatchString(s) && !strings.Contains(s, "://") && !strings.HasPrefix(strings.ToLower(s), "www.")
}

// sameOriginPath accepts "/api/..." paths only (no scheme, host or "//").
func sameOriginPath(p string) bool {
	return strings.HasPrefix(p, "/api/") && !strings.ContainsAny(p, "\\?#") && !strings.Contains(p, "//") && len(p) <= 128
}

// --- the weekly summary ---

// WeeklyAt is when the weekly summary goes out: Sunday at 18:00 local time.
const (
	weeklyDay  = time.Sunday
	weeklyHour = 18
)

func (s *Service) weeklyLoop(ctx context.Context) {
	t := time.NewTicker(10 * time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if _, err := s.Weekly(ctx); err != nil && ctx.Err() == nil {
				s.Log.Error("notify: weekly summary", "err", err)
			}
		}
	}
}

// Weekly queues the weekly summary for each computer seen in the last
// week, once per week, from Sunday 18:00. It returns how many it queued.
func (s *Service) Weekly(ctx context.Context) (int, error) {
	now := s.Now().In(s.Location)
	if now.Weekday() != weeklyDay || now.Hour() < weeklyHour || !s.Enabled() {
		return 0, nil
	}
	y, w := now.ISOWeek()
	key := fmt.Sprintf("weekly:%d-W%02d", y, w)
	devs, err := s.Store.ListOSDevices(ctx, 0)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, d := range devs {
		if d.LastSeenAt.IsZero() || now.Sub(d.LastSeenAt) > 7*24*time.Hour {
			continue
		}
		fresh, err := s.Store.ClaimNotifyOnce(ctx, d.ID, key, now)
		if err != nil {
			return n, err
		}
		if fresh {
			s.Notify(Event{Kind: KindWeekly, DeviceID: d.ID, Name: d.Nickname, GroupID: d.GroupID})
			n++
		}
	}
	return n, nil
}
