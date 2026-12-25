// khoj-beta is the Khoj OS beta programme's service on the computer, on 127.0.0.1:8756 (app id khoj-feedback).
//
// It serves:
//   - /feedback/: the Send feedback app. A student or guardian picks what went wrong, writes a few words, may add a
//     screenshot they have looked at, and sees exactly what will be sent: their words, the picture, and a system
//     report (version, hardware summary, failed services, recent journal errors) with names, addresses and ids
//     taken out. It is sent to the feedback receiver (beta/server/), or saved as a file for a USB stick.
//   - /updates/: Settings, Software updates: version, channel (stable, beta, canary), last check, Check now, and
//     switching channel with the guardian or school admin PIN.
//   - /api/feedback/v1/*, /api/updates/v1/*, /api/health/v1/*: the APIs for these pages (docs/contracts.md).
//   - read-only copies of policyd's state and khoj-web's system status for the system bar; /shared/ (the design system).
//
// Health counts (opt-in only, off by default): once a day, if a guardian or the school turned them on, it sends the
// counts for the day before: boots, good boots, first boots of a new version, rollbacks, and crashes per khoj-*
// service. No id, no address, no time of day.
//
// khoj-beta.socket holds the port and starts the service on the first request; it exits after -idle-exit without
// one (not while a prepared report waits for Send or health counts are being sent). khoj-beta-health.timer starts it
// about once an hour so the health counts still go out.
package main

import (
	"bufio"
	"flag"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	cfg := Config{}
	flag.StringVar(&cfg.Addr, "addr", "127.0.0.1:8756", "listen address (loopback only)")
	flag.StringVar(&cfg.Root, "root", "/usr/share/khoj-os/apps/beta", "app files")
	flag.StringVar(&cfg.Shared, "shared", "/usr/share/khoj-os/www/shared", "the OS design system (served at /shared/)")
	flag.StringVar(&cfg.Policyd, "policyd", "http://127.0.0.1:8731", "khoj-policyd")
	flag.StringVar(&cfg.Web, "web", "http://127.0.0.1:8730", "khoj-web, for the system bar and Wi-Fi names")
	flag.StringVar(&cfg.Profiles, "profiles", "http://127.0.0.1:8740", "khoj-profiles, for profile names to hide")
	flag.StringVar(&cfg.StatusFile, "update-status", "/run/khoj-update/status.json", "khoj-update's status")
	flag.StringVar(&cfg.BootLog, "boot-log", "/var/lib/khoj-update/boot-log", "khoj-update's boot events (for health counts)")
	flag.StringVar(&cfg.HWSummary, "hwreport", "/run/khoj/hwreport-summary.json", "the hwreport summary (hardware/)")
	flag.StringVar(&cfg.StateDir, "state", "/var/lib/khoj-beta", "state folder (health opt-in)")
	flag.StringVar(&cfg.MachineID, "machine-id", "/etc/machine-id", "machine id file (only to hide it)")
	flag.StringVar(&cfg.OSRelease, "os-release", "/usr/lib/os-release", "os-release (IMAGE_VERSION, when khoj-update has none)")
	conf := flag.String("conf", "/usr/lib/khoj-os/beta/beta.conf:/etc/khoj/beta.conf", "settings files, : separated")
	noHealthLoop := flag.Bool("no-health-loop", false, "do not send health counts in the background (tests)")
	idleExit := flag.Duration("idle-exit", 10*time.Minute, "with socket activation, exit after this long without a request (0: never)")
	flag.Parse()

	if !loopbackAddr(cfg.Addr) {
		log.Fatalf("refusing to listen on %s: loopback only", cfg.Addr)
	}
	for _, f := range strings.Split(*conf, ":") {
		readConf(f, &cfg)
	}
	srv, err := New(cfg)
	if err != nil {
		log.Fatal(err)
	}
	ln, activated, err := listen(cfg.Addr)
	if err != nil {
		log.Fatal(err)
	}
	if !*noHealthLoop {
		go srv.healthLoop(activated && *idleExit > 0)
	}
	idleBusy = srv.busy
	hs := &http.Server{
		Addr:              cfg.Addr,
		Handler:           srv,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      120 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
	log.Printf("khoj-beta on http://%s/ (sending feedback: %v, socket-activated: %v)", cfg.Addr, cfg.FeedbackURL != "", activated)
	if err := serve(hs, ln, activated, *idleExit); err != nil {
		log.Fatal(err)
	}
}

func loopbackAddr(a string) bool {
	return strings.HasPrefix(a, "127.0.0.1:") || strings.HasPrefix(a, "[::1]:") || strings.HasPrefix(a, "localhost:")
}

// readConf reads KEY=VALUE lines. Later files win. Unknown keys are ignored.
func readConf(path string, cfg *Config) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		switch strings.TrimSpace(k) {
		case "FEEDBACK_URL":
			cfg.FeedbackURL = strings.TrimSuffix(v, "/")
		case "HEALTH_URL":
			cfg.HealthURL = strings.TrimSuffix(v, "/")
		}
	}
}
