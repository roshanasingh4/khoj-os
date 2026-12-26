// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package daemon is khoj-policyd: the v1 HTTP API of docs/contracts.md,
// linking with a dashboard, policy polling, usage totals and enforcement.
package daemon

import (
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/clock"
	"github.com/roshanasingh4/khoj-os/policyd/internal/dashboard"
	"github.com/roshanasingh4/khoj-os/policyd/internal/enforce"
	"github.com/roshanasingh4/khoj-os/policyd/internal/pin"
	"github.com/roshanasingh4/khoj-os/policyd/internal/policy"
	"github.com/roshanasingh4/khoj-os/policyd/internal/school"
	"github.com/roshanasingh4/khoj-os/policyd/internal/state"
	"github.com/roshanasingh4/khoj-os/policyd/internal/volume"
)

// Defaults for Config.
const (
	DefaultTick           = 15 * time.Second
	DefaultPollInterval   = 5 * time.Minute
	DefaultReportInterval = time.Hour
	DefaultGrace          = 5 * time.Minute
	DefaultClaimPoll      = 3 * time.Second
	MaxClaimTime          = 30 * time.Minute
	MaxReportDays         = 31
	MaxExtraMinutesPerDay = 240
	MinExtendMinutes      = 1
	MaxExtendMinutes      = 240
	DefaultClockCheck     = time.Minute
	DefaultHubCheck       = 10 * time.Minute
)

// Config configures a Daemon. Zero durations take the defaults.
type Config struct {
	StateDir  string
	Location  *time.Location
	Enforcer  enforce.Enforcer
	Dashboard *dashboard.Client
	School    *school.Client
	Log       *slog.Logger
	// Now is the wall clock for tests that set no Clock.
	Now func() time.Time
	// Clock reads the clocks (default: clock.Derived from Now).
	Clock clock.Source
	// Timedate is systemd-timedated (NTP status, setting the clock). Nil:
	// no NTP status, and the guardian cannot set the clock.
	Timedate clock.Timedate
	// Hub is the school hub's signed time, or nil.
	Hub *clock.Hub

	// PreseedFiles are where lab imaging leaves a signed school enrolment
	// file (glob patterns). A computer with one enrols itself at start.
	PreseedFiles []string
	// USBFiles are where a signed enrolment file on a USB stick is looked
	// for (glob patterns).
	USBFiles []string
	// TrustedKeys are school public keys carried in the image (glob
	// patterns), trusted without a fingerprint check.
	TrustedKeys []string
	// Discover finds school hubs on the LAN (mDNS); nil finds none.
	Discover func(ctx context.Context) ([]school.Hub, error)

	Tick           time.Duration
	PollInterval   time.Duration
	ReportInterval time.Duration
	Grace          time.Duration
	ClaimPoll      time.Duration
	ClockCheck     time.Duration
	HubCheck       time.Duration
	// Mixer sets the sound volume in the student's session (/v1/volume).
	// Nil: /v1/volume answers 404, so khoj-web uses its own mixer.
	Mixer volume.Mixer
}

// ReasonStateError is the blocked_reason while the state file is
// unreadable.
const ReasonStateError = "state_error"

// Link flow states for GET /v1/link/status.
const (
	LinkIdle    = "idle"
	LinkWaiting = "waiting"
	LinkLinked  = "linked"
	LinkExpired = "expired"
	LinkError   = "error"
)

// Daemon is khoj-policyd.
type Daemon struct {
	cfg      Config
	store    state.Store
	deviceID string

	mu    sync.Mutex
	st    *state.State
	token string

	// readOnly: the state file is not ours to write (newer schema or
	// unreadable). broken: it is unreadable, so the device stays blocked
	// until root repairs or removes it.
	readOnly bool
	broken   bool

	// The QR link flow in progress.
	linkGen    int
	linkState  string
	linkCancel context.CancelFunc

	loc atomic.Pointer[time.Location]

	// The boot clock at the last tick, for counting usage.
	lastBoot     time.Duration
	lastBootID   string
	blockedSince time.Time
	poweredOff   bool
	savedMinute  int64
	savedFloor   time.Time

	// The clock: a wall clock jump waiting for clockLoop to check NTP, and
	// the guardian setting the clock.
	jumpAt       time.Time
	settingClock bool
	checkClock   chan struct{}
	hubAsked     bool
	lastHub      time.Duration

	applyMu sync.Mutex
	pinMu   sync.Mutex
	eraseMu sync.Mutex // one flushErases at a time

	// School computers (modes.go).
	enrolment     *state.Enrolment
	schoolToken   string
	adminPINUntil time.Time
	pair          *pairFlow
	pairGen       int
	pairCancel    context.CancelFunc
	lab           *labSession
	endSession    bool
	studentLocks  map[string]*pin.Lockout
	cardLock      pin.Lockout

	// hubs are the school hubs the last discovery found.
	hubs []school.Hub

	kick chan struct{}
	// restate ends the waiting command poll, so the dashboard hears at
	// once of a change made on the computer (a warned lock taking
	// effect, the PIN unlocking it).
	restate chan struct{}
	pollNow chan struct{}

	// Dashboard commands and the app in front (commands.go, apps.go).
	rc remoteControl
	fg foreground
	// lockTimer wakes the loop when a lock sent with a warning is due.
	lockTimer *time.Timer

	safety    safetyRuntime
	usage     usageRuntime
	prules    profileRules
	storeApps storeScan
	exam      examRuntime
	// lastUpdateCheck is when "Update now" last ran (boot clock).
	lastUpdateCheck time.Duration
	// updReport: the update report last sent to each dashboard.
	updReport updateReportRuntime
}

// New loads the state and returns a Daemon. A state file that could not be
// read is logged and replaced with a new state.
func New(cfg Config) (*Daemon, error) {
	if cfg.Location == nil {
		cfg.Location = time.Local
	}
	if cfg.Log == nil {
		cfg.Log = slog.Default()
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Clock == nil {
		cfg.Clock = clock.Derived{Now: cfg.Now}
	}
	if cfg.Dashboard == nil {
		cfg.Dashboard = dashboard.New("")
	}
	if cfg.School == nil {
		cfg.School = school.New("")
	}
	if cfg.Enforcer == nil {
		return nil, errors.New("daemon: no enforcer")
	}
	setDefault(&cfg.Tick, DefaultTick)
	setDefault(&cfg.PollInterval, DefaultPollInterval)
	setDefault(&cfg.ReportInterval, DefaultReportInterval)
	setDefault(&cfg.Grace, DefaultGrace)
	setDefault(&cfg.ClaimPoll, DefaultClaimPoll)
	setDefault(&cfg.ClockCheck, DefaultClockCheck)
	setDefault(&cfg.HubCheck, DefaultHubCheck)

	store := state.Store{Dir: cfg.StateDir}
	id, err := store.DeviceID()
	if err != nil {
		return nil, err
	}
	st, err := store.Load()
	readOnly, broken := false, false
	switch {
	case err == nil:
	case errors.Is(err, state.ErrNewerSchema):
		cfg.Log.Warn("state file is from a newer version; using it read-only", "err", err)
		readOnly = true
	case errors.Is(err, state.ErrUnreadable):
		cfg.Log.Error("state file unreadable; the computer stays blocked until root repairs or removes "+
			filepath.Join(cfg.StateDir, state.StateFile), "err", err)
		st = state.New()
		st.Onboarded = true
		readOnly, broken = true, true
	default:
		return nil, err
	}
	token, err := store.Token()
	if err != nil {
		return nil, err
	}
	if st.Linked && token == "" {
		cfg.Log.Warn("linked but no device token; treating as unlinked")
		st.Linked = false
	}
	// A school computer stays one: its enrolment file outlives a factory
	// reset or a removed state file, and a signed enrolment file left by
	// lab imaging enrols a new computer by itself.
	enr, err := store.Enrolment()
	if err != nil {
		cfg.Log.Error("school enrolment file unreadable; the computer stays blocked", "err", err)
		readOnly, broken = true, true
		st.Onboarded = true
	}
	if enr == nil && !broken && !school.IsSchool(st.Ownership) {
		if f, ferr := school.FindSigned(cfg.PreseedFiles, "", cfg.Now()); f != nil {
			enr = enrolmentFromFile(f, "")
			if err := store.SaveEnrolment(enr); err != nil {
				return nil, err
			}
			cfg.Log.Info("enrolling from the lab imaging enrolment file", "school", f.SchoolURL)
		} else if ferr != nil {
			cfg.Log.Warn("lab imaging enrolment file refused", "err", ferr)
		}
	}
	if enr != nil {
		restoreSchool(st, enr)
	} else if school.IsSchool(st.Ownership) {
		cfg.Log.Warn("school computer without its enrolment file; staying school-managed on the last configuration")
	}
	d := &Daemon{
		cfg:       cfg,
		store:     store,
		deviceID:  id,
		st:        st,
		token:     token,
		linkState: LinkIdle,
		readOnly:  readOnly,
		broken:    broken,
		kick:      make(chan struct{}, 1),
		restate:   make(chan struct{}, 1),
		pollNow:   make(chan struct{}, 1),

		checkClock:   make(chan struct{}, 1),
		enrolment:    enr,
		studentLocks: map[string]*pin.Lockout{},
	}
	if enr != nil {
		d.schoolToken = enr.DeviceToken
	}
	d.loc.Store(cfg.Location)
	if cfg.Dashboard.OnTime == nil {
		cfg.Dashboard.OnTime = func(t time.Time) { d.trustTime(clock.SourceDashboard, t) }
	}
	d.mu.Lock()
	d.nowLocked()
	d.mu.Unlock()
	if !readOnly {
		if err := store.Save(st); err != nil {
			return nil, err
		}
	}
	return d, nil
}

func setDefault(d *time.Duration, v time.Duration) {
	if *d <= 0 {
		*d = v
	}
}

func signal(c chan struct{}) {
	select {
	case c <- struct{}{}:
	default:
	}
}

// saveLocked writes the state; d.mu must be held.
func (d *Daemon) saveLocked() error {
	if d.readOnly {
		return nil
	}
	// Release and factory reset start from a new state, which clears it.
	if d.st.School != nil {
		d.st.AdminPINHash = d.st.School.AdminPINHash
	}
	if err := d.store.Save(d.st); err != nil {
		d.cfg.Log.Error("saving state", "err", err)
		return err
	}
	return nil
}

// Run ticks the enforcement loop and polls the dashboard until ctx ends.
func (d *Daemon) Run(ctx context.Context) error {
	d.Tick(ctx)
	go d.pollLoop(ctx)
	go d.clockLoop(ctx)
	go d.commandLoop(ctx)
	d.mu.Lock()
	d.armLockLocked()
	d.mu.Unlock()
	t := time.NewTicker(d.cfg.Tick)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			d.mu.Lock()
			d.saveLocked()
			d.mu.Unlock()
			return nil
		case <-t.C:
		case <-d.kick:
		}
		d.Tick(ctx)
	}
}

// statusLocked evaluates the policy that applies now (effectiveLocked).
// Before onboarding the computer is always allowed, so setup can finish.
func (d *Daemon) statusLocked(now time.Time) policy.Status {
	return d.effectiveLocked(now).Status
}

// Tick counts usage, applies the policy and powers off after the grace
// period. It is called every Config.Tick and after every change.
func (d *Daemon) Tick(ctx context.Context) {
	active := d.cfg.Enforcer.SessionActive(ctx)
	prof := readActiveProfile()
	prof.rules = d.prules.rulesFor(ctx, prof.id, time.Now())
	d.storeApps.refresh(time.Now())

	d.mu.Lock()
	d.usage.profile = prof
	now, r := d.readLocked()
	if d.lockDueLocked(now) {
		d.cfg.Log.Info("locked after the warning")
		d.saveLocked()
		signal(d.restate)
	}
	// Usage is counted on the boot clock, so changing the wall clock
	// neither adds nor removes used time.
	// Both sessions count (the kiosk and the desktop), for the computer and
	// for the student profile at it; the picker and the Parent corner do not.
	if eff := d.effectiveLocked(now); active && prof.counts() && d.lastBootID == r.BootID && eff.Status.Allowed {
		step := r.Boot - d.lastBoot
		if step > 0 && step <= 2*d.cfg.Tick+time.Second {
			today := policy.DateKey(now, d.loc.Load())
			d.st.UsageSeconds[today] += int64(step / time.Second)
			d.addProfileSecondsLocked(today, int64(step/time.Second))
			d.addAppSecondsLocked(now, int64(step/time.Second))
			if eff.Context == CtxHome && d.ownershipLocked() == school.Issued {
				if d.st.HomeUsageSeconds == nil {
					d.st.HomeUsageSeconds = map[string]int64{}
				}
				d.st.HomeUsageSeconds[today] += int64(step / time.Second)
			}
		}
	}
	d.lastBoot, d.lastBootID = r.Boot, r.BootID
	d.pruneUsageLocked(now)
	d.pruneAppUsageLocked(now)
	d.pruneProfileUsageLocked(now)
	d.expireRosterLocked(now)
	// The floor is saved at least every minute.
	if m := d.usedSecondsLocked(now) / 60; m != d.savedMinute || now.Sub(d.savedFloor) >= time.Minute || now.Before(d.savedFloor) {
		d.savedMinute = m
		d.savedFloor = now
		d.saveLocked()
	}

	eff := d.effectiveLocked(now)
	status := eff.Status
	blocked := !status.Allowed
	d.noteTimeOverLocked(now, status)
	signIn := eff.SignIn && !blocked
	browser := enforce.ChromiumPolicy(d.browserPolicyLocked(eff.Policy, now), blocked)
	if signIn {
		browser = enforce.SignInPolicy(browser)
	}
	desired := enforce.Desired{
		Browser:        browser,
		Blocked:        blocked,
		SignIn:         signIn,
		InstallLocked:  !eff.Policy.InstallAllowed,
		FamilyDNS:      eff.Policy.FamilyFilter,
		InternetPaused: d.st.InternetPaused && !d.broken && !eff.Exam,
		Lab:            d.labConfLocked(eff.Policy),
	}
	d.extraDesiredLocked(&desired)
	// The hub follows the policy in force (a lab's school policy, exam mode).
	desired.HubOff = eff.Policy.EffectiveHub() == policy.HubOff
	desired.HubOn = eff.Policy.EffectiveHub() == policy.HubOn
	endSession := d.endSession
	d.endSession = false
	desired.NoRestart = endSession
	closeApp := d.appToCloseLocked(now)
	powerOff := false
	// A guardian's lock keeps the lock screen up without powering off.
	if blocked && status.Reason != ReasonLocked {
		if d.blockedSince.IsZero() {
			d.blockedSince = now
			d.cfg.Log.Info("computer time is over", "reason", status.Reason, "grace", d.cfg.Grace)
		}
		if now.Sub(d.blockedSince) >= d.cfg.Grace && !d.poweredOff && !d.broken {
			d.poweredOff = true
			powerOff = true
		}
	} else {
		d.blockedSince = time.Time{}
		d.poweredOff = false
	}
	d.mu.Unlock()

	d.applyMu.Lock()
	err := d.cfg.Enforcer.Apply(ctx, desired)
	if endSession {
		// Sign-out: wipe the student's session, then start the kiosk on
		// the sign-in screen.
		if err := d.cfg.Enforcer.EndSession(ctx); err != nil {
			d.cfg.Log.Error("ending the lab session", "err", err)
		}
	}
	d.applyMu.Unlock()
	if err != nil {
		d.cfg.Log.Error("applying policy", "err", err)
	}
	if closeApp != "" {
		if err := d.cfg.Enforcer.CloseApp(ctx, closeApp); err != nil {
			d.cfg.Log.Error("closing app", "app", closeApp, "err", err)
		}
	}
	if powerOff {
		if err := d.cfg.Enforcer.PowerOff(ctx); err != nil {
			d.cfg.Log.Error("power off", "err", err)
			d.mu.Lock()
			d.poweredOff = false
			d.mu.Unlock()
		}
	}
}

func (d *Daemon) usedSecondsLocked(now time.Time) int64 {
	return d.usedTodayLocked(policy.DateKey(now, d.loc.Load()))
}

func (d *Daemon) pruneUsageLocked(now time.Time) {
	cut := policy.DateKey(now.AddDate(0, 0, -state.KeepDays), d.loc.Load())
	for k := range d.st.UsageSeconds {
		if k < cut {
			delete(d.st.UsageSeconds, k)
		}
	}
	for k := range d.st.ClockChanges {
		if k < cut {
			delete(d.st.ClockChanges, k)
		}
	}
}

func (d *Daemon) pollLoop(ctx context.Context) {
	t := time.NewTimer(5 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		case <-d.pollNow:
		}
		if err := d.Poll(ctx); err != nil {
			d.cfg.Log.Warn("dashboard poll", "err", err)
		}
		if !t.Stop() {
			select {
			case <-t.C:
			default:
			}
		}
		t.Reset(d.cfg.PollInterval)
	}
}

// Poll fetches the school's configuration on a school computer, and the
// parent's policy from a linked dashboard.
func (d *Daemon) Poll(ctx context.Context) error {
	d.flushErases(ctx)
	return errors.Join(d.pollSchool(ctx), d.pollDashboard(ctx), d.reportUpdates(ctx))
}

// pollDashboard fetches the policy from the linked dashboard (with its ETag)
// and sends usage totals when they are due. Without a link it does nothing.
func (d *Daemon) pollDashboard(ctx context.Context) error {
	d.mu.Lock()
	linked, base, token, etag := d.st.Linked, d.st.DashboardURL, d.token, d.st.PolicyETag
	d.mu.Unlock()
	if !linked || token == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	res, err := d.cfg.Dashboard.FetchPolicy(ctx, base, token, etag)
	if errors.Is(err, dashboard.ErrUnauthorized) {
		d.forgetLink(token, "dashboard revoked the device token")
		return err
	}
	if err != nil {
		return err
	}
	if !res.NotModified {
		d.mu.Lock()
		if d.token == token {
			d.st.Policy = res.Policy
			d.st.PolicyETag = res.ETag
			// The dashboard owns a linked computer: it may reset a PIN a
			// child set (docs/contracts.md, "PIN recovery").
			if res.GuardianPINHash != "" && res.GuardianPINHash != d.st.PINHash {
				d.st.PINHash = res.GuardianPINHash
				d.st.PINLockout.Succeed()
				d.cfg.Log.Info("guardian PIN reset from the dashboard")
			}
			d.st.PolicyFetchedAt = d.nowLocked()
			d.saveLocked()
			d.cfg.Log.Info("new policy from dashboard", "etag", res.ETag)
		}
		d.mu.Unlock()
		signal(d.kick)
	}
	return d.reportUsage(ctx, base, token)
}

// reportUsage sends today and every day since the last report, at most
// once per ReportInterval unless the date changed. Only minute totals per
// date are sent (khoj-browser ADR 0010).
func (d *Daemon) reportUsage(ctx context.Context, base, token string) error {
	d.mu.Lock()
	now := d.nowLocked()
	today := policy.DateKey(now, d.loc.Load())
	if d.st.LastReportDate == today && now.Sub(d.st.LastReportAt) < d.cfg.ReportInterval && !d.alertDueLocked(now) {
		d.mu.Unlock()
		return nil
	}
	days := d.usageDaysLocked(today)
	d.mu.Unlock()
	if len(days) == 0 {
		days = append(days, dashboard.UsageDay{Date: today, Minutes: 0})
	}
	sort.Slice(days, func(i, j int) bool { return days[i].Date < days[j].Date })
	if len(days) > MaxReportDays {
		days = days[len(days)-MaxReportDays:]
	}
	var profiles []dashboard.ProfileUsage
	d.mu.Lock()
	noProfiles, noDayReading, noProfileReading := d.usage.noProfiles, d.usage.noReading, d.usage.noProfileReading
	d.mu.Unlock()
	dates := map[string]bool{}
	for _, day := range days {
		dates[day.Date] = true
	}
	if !noProfiles {
		profiles = profilesUsage(ctx, days[0].Date, dates)
	}
	if !noDayReading || (!noProfiles && !noProfileReading) {
		if reading := readingUsage(ctx, days[0].Date, dates); reading != nil {
			addReading(days, profiles, reading, !noDayReading, !noProfileReading)
		}
	}
	err := d.sendUsage(ctx, base, token, days, profiles)
	if errors.Is(err, dashboard.ErrUnauthorized) {
		d.forgetLink(token, "dashboard revoked the device token")
		return err
	}
	if err != nil && !errors.Is(err, dashboard.ErrNotFound) {
		return err
	}
	// A dashboard without the usage endpoint (404) is not asked again
	// until the next interval.
	d.mu.Lock()
	if d.token == token {
		d.st.LastReportDate = today
		d.st.LastReportAt = now
		d.safety.alertPending = false
		d.saveLocked()
	}
	d.mu.Unlock()
	return nil
}

// forgetLink drops the link made with token, keeping the last policy.
func (d *Daemon) forgetLink(token, why string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.token != token {
		return
	}
	d.cfg.Log.Warn("unlinked", "why", why)
	d.noteLinkLostLocked()
	d.clearLinkLocked()
}

func (d *Daemon) clearLinkLocked() {
	if err := d.store.DeleteToken(); err != nil {
		d.cfg.Log.Error("deleting device token", "err", err)
	}
	d.token = ""
	d.st.Linked = false
	// Only the dashboard can resume the internet, so unlinking resumes it.
	// A lock stays: the guardian PIN on /blocked ends it.
	d.st.InternetPaused = false
	d.st.DashboardURL = ""
	d.st.DashboardDeviceID = ""
	d.st.ServerName = ""
	d.st.PolicyETag = ""
	d.st.LastReportDate = ""
	d.st.LastReportAt = time.Time{}
	d.linkState = LinkIdle
	d.saveLocked()
}

// queueEraseLocked remembers that the dashboard at base must be told to
// delete this computer's data (unlinking withdraws consent), and starts
// telling it. The request is kept in the state file until the dashboard
// answers, so it survives being offline and restarts.
func (d *Daemon) queueEraseLocked(base, token string) {
	if base == "" || token == "" {
		return
	}
	d.st.PendingErase = append(d.st.PendingErase, state.PendingErase{DashboardURL: base, Token: token})
	d.saveLocked()
	go d.flushErases(context.Background())
}

// eraseAt asks one dashboard to erase this computer; nil when it is done
// or nothing is left to ask (2xx, 401, or 404 on both endpoints).
func (d *Daemon) eraseAt(ctx context.Context, base, token string) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	err := d.cfg.Dashboard.EraseDevice(ctx, base, token)
	if errors.Is(err, dashboard.ErrNotFound) {
		err = d.cfg.Dashboard.Unenroll(ctx, base, token)
		if errors.Is(err, dashboard.ErrNotFound) {
			err = nil
		}
	}
	if errors.Is(err, dashboard.ErrUnauthorized) {
		err = nil
	}
	return err
}

// flushErases asks each pending dashboard to erase this computer:
// POST /api/devices/erase, or /api/v1/unenroll on a dashboard that does not
// have it. A 2xx, 401 (the dashboard no longer knows the token) or 404 ends
// the request; anything else is tried again on the next poll.
func (d *Daemon) flushErases(ctx context.Context) {
	if !d.eraseMu.TryLock() {
		return // another flush is running
	}
	defer d.eraseMu.Unlock()
	d.mu.Lock()
	pending := append([]state.PendingErase(nil), d.st.PendingErase...)
	d.mu.Unlock()
	for _, p := range pending {
		if err := d.eraseAt(ctx, p.DashboardURL, p.Token); err != nil {
			d.cfg.Log.Warn("dashboard erase", "err", err)
			continue
		}
		d.mu.Lock()
		kept := d.st.PendingErase[:0]
		for _, q := range d.st.PendingErase {
			if q != p {
				kept = append(kept, q)
			}
		}
		d.st.PendingErase = kept
		if len(kept) == 0 {
			d.st.PendingErase = nil
		}
		d.saveLocked()
		d.mu.Unlock()
	}
}

// completeLink stores a device token from either link flow.
func (d *Daemon) completeLink(base, token, dashDeviceID, serverName string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.store.SaveToken(token); err != nil {
		return err
	}
	d.token = token
	d.st.Linked = true
	d.st.DashboardURL = base
	d.st.DashboardDeviceID = dashDeviceID
	d.st.ServerName = serverName
	d.st.PolicyETag = ""
	d.st.LastReportDate = ""
	d.st.LastReportAt = time.Time{}
	d.linkState = LinkLinked
	if err := d.saveLocked(); err != nil {
		return err
	}
	d.cfg.Log.Info("linked to dashboard", "dashboard", base)
	signal(d.pollNow)
	signal(d.restate) // start the command poll now
	return nil
}

// cancelClaimLocked stops a QR flow in progress.
func (d *Daemon) cancelClaimLocked() {
	if d.linkCancel != nil {
		d.linkCancel()
		d.linkCancel = nil
	}
	d.linkGen++
}

// watchClaim polls the claim status until the parent approves the device,
// the claim expires or the flow is cancelled.
func (d *Daemon) watchClaim(ctx context.Context, gen int, base string, claim *dashboard.Claim, expires time.Time) {
	t := time.NewTicker(d.cfg.ClaimPoll)
	defer t.Stop()
	failures := 0
	finish := func(s string) {
		d.mu.Lock()
		if d.linkGen == gen {
			d.linkState = s
			d.linkCancel = nil
		}
		d.mu.Unlock()
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		if !d.now().Before(expires) {
			finish(LinkExpired)
			return
		}
		rctx, cancel := context.WithTimeout(ctx, 20*time.Second)
		cs, err := d.cfg.Dashboard.ClaimState(rctx, base, claim)
		cancel()
		if ctx.Err() != nil {
			return
		}
		if errors.Is(err, dashboard.ErrNotFound) {
			finish(LinkExpired)
			return
		}
		if err != nil {
			failures++
			d.cfg.Log.Warn("claim status", "err", err)
			if failures >= 20 {
				finish(LinkError)
				return
			}
			continue
		}
		failures = 0
		switch cs.State {
		case "waiting", "pending":
			continue
		case "linked", "approved":
			if cs.DeviceToken == "" {
				finish(LinkError)
				return
			}
			d.mu.Lock()
			current := d.linkGen == gen
			d.mu.Unlock()
			if !current {
				return
			}
			if err := d.completeLink(base, cs.DeviceToken, cs.DeviceID, ""); err != nil {
				d.cfg.Log.Error("saving link", "err", err)
				finish(LinkError)
			}
			return
		case "expired", "denied":
			finish(LinkExpired)
			return
		default:
			finish(LinkError)
			return
		}
	}
}
