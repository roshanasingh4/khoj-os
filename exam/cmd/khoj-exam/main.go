// Command khoj-exam is Khoj OS's school lab exam mode.
//
//	khoj-exam server [flags]   the exam server, on the teacher's PC or the hub (LAN, port 8761)
//	khoj-exam agent [flags]    the agent on each lab PC (exam page on 127.0.0.1:8760, lockdown)
//	khoj-exam useradd -state DIR -role admin|invigilator NAME   (password on stdin)
//	khoj-exam unlock           end the lockdown on this lab PC now (root; logged)
//	khoj-exam fingerprint      print this lab PC's key fingerprint
package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/roshanasingh4/khoj-os/exam/internal/agent"
	"github.com/roshanasingh4/khoj-os/exam/internal/lockdown"
	"github.com/roshanasingh4/khoj-os/exam/internal/server"
	"github.com/roshanasingh4/khoj-os/exam/internal/sign"
)

var version = "0.1.0"

const (
	shareDir  = "/usr/share/khoj-os/exam"
	sharedCSS = "/usr/share/khoj-os/www/shared"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	if len(os.Args) < 2 {
		usage()
	}
	var err error
	switch os.Args[1] {
	case "server":
		err = runServer(log, os.Args[2:])
	case "agent":
		err = runAgent(log, os.Args[2:])
	case "useradd":
		err = useradd(log, os.Args[2:])
	case "unlock":
		err = unlock(os.Args[2:])
	case "fingerprint":
		err = fingerprint(os.Args[2:])
	case "version":
		fmt.Println(version)
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "khoj-exam:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: khoj-exam server|agent|useradd|unlock|fingerprint|version [flags]")
	os.Exit(2)
}

func signalContext() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
}

func runServer(log *slog.Logger, args []string) error {
	fs := flag.NewFlagSet("server", flag.ExitOnError)
	listen := fs.String("listen", ":8761", "address to listen on (the lab network)")
	state := fs.String("state", "/var/lib/khoj-exam-server", "state folder")
	www := fs.String("www", shareDir, "pages (admin/ and student/)")
	shared := fs.String("shared", sharedCSS, "the Khoj OS design system")
	adminFrom := fs.String("admin-from", "127.0.0.0/8,::1/128", "addresses that may open the console (comma-separated prefixes)")
	_ = fs.Parse(args)
	var nets []netip.Prefix
	for _, p := range strings.Split(*adminFrom, ",") {
		if p = strings.TrimSpace(p); p == "" {
			continue
		}
		n, err := netip.ParsePrefix(p)
		if err != nil {
			return fmt.Errorf("-admin-from %q: %v", p, err)
		}
		nets = append(nets, n)
	}
	s, err := server.New(server.Options{State: *state, WWW: *www, Shared: *shared, AdminFrom: nets, Log: log})
	if err != nil {
		return err
	}
	ctx, cancel := signalContext()
	defer cancel()
	go func() {
		t := time.NewTicker(time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				s.Tick()
			}
		}
	}()
	srv := &http.Server{Addr: *listen, Handler: s.Handler(), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 60 * time.Second,
		WriteTimeout: 120 * time.Second, IdleTimeout: 120 * time.Second, MaxHeaderBytes: 64 << 10}
	go func() {
		<-ctx.Done()
		sctx, c := context.WithTimeout(context.Background(), 5*time.Second)
		defer c()
		_ = srv.Shutdown(sctx)
	}()
	log.Info("khoj-exam server", "version", version, "listen", *listen, "state", *state)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// config reads KEY=value lines; later files win.
func config(files ...string) map[string]string {
	out := map[string]string{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(b), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			if k, v, ok := strings.Cut(line, "="); ok {
				out[strings.TrimSpace(k)] = strings.Trim(strings.TrimSpace(v), `"'`)
			}
		}
	}
	return out
}

// deviceID is stable for the PC: from /etc/machine-id, which the OS makes
// once.
func deviceID() string {
	b, err := os.ReadFile("/etc/machine-id")
	if err != nil || len(strings.TrimSpace(string(b))) < 8 {
		h, _ := os.Hostname()
		b = []byte(h)
	}
	sum := sha256.Sum256([]byte("khoj-exam:" + strings.TrimSpace(string(b))))
	return "pc-" + hex.EncodeToString(sum[:6])
}

func runAgent(log *slog.Logger, args []string) error {
	fs := flag.NewFlagSet("agent", flag.ExitOnError)
	cfg := config("/usr/lib/khoj-os/exam/exam.conf", "/etc/khoj/exam.conf")
	serverURL := fs.String("server", cfg["SERVER"], "the exam server, e.g. http://10.42.0.1:8761 (SERVER= in /etc/khoj/exam.conf)")
	listen := fs.String("listen", "127.0.0.1:8760", "the exam page")
	state := fs.String("state", "/var/lib/khoj-exam", "state folder (device key, saved answers)")
	runDir := fs.String("run", "/run/khoj-exam", "runtime folder")
	www := fs.String("www", shareDir, "pages")
	shared := fs.String("shared", sharedCSS, "the Khoj OS design system")
	dev := fs.String("device", "", "device id (default: from /etc/machine-id)")
	student := fs.String("student-user", "student", "the kiosk user whose traffic is locked down")
	nft := fs.String("nft", "/usr/sbin/nft", "nft binary (empty: no firewall)")
	sysfs := fs.String("sysfs", "/sys", "sysfs")
	udevDir := fs.String("udev-dir", "/run/udev/rules.d", "runtime udev rules")
	modDir := fs.String("modprobe-dir", "/run/modprobe.d", "runtime modprobe rules")
	udevadm := fs.String("udevadm", "/usr/bin/udevadm", "udevadm (empty: skip)")
	systemctl := fs.String("systemctl", "/usr/bin/systemctl", "systemctl (empty: don't restart the kiosk)")
	policyd := fs.String("policyd-socket", "/run/khoj/policyd.sock", "khoj-policyd's admin socket (empty: skip)")
	noLock := fs.Bool("no-lockdown", false, "don't lock the PC down (development only)")
	_ = fs.Parse(args)

	host, _ := os.Hostname()
	id := *dev
	if id == "" {
		id = deviceID()
	}
	var lock *lockdown.Lockdown
	if !*noLock {
		uid := -1
		if u, err := user.Lookup(*student); err == nil {
			uid, _ = strconv.Atoi(u.Uid)
		} else if n, err := strconv.Atoi(*student); err == nil {
			uid = n
		}
		if uid < 1 {
			return fmt.Errorf("-student-user %q: no such user", *student)
		}
		exists := func(p string) string {
			if p == "" {
				return ""
			}
			if _, err := os.Stat(p); err != nil {
				log.Warn("not found, skipped", "path", p)
				return ""
			}
			return p
		}
		lock = lockdown.New(lockdown.Options{Nft: exists(*nft), Sysfs: *sysfs, RunDir: *runDir, UdevDir: *udevDir, ModprobeDir: *modDir,
			Udevadm: exists(*udevadm), Systemctl: exists(*systemctl), PolicydSock: *policyd, StudentUID: uid, Log: log})
	}
	a, err := agent.New(agent.Options{Server: *serverURL, State: *state, WWW: *www, Shared: *shared, RunDir: *runDir, DeviceID: id,
		Host: host, Version: version, Lock: lock, Log: log})
	if err != nil {
		return err
	}
	ctx, cancel := signalContext()
	defer cancel()
	ln, err := net.Listen("tcp", *listen)
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: a.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 30 * time.Second}
	go func() {
		<-ctx.Done()
		sctx, c := context.WithTimeout(context.Background(), 3*time.Second)
		defer c()
		_ = srv.Shutdown(sctx)
	}()
	go a.Run(ctx)
	log.Info("khoj-exam agent", "version", version, "device", id, "host", host, "server", *serverURL, "key", a.Fingerprint())
	if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func useradd(log *slog.Logger, args []string) error {
	fs := flag.NewFlagSet("useradd", flag.ExitOnError)
	state := fs.String("state", "/var/lib/khoj-exam-server", "server state folder")
	role := fs.String("role", server.RoleAdmin, "admin or invigilator")
	_ = fs.Parse(args)
	if fs.NArg() != 1 {
		return errors.New("usage: khoj-exam useradd [-state DIR] [-role admin|invigilator] NAME  (password on stdin)")
	}
	pw, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	s, err := server.New(server.Options{State: *state, Log: log})
	if err != nil {
		return err
	}
	return s.AddUser(fs.Arg(0), *role, strings.TrimRight(pw, "\r\n"))
}

func unlock(args []string) error {
	fs := flag.NewFlagSet("unlock", flag.ExitOnError)
	runDir := fs.String("run", "/run/khoj-exam", "runtime folder")
	_ = fs.Parse(args)
	if os.Geteuid() != 0 {
		return errors.New("run as root")
	}
	if err := os.MkdirAll(*runDir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(*runDir, "force-unlock"), []byte(time.Now().UTC().Format(time.RFC3339)+"\n"), 0o600)
}

func fingerprint(args []string) error {
	fs := flag.NewFlagSet("fingerprint", flag.ExitOnError)
	state := fs.String("state", "/var/lib/khoj-exam", "agent state folder")
	_ = fs.Parse(args)
	k, err := sign.LoadOrCreate(filepath.Join(*state, "device.key"))
	if err != nil {
		return err
	}
	fmt.Println(sign.Fingerprint(sign.PublicKey(k)))
	return nil
}
