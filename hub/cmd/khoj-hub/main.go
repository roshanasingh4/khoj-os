// khoj-hub runs Khoj OS hub mode.
//
//	khoj-hub proxy   the LAN-facing server phones use (khoj-hub.service)
//	khoj-hub ctl     the teacher view and the hub switch, on 127.0.0.1:8736 (khoj-hub-ctl.service)
//	khoj-hub apps    a teacher's Khoj Apps folder for the lab computers, on the school LAN at :8765/apps/
//	                 (khoj-hub-apps.service)
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/roshanasingh4/khoj-os/hub/internal/apps"
	"github.com/roshanasingh4/khoj-os/hub/internal/ctl"
	"github.com/roshanasingh4/khoj-os/hub/internal/proxy"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: khoj-hub proxy|ctl|apps [flags]")
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	switch os.Args[1] {
	case "proxy":
		runProxy(ctx, os.Args[2:])
	case "ctl":
		runCtl(ctx, os.Args[2:])
	case "apps":
		runApps(ctx, os.Args[2:])
	default:
		fmt.Fprintln(os.Stderr, "usage: khoj-hub proxy|ctl|apps [flags]")
		os.Exit(2)
	}
}

func httpServe(ctx context.Context, ln net.Listener, h http.Handler, writeTimeout time.Duration) {
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second,
		WriteTimeout: writeTimeout, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10}
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(sctx)
	}()
	if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func runProxy(ctx context.Context, args []string) {
	fs := flag.NewFlagSet("proxy", flag.ExitOnError)
	listen := fs.String("listen", "", "address phones connect to, e.g. 10.42.0.1:80 (default: $ADDR:80 from -env)")
	envFile := fs.String("env", "/run/khoj-hub/hub.env", "hub.env written by khoj-hub-net")
	host := fs.String("hostname", "khoj.lan", "the hub's name on the classroom network")
	extra := fs.String("hosts", "", "other names or addresses for the hub, comma-separated (the hub's IP address is added)")
	phone := fs.String("phone", "/usr/share/khoj-os/hub/phone", "phone pages")
	shared := fs.String("shared", "/usr/share/khoj-os/www/shared", "the Khoj OS design system")
	booksUI := fs.String("books-ui", "/usr/share/khoj-os/www/books", "khoj-web's books UI scripts")
	booksData := fs.String("books", "/usr/share/khoj-os/books", "book data")
	tutor := fs.String("tutor", "http://127.0.0.1:8733", "khoj-tutor")
	wiki := fs.String("wiki", "http://127.0.0.1:8737", "the hub's kiwix-serve, rooted at /wiki")
	coding := fs.String("coding", "http://127.0.0.1:8735", "khoj-coding")
	hubTime := fs.String("time", "http://127.0.0.1:8736", "khoj-hub-ctl, which signs the hub time served at /time/v1 (\"\" for none)")
	classroom := fs.String("classroom", "http://127.0.0.1:8744", "khoj-classroom-teacher's phone pages, proxied under /classroom/ (\"\" for none)")
	maxConns := fs.Int("max-conns", 1024, "open connections, all phones together")
	perClient := fs.Int("conns-per-phone", 24, "open connections per phone")
	_ = fs.Parse(args)

	hosts := strings.Split(*extra, ",")
	addr := *listen
	if env, err := readEnv(*envFile); err == nil && env["ADDR"] != "" {
		hosts = append(hosts, env["ADDR"])
		if addr == "" {
			addr = net.JoinHostPort(env["ADDR"], "80")
		}
	}
	if addr == "" {
		log.Fatal("no -listen address and no ADDR in " + *envFile)
	}
	if h, _, err := net.SplitHostPort(addr); err == nil && h != "" {
		hosts = append(hosts, h)
	}
	if h, _, err := net.SplitHostPort(addr); err == nil && (h == "" || h == "0.0.0.0" || h == "::") {
		log.Fatal("refusing to listen on every address: give the hub network's own address")
	}
	srv, err := proxy.New(proxy.Config{Hostname: *host, Extra: hosts, PhoneDir: *phone, SharedDir: *shared,
		BooksUI: *booksUI, BooksData: *booksData, Tutor: *tutor, Wiki: *wiki, Coding: *coding,
		Classroom: *classroom, HubTime: *hubTime})
	if err != nil {
		log.Fatal(err)
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	go func() {
		t := time.NewTicker(time.Minute)
		defer t.Stop()
		n := 0
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				srv.Sweep()
				if n++; n%10 == 0 {
					proxy.Logf("hub: %s", srv.Stats()) // counts only
				}
			}
		}
	}()
	log.Printf("khoj-hub proxy on http://%s/ (http://%s/)", addr, *host)
	// No write timeout: tutor answers stream for as long as the model writes.
	httpServe(ctx, proxy.LimitListener(ln, *maxConns, *perClient), srv, 0)
}

// runApps shares the export-usb folder read-only with the lab computers (docs/contracts.md, "Khoj Apps").
func runApps(ctx context.Context, args []string) {
	fs := flag.NewFlagSet("apps", flag.ExitOnError)
	listen := fs.String("listen", ":8765", "address on the school LAN (the hub firewall keeps it closed to phones)")
	dirs := fs.String("dir", "/var/lib/khoj-hub/apps", "folders made with khoj-store export-usb, comma-separated")
	mounts := fs.String("mounts", "/run/media/*/*,/media/*/*,/media/*,/mnt/*", "mounted USB sticks to look in after -dir")
	phones := fs.String("phones", "10.42.0.0/24", "the phone network(s), always refused, comma-separated")
	envFile := fs.String("env", "/run/khoj-hub/hub.env", "hub.env written by khoj-hub-net (its ADDR's /24 is refused too)")
	_ = fs.Parse(args)
	var cfg apps.Config
	for _, d := range strings.Split(*dirs, ",") {
		if d = strings.TrimSpace(d); d != "" {
			cfg.Dirs = append(cfg.Dirs, d)
		}
	}
	for _, m := range strings.Split(*mounts, ",") {
		if m = strings.TrimSpace(m); m != "" {
			cfg.Mounts = append(cfg.Mounts, m)
		}
	}
	for _, p := range strings.Split(*phones, ",") {
		if p = strings.TrimSpace(p); p != "" {
			pfx, err := netip.ParsePrefix(p)
			if err != nil {
				log.Fatalf("-phones: %v", err)
			}
			cfg.Phones = append(cfg.Phones, pfx)
		}
	}
	if env, err := readEnv(*envFile); err == nil {
		if a, err := netip.ParseAddr(env["ADDR"]); err == nil {
			if pfx, err := a.Prefix(24); err == nil && a.Is4() {
				cfg.Phones = append(cfg.Phones, pfx)
			}
		}
	}
	ln, err := net.Listen("tcp", *listen)
	if err != nil {
		log.Fatal(err)
	}
	srv := apps.New(cfg)
	log.Printf("khoj-hub apps on %s/apps/ (folder now: %q)", *listen, srv.Folder())
	httpServe(ctx, ln, srv, 10*time.Minute)
}

func runCtl(ctx context.Context, args []string) {
	fs := flag.NewFlagSet("ctl", flag.ExitOnError)
	var c ctl.Config
	fs.StringVar(&c.Listen, "listen", "127.0.0.1:8736", "teacher view address (loopback only)")
	fs.StringVar(&c.Policyd, "policyd", "http://127.0.0.1:8731", "khoj-policyd")
	fs.StringVar(&c.Web, "web", "http://127.0.0.1:8730", "khoj-web (system bar API)")
	fs.StringVar(&c.WWW, "www", "/usr/share/khoj-os/hub/teacher", "teacher view files")
	fs.StringVar(&c.Shared, "shared", "/usr/share/khoj-os/www/shared", "the Khoj OS design system")
	fs.StringVar(&c.StateDir, "state", "/var/lib/khoj-hub-ctl", "state folder")
	fs.StringVar(&c.RunDir, "run", "/run/khoj-hub", "khoj-hub-net's runtime folder")
	fs.StringVar(&c.Systemctl, "systemctl", "systemctl", "systemctl to start and stop the hub")
	fs.StringVar(&c.Unit, "unit", "khoj-hub.service", "the hub unit")
	fs.StringVar(&c.Hostname, "hostname", "khoj.lan", "the hub's name on the classroom network")
	fs.StringVar(&c.ARP, "arp", "/proc/net/arp", "the kernel's ARP table (only the number of entries is used)")
	fs.DurationVar(&c.Every, "every", 10*time.Second, "how often to check the policy")
	idleExit := fs.Duration("idle-exit", 10*time.Minute,
		"with socket activation, exit after this long without a request while the hub is off and nothing needs it (0: never)")
	_ = fs.Parse(args)
	if err := ctl.CheckListen(c.Listen); err != nil {
		log.Fatal(err)
	}
	srv, err := ctl.New(c)
	if err != nil {
		log.Fatal(err)
	}
	// khoj-hub-ctl.socket's socket, or -listen. khoj-policyd starts the service while the policy has the hub on, and
	// khoj-hub-ctl.path at boot while the teacher's switch is on; it exits when idle only while ctl.MayExit.
	ln, activated, err := listen(c.Listen)
	if err != nil {
		log.Fatal(err)
	}
	if err := ctl.CheckListen(ln.Addr().String()); err != nil {
		log.Fatal(err)
	}
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	go srv.Run(runCtx)
	idleBusy = func() bool { return !srv.MayExit(runCtx) }
	hs := &http.Server{Handler: srv, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10}
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = hs.Shutdown(sctx)
	}()
	log.Printf("khoj-hub teacher view on http://%s/ (socket activated: %v)", ln.Addr(), activated)
	if err := serve(hs, ln, activated, *idleExit); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func readEnv(p string) (map[string]string, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	m := map[string]string{}
	for _, line := range strings.Split(string(b), "\n") {
		if k, v, ok := strings.Cut(strings.TrimSpace(line), "="); ok {
			m[k] = strings.Trim(v, `"'`)
		}
	}
	return m, nil
}
