// khoj-feedback-receiver takes feedback reports from Khoj OS computers (and saved report files uploaded by schools
// and volunteers) and files each one as a GitHub issue, with labels. It also adds up the opt-in health counts and
// answers the release gate. Setup: beta/README.md.
//
//	POST /v1/feedback          a report (JSON, from a computer's Send feedback app)
//	GET  /upload, POST /upload a page for uploading saved report files from a USB stick (no JavaScript)
//	POST /v1/health            one computer's counts for one day (kept only as totals)
//	GET  /v1/health/summary    totals per channel and version, for release decisions
//	GET  /healthz
//
// It keeps no personal data: no IP address is written anywhere (rate limits use them in memory only), reports are
// scrubbed again before they become issues, and health reports are added to totals and thrown away.
//
// GitHub access, one of:
//   - a GitHub App installed on the feedback repository (Issues: write, Contents: write, Metadata: read):
//     -app-id, -app-installation-id and -app-key-file (the app's private key, PEM);
//   - a fine-grained personal access token for that one repository with the same permissions: -token-file.
//
// Secrets are read from files (systemd credentials, Docker or Kubernetes secrets), never from flags.
package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	cfg := Config{}
	flag.StringVar(&cfg.Addr, "addr", envOr("KHOJ_RECEIVER_ADDR", ":8080"), "listen address")
	flag.StringVar(&cfg.Repo, "repo", os.Getenv("KHOJ_FEEDBACK_REPO"), "owner/name of the feedback repository (private)")
	flag.StringVar(&cfg.API, "github-api", envOr("KHOJ_GITHUB_API", "https://api.github.com"), "GitHub API base URL")
	flag.StringVar(&cfg.TokenFile, "token-file", os.Getenv("KHOJ_GITHUB_TOKEN_FILE"), "file holding a fine-grained token")
	flag.StringVar(&cfg.AppID, "app-id", os.Getenv("KHOJ_GITHUB_APP_ID"), "GitHub App id")
	flag.StringVar(&cfg.AppInstallation, "app-installation-id", os.Getenv("KHOJ_GITHUB_APP_INSTALLATION_ID"), "GitHub App installation id")
	flag.StringVar(&cfg.AppKeyFile, "app-key-file", os.Getenv("KHOJ_GITHUB_APP_KEY_FILE"), "file holding the GitHub App's private key (PEM)")
	flag.StringVar(&cfg.StateDir, "state", envOr("KHOJ_RECEIVER_STATE", "/var/lib/khoj-feedback-receiver"), "state folder")
	flag.StringVar(&cfg.ShotBranch, "screenshot-branch", envOr("KHOJ_SCREENSHOT_BRANCH", "screenshots"), "branch screenshots are committed to")
	flag.BoolVar(&cfg.AllowPublic, "allow-public-repo", false, "allow a public repository (screenshots are then never filed)")
	flag.BoolVar(&cfg.TrustProxy, "trust-proxy", os.Getenv("KHOJ_TRUST_PROXY") == "1", "use X-Forwarded-For's last hop for rate limits (behind a proxy you run)")
	flag.IntVar(&cfg.MinReports, "min-reports", 5, "health totals from fewer reports than this are not shown")
	flag.IntVar(&cfg.IssuesPerDay, "issues-per-day", 300, "most issues filed in a day, in all")
	flag.Parse()

	r, err := New(cfg)
	if err != nil {
		log.Fatal(err)
	}
	hs := &http.Server{
		Addr:              cfg.Addr,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       2 * time.Minute,
		WriteTimeout:      3 * time.Minute,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
	log.Printf("khoj-feedback-receiver on %s, filing issues in %s", cfg.Addr, cfg.Repo)
	log.Fatal(hs.ListenAndServe())
}

func envOr(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}
