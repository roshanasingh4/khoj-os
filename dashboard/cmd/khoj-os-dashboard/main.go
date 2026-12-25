// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Command khoj-os-dashboard runs the Khoj OS device-policy extension on its
// own, for CI tests and demos. In production these endpoints and pages are
// part of the self-hosted Khoj dashboard (khoj-server); see MERGING.md.
//
//	khoj-os-dashboard -listen 127.0.0.1:8080 -db demo.db -demo demo.json
//
// With -demo, it creates an admin account (KHOJ_DEMO_EMAIL and
// KHOJ_DEMO_PASSWORD), a family with one linked computer, two weeks of
// computer time and a waiting QR claim, and writes their addresses to the
// given JSON file.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/roshanasingh4/khoj-os/dashboard/internal/api"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/auth"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/notify"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/policy"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/server"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/store"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/store/sqlite"
)

var version = "dev"

func main() {
	cfg := server.Config{SecureCookies: "auto"}
	flag.StringVar(&cfg.Listen, "listen", "127.0.0.1:8080", "address to listen on")
	flag.StringVar(&cfg.BaseURL, "base-url", "", "public URL of the dashboard, for QR links (default: from the request)")
	flag.StringVar(&cfg.TrustedProxies, "trusted-proxies", "", "comma-separated reverse proxy addresses or CIDRs")
	flag.StringVar(&cfg.SecureCookies, "secure-cookies", "auto", "auto, true or false")
	db := flag.String("db", "khoj-os-dashboard.db", "SQLite database file")
	demo := flag.String("demo", "", "create demo data and write its addresses to this JSON file")
	genVAPID := flag.Bool("gen-vapid", false, "print a new Web Push (VAPID) key pair and exit")
	flag.Parse()
	if *genVAPID {
		v, err := notify.GenerateVAPID("")
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("KHOJ_VAPID_PRIVATE_KEY=%s\nKHOJ_VAPID_PUBLIC_KEY=%s\n", v.PrivateKey(), v.PublicKey())
		return
	}
	// Web Push: the private key is a deploy secret (MERGING.md, "Web Push").
	cfg.Push = notify.Config{
		VAPIDKey:  os.Getenv("KHOJ_VAPID_PRIVATE_KEY"),
		Subject:   os.Getenv("KHOJ_VAPID_SUBJECT"),
		Ephemeral: *demo != "",
	}
	if h := os.Getenv("KHOJ_PUSH_HOSTS"); h != "" {
		cfg.Push.ExtraHosts = strings.Split(h, ",")
	}

	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	st, err := sqlite.Open(ctx, *db)
	if err != nil {
		log.Error("open database", "err", err)
		os.Exit(1)
	}
	defer st.Close()
	if *demo != "" {
		if err := seedDemo(ctx, st, cfg, *demo); err != nil {
			log.Error("demo data", "err", err)
			os.Exit(1)
		}
	}
	if err := server.Run(ctx, cfg, st, log, version); err != nil {
		log.Error("server", "err", err)
		os.Exit(1)
	}
}

type demoOut struct {
	LinkURL     string `json:"link_url"`
	ComputerURL string `json:"computer_url"`
	ListURL     string `json:"list_url"`
	LoginURL    string `json:"login_url"`
	EmptyEmail  string `json:"empty_email"` // a guardian in no family, for the empty list
	ClaimToken  string `json:"claim_token"`
	DeviceID    string `json:"device_id"`    // the first computer, for the notification test
	DeviceToken string `json:"device_token"` // its device token (a throwaway demo database)
}

// seedDemo fills an empty database with made-up data for screenshots.
func seedDemo(ctx context.Context, st *sqlite.DB, cfg server.Config, out string) error {
	email, pw := os.Getenv("KHOJ_DEMO_EMAIL"), os.Getenv("KHOJ_DEMO_PASSWORD")
	if email == "" || pw == "" {
		return errors.New("set KHOJ_DEMO_EMAIL and KHOJ_DEMO_PASSWORD")
	}
	base := cfg.BaseURL
	if base == "" {
		base = "http://" + cfg.Listen
	}
	now := time.Now()
	hash, err := auth.HashPassword(pw)
	if err != nil {
		return err
	}
	uid, err := st.CreateUser(ctx, email, hash, store.RoleAdmin, now)
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}
	gid, err := st.CreateGroup(ctx, "Home", now)
	if err != nil {
		return err
	}
	if err := st.AddMember(ctx, gid, uid); err != nil {
		return err
	}

	// A computer linked through the QR flow, with rules a family might set.
	claim, link := auth.NewToken(), auth.NewToken()
	if err := st.CreateDeviceClaim(ctx, auth.HashToken(claim), auth.HashToken(link), "demo-machine-0001", "khoj-pc-7f3a", now, now.Add(api.ClaimTTL)); err != nil {
		return err
	}
	if err := st.ApproveDeviceClaim(ctx, auth.HashToken(link), gid, "Asha", email, now, now.Add(api.ClaimCollectTTL)); err != nil {
		return err
	}
	devToken := auth.NewToken()
	d, err := st.CollectDeviceClaim(ctx, auth.HashToken(claim), auth.HashToken(devToken), auth.NewUUID(), policy.Default().JSON(), now)
	if err != nil {
		return err
	}
	limit := 120
	p := policy.Default()
	p.RunHours = policy.FromDays(map[string][2]int{
		"mon": {420, 1230}, "tue": {420, 1230}, "wed": {420, 1230}, "thu": {420, 1230}, "fri": {420, 1230},
		"sat": {540, 1260},
	})
	p.DailyLimitMinutes = &limit
	p.BlockedSites = []string{"*.instagram.com", "*.example-games.com"}
	wikiLimit, codingLimit := 45, 60
	p.AppRules = map[string]policy.AppRule{
		"khoj-wiki":   {DailyLimitMinutes: &wikiLimit},
		"khoj-coding": {DailyLimitMinutes: &codingLimit, RunHours: []policy.Range{{Days: slices.Clone(policy.Days), Start: "16:00", End: "20:00"}}},
	}
	if _, err := st.SaveDevicePolicy(ctx, d.ID, p.JSON(), 0, email, now); err != nil {
		return err
	}
	if err := st.TouchOSDevice(ctx, d.ID, now.Add(-3*time.Minute)); err != nil {
		return err
	}
	minutes := []int{74, 131, 96, 118, 0, 152, 88, 105, 64, 120, 99, 140, 83, 110}
	var days []store.UsageDay
	for i, m := range minutes {
		if i == 4 {
			continue // a day the computer was not used
		}
		days = append(days, store.UsageDay{Date: now.AddDate(0, 0, -i).Format(time.DateOnly), Minutes: m})
	}
	// Maths practice on three days this week (totals only).
	for i, p := range map[int]store.Practice{0: {Minutes: 18, SkillsMastered: 1}, 1: {Minutes: 22, SkillsMastered: 2}, 3: {Minutes: 15}} {
		days[i].Practice = &p
	}
	// The reading coach on four days (sessions, minutes and words only).
	for i, r := range map[int]store.Reading{0: {Sessions: 2, Minutes: 12, Words: 340}, 1: {Sessions: 1, Minutes: 8, Words: 210},
		2: {Sessions: 3, Minutes: 15, Words: 460}, 5: {Sessions: 1, Minutes: 6, Words: 150}} {
		days[i].Reading = &r
	}
	// Yesterday the student asked for help once (a count, nothing else).
	if len(days) > 1 {
		days[1].SafetyAlerts = 1
	}
	// The computer's clock was changed once today (a count, never the time).
	days[0].ClockChanges = 1
	if err := st.ReplaceUsage(ctx, d.ID, days, now); err != nil {
		return err
	}
	// Minutes per app over the last week (whole minutes per app id only).
	perApp := map[string][]int{
		"khoj-books":   {32, 41, 25, 38, 0, 44, 30},
		"khoj-wiki":    {48, 22, 35, 40, 0, 18, 27},
		"khoj-coding":  {12, 35, 20, 25, 0, 52, 15},
		"khoj-tutor":   {9, 14, 6, 11, 0, 16, 8},
		"khoj-browser": {6, 19, 10, 4, 0, 22, 8},
	}
	appDays := map[string][]store.AppUsage{}
	for app, ms := range perApp {
		for i, m := range ms {
			if m == 0 {
				continue
			}
			date := now.AddDate(0, 0, -i).Format(time.DateOnly)
			appDays[date] = append(appDays[date], store.AppUsage{Date: date, App: app, Minutes: m})
		}
	}
	if err := st.ReplaceAppUsage(ctx, d.ID, appDays); err != nil {
		return err
	}
	// Two children share this computer, each with their own sign-in: their
	// minutes per day, with the names typed on the computer.
	kids := []struct {
		id, name string
		mins     []int
	}{
		{"asha", "Asha", []int{62, 80, 55, 71, 0, 90, 48}},
		{"kabir", "Kabir", []int{35, 51, 41, 47, 0, 62, 40}},
	}
	var dates []string
	var profileDays []store.ProfileUsage
	for i := range 7 {
		dates = append(dates, now.AddDate(0, 0, -i).Format(time.DateOnly))
	}
	for _, k := range kids {
		for i, m := range k.mins {
			if m == 0 {
				continue
			}
			pd := store.ProfileUsage{Date: dates[i], ProfileID: k.id, Name: k.name, Kind: "student", Minutes: m}
			if k.id == "asha" && i < 3 || k.id == "kabir" && i == 5 {
				pd.Reading = &store.Reading{Sessions: 1, Minutes: 10, Words: 250}
			}
			profileDays = append(profileDays, pd)
		}
	}
	if err := st.ReplaceProfileUsage(ctx, d.ID, dates, profileDays); err != nil {
		return err
	}
	// What the computer last said about itself: internet paused.
	if err := st.SaveRemoteState(ctx, d.ID, store.RemoteState{InternetPaused: true, At: now.Add(-3 * time.Minute)}); err != nil {
		return err
	}
	// Its OS update: a new version downloaded, waiting for a restart.
	if err := st.SaveUpdateStatus(ctx, d.ID, store.UpdateStatus{Channel: "stable", Version: "2026.12.20.41", State: "staged",
		StagedVersion: "2026.12.24.57", UpdatedAt: now.Add(-2 * time.Hour), ReceivedAt: now.Add(-2 * time.Hour),
		CheckedAt: now.Add(-2*time.Hour - 5*time.Minute)}); err != nil {
		return err
	}
	// The child forgot the PIN and asked for a new one.
	asked := now.Add(-20 * time.Minute)
	if err := st.SavePinReset(ctx, d.ID, asked.UTC().Format(time.RFC3339), asked); err != nil {
		return err
	}

	// A second linked computer, in exam mode, last seen two days ago.
	claim3, link3 := auth.NewToken(), auth.NewToken()
	if err := st.CreateDeviceClaim(ctx, auth.HashToken(claim3), auth.HashToken(link3), "demo-machine-0003", "khoj-pc-9c04", now, now.Add(api.ClaimTTL)); err != nil {
		return err
	}
	if err := st.ApproveDeviceClaim(ctx, auth.HashToken(link3), gid, "Ravi", email, now, now.Add(api.ClaimCollectTTL)); err != nil {
		return err
	}
	d3, err := st.CollectDeviceClaim(ctx, auth.HashToken(claim3), auth.HashToken(auth.NewToken()), auth.NewUUID(), policy.Default().JSON(), now)
	if err != nil {
		return err
	}
	p3 := policy.Default()
	p3.ExamMode = true
	p3.ExamSites = []string{"exam.example.org"}
	if _, err := st.SaveDevicePolicy(ctx, d3.ID, p3.JSON(), 0, email, now); err != nil {
		return err
	}
	if err := st.TouchOSDevice(ctx, d3.ID, now.Add(-50*time.Hour)); err != nil {
		return err
	}
	if err := st.SaveUpdateStatus(ctx, d3.ID, store.UpdateStatus{Channel: "stable", Version: "2026.12.20.41", State: "idle",
		UpdatedAt: now.Add(-50 * time.Hour), ReceivedAt: now.Add(-50 * time.Hour)}); err != nil {
		return err
	}

	// A guardian who is in no family yet: their list is empty.
	emptyEmail := "new-guardian@example.com"
	if _, err := st.CreateUser(ctx, emptyEmail, hash, store.RoleViewer, now); err != nil {
		return fmt.Errorf("create user: %w", err)
	}

	// A third computer showing its QR code right now.
	claim2, link2 := auth.NewToken(), auth.NewToken()
	if err := st.CreateDeviceClaim(ctx, auth.HashToken(claim2), auth.HashToken(link2), "demo-machine-0002", "khoj-pc-21bd", now, now.Add(time.Hour)); err != nil {
		return err
	}
	b, err := json.MarshalIndent(demoOut{
		LinkURL:     base + "/link?c=" + link2,
		ComputerURL: base + "/computers/" + d.ID,
		ListURL:     base + "/computers",
		LoginURL:    base + "/login",
		EmptyEmail:  emptyEmail,
		ClaimToken:  claim2,
		DeviceID:    d.ID,
		DeviceToken: devToken,
	}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(out, append(b, '\n'), 0o600)
}
