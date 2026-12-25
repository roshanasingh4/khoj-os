// khoj-classroom-agent runs on each lab PC: it follows signed commands from the class it is paired with.
// See docs/contracts.md.
package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/roshanasingh4/khoj-os/classroom/internal/agent"
)

var version = "dev"

func main() {
	var c agent.Config
	flag.StringVar(&c.StateDir, "state", "/var/lib/khoj-classroom/agent", "state directory")
	flag.StringVar(&c.LocalAddr, "local-addr", "127.0.0.1:8742", "the kiosk's API (khoj-web proxies /api/classroom/ here)")
	flag.StringVar(&c.LANAddr, "lan-addr", ":8743", "address for signed commands from the teacher")
	flag.StringVar(&c.Policyd, "policyd", "http://127.0.0.1:8731", `khoj-policyd's HTTP API ("none" in CI)`)
	flag.StringVar(&c.TeacherDisplay, "teacher-display", "http://127.0.0.1:8745", "the teacher screen API, when this PC is the teacher PC")
	flag.StringVar(&c.Teacher, "teacher", "", "a fixed teacher host:port instead of mDNS")
	flag.StringVar(&c.DeviceName, "device-name", "", "this PC's name (default: policyd's device_name)")
	flag.StringVar(&c.WWW, "www", "", "serve the classroom pages at /classroom/ (khoj-web does this on the device)")
	flag.StringVar(&c.Shared, "shared", "", "serve the design system at /shared/ (khoj-web does this on the device)")
	flag.StringVar(&c.DevRoot, "dev-root", "", "CI only: stand-in kiosk pages served at /")
	flag.BoolVar(&c.Dev, "dev", false, "CI only: accept the kiosk API from other hosts")
	flag.BoolVar(&c.NoMDNS, "no-mdns", false, "do not look for classes by mDNS")
	idleExit := flag.Duration("idle-exit", 10*time.Minute, "with socket activation, exit after this long without a kiosk API request while this PC is in no class (0: never)")
	flag.Parse()
	log.SetFlags(0)
	log.Printf("khoj-classroom-agent %s", version)
	// khoj-classroom-agent.path starts the agent at boot while this file is there.
	c.PairedMarker = filepath.Join(c.StateDir, "paired")
	ln, activated, err := listen(c.LocalAddr)
	if err != nil {
		log.Fatal(err)
	}
	if activated {
		log.Printf("socket activated: the kiosk API is systemd's socket")
	}
	c.Local = ln
	c.ServeLocal = serveKiosk(activated, *idleExit)
	a, err := agent.New(c)
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := a.Run(ctx); err != nil {
		log.Fatal(err)
	}
}
