// khoj-installer puts Khoj OS from the live USB stick onto a PC's disk. It serves the installer screens to the
// kiosk browser on http://127.0.0.1:8746/ and runs the install (internal/job) on the one disk the person chose.
// It runs only in the live session (kernel argument khoj.live), as root. See installer/README.md.
package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/installer/internal/disk"
	"github.com/roshanasingh4/khoj-os/installer/internal/job"
)

//go:embed www
var wwwFS embed.FS

var version = "dev"

// testPubKey is the base64 ed25519 public key that signs unattended-test answer files. Empty in release builds
// (set only by installer.yml's USB build, whose private key is destroyed after signing its two answers).
var testPubKey = ""

func main() {
	listen := flag.String("listen", "127.0.0.1:8746", "address for the installer screens (loopback only)")
	shared := flag.String("shared", "/usr/share/khoj-os/www/shared", "the design system (web/www/shared)")
	wwwDir := flag.String("www", "", "serve the screens from this folder instead of the built-in copy")
	dryRun := flag.Bool("dry-run", false, "never write anything: say what would be done, and pretend to copy")
	lsblkJSON := flag.String("lsblk-json", "", "read the disk list from this lsblk --json file (tests)")
	bootSrc := flag.String("boot-source", "", "extra devices the system runs from, comma-separated (tests)")
	srcRepo := flag.String("source-repo", "/sysroot/ostree/repo", "the live stick's OSTree repo")
	target := flag.String("target", "/run/khoj-installer/target", "where the new root is mounted while installing")
	espScript := flag.String("esp-script", "/usr/lib/khoj-os/installer/install-esp.sh", "the Secure Boot ESP script (skipped if missing)")
	blScript := flag.String("bootloader-script", "/usr/lib/khoj-os/installer/install-bootloader.sh", "the image's GRUB script")
	minBytes := flag.Int64("min-bytes", 15_000_000_000, "smallest disk offered (a \"16 GB\" disk is about 15.6e9 bytes)")
	cmdlineFile := flag.String("cmdline", "/proc/cmdline", "the kernel command line")
	console := flag.String("console", "/dev/ttyS0", "where test markers go (only with khoj.installer.test)")
	failAt := flag.String("dry-run-fail-at", "", "dry run only: pretend this step fails (prepare, partition, format, copy, deploy, bootloader)")
	langFile := flag.String("lang-file", "", "where to remember the language (default: on the stick's EFI partition; none in a dry run)")
	testFlag := flag.String("test", "", "dry run only: walk the screens unattended, SERIAL[:en|hi|mr|bn|ta|te|gu|kn]")
	answerFile := flag.String("answer-file", "/sysroot/khoj-installer-answer.json", "signed answer file for an unattended test")
	flag.Parse()

	cmdline := ""
	if b, err := os.ReadFile(*cmdlineFile); err == nil {
		cmdline = strings.TrimSpace(string(b))
	}
	var con io.Writer = os.Stdout
	if !*dryRun {
		if f, err := os.OpenFile(*console, os.O_WRONLY|os.O_APPEND, 0); err == nil {
			con = f
		}
	}
	say := func(format string, a ...any) { fmt.Fprintf(con, "khoj-installer: "+format+"\n", a...) }

	// Security review N1: the installer runs only from its own stick. Its units exist only in the stick's
	// deployment /etc (never in the OSTree commit), and the binary checks again that /sysroot is the khoj-live
	// partition, so no kernel argument can turn an installed computer into an installer.
	if !*dryRun {
		if err := checkLiveStick(); err != nil {
			say("refusing to run: %v", err)
			log.Fatalf("refusing to run: %v", err)
		}
		say("running from the live stick")
	}

	// The unattended test: only in a dry run (-test), or with a signed, unexpired answer file on the stick and
	// khoj.installer.test on the command line. Release builds have no test key, so they never accept one.
	var test *testConfig
	switch {
	case *dryRun:
		test = parseTest(*testFlag)
	case hasArg(cmdline, "khoj.installer.test"):
		t, err := readAnswer(*answerFile, testPubKey, time.Now())
		if err != nil {
			say("unattended test refused: %v", err)
		} else {
			test = t
			say("unattended test accepted for disk serial %s", t.Serial)
		}
	}
	if test == nil {
		con = nil // markers only in a test
	}

	boot := bootSources(cmdline, *bootSrc)
	log.Printf("khoj-installer %s: boot sources %v, dry run %v", version, boot, *dryRun)
	list := func(ctx context.Context) ([]disk.Disk, error) {
		var data []byte
		var err error
		if *lsblkJSON != "" {
			data, err = os.ReadFile(*lsblkJSON)
		} else {
			data, err = disk.Lsblk(ctx)
		}
		if err != nil {
			return nil, err
		}
		nodes, err := disk.Parse(data)
		if err != nil {
			return nil, err
		}
		return disk.Evaluate(nodes, disk.Env{BootSources: boot, MinBytes: *minBytes}), nil
	}
	efivars := "/sys/firmware/efi/efivars"
	firmware := "uefi"
	if _, err := os.Stat("/sys/firmware/efi"); err != nil {
		firmware, efivars = "bios", ""
	}
	j := job.New(job.Config{
		DryRun: *dryRun, SourceRepo: *srcRepo, Target: *target, BootloaderScript: *blScript, ESPScript: *espScript, Cmdline: cmdline,
		EFIVars: efivars, Console: con, ListDisks: list, DryRunFailAt: *failAt,
	})

	var www fs.FS
	if *wwwDir != "" {
		www = os.DirFS(*wwwDir)
	} else {
		www, _ = fs.Sub(wwwFS, "www")
	}
	lf := *langFile
	if lf == "" && !*dryRun {
		lf = stickLangFile("/boot/efi")
	}
	s := &server{lang: newLangStore(lf), job: j, list: list, www: www, shared: *shared, dryRun: *dryRun, test: test, firmware: firmware,
		minBytes: *minBytes, power: power}
	if test != nil {
		// The disk list, once, for the CI log: the stick must be refused.
		if ds, err := list(context.Background()); err == nil {
			for _, d := range ds {
				r := d.Refused
				if r == "" {
					r = "ok"
				}
				j.Marker("disk %s serial=%s %s", d.Path, d.Serial, r)
			}
		}
	}

	if h, _, _ := net.SplitHostPort(*listen); h != "127.0.0.1" && h != "localhost" && h != "::1" {
		log.Fatalf("refusing to listen on %s: loopback only", *listen)
	}
	ln, err := net.Listen("tcp", *listen)
	if err != nil {
		log.Fatal(err)
	}
	notifyReady()
	srv := &http.Server{Handler: s.routes(), ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(srv.Serve(ln))
}

// testConfig is the unattended test the CI asks for on the kernel command line: the serial number of the only
// disk the test may choose, and the language to walk the screens in.
type testConfig struct {
	Serial string `json:"serial"`
	Lang   string `json:"lang"`
}

// langCodes are the eight languages (docs/i18n.md), in the shared order.
var langCodes = []string{"en", "hi", "mr", "bn", "ta", "te", "gu", "kn"}

// testLang keeps one of the eight codes, else English.
func testLang(l string) string {
	for _, c := range langCodes {
		if l == c {
			return l
		}
	}
	return "en"
}

func parseTest(v string) *testConfig {
	if v == "" {
		return nil
	}
	serial, lang, _ := strings.Cut(v, ":")
	lang = testLang(lang)
	if serial == "" {
		return nil
	}
	return &testConfig{Serial: serial, Lang: lang}
}

func argValue(cmdline, key string) string {
	for _, a := range strings.Fields(cmdline) {
		if k, v, ok := strings.Cut(a, "="); ok && k == key {
			return v
		}
	}
	return ""
}

// bootSources are the devices the running system came from: the sources of /sysroot and / (with OSTree's bind
// paths stripped), and the kernel's root=.
func bootSources(cmdline, extra string) []string {
	var out []string
	add := func(p string) {
		p = strings.TrimSpace(p)
		if i := strings.IndexByte(p, '['); i > 0 {
			p = p[:i]
		}
		if !strings.HasPrefix(p, "/dev/") {
			return
		}
		if r, err := filepath.EvalSymlinks(p); err == nil {
			p = r
		}
		out = append(out, p)
	}
	for _, m := range []string{"/sysroot", "/"} {
		if b, err := exec.Command("findmnt", "-n", "-o", "SOURCE", m).Output(); err == nil {
			add(string(b))
		}
	}
	if r := argValue(cmdline, "root"); r != "" {
		switch {
		case strings.HasPrefix(r, "UUID="):
			add("/dev/disk/by-uuid/" + strings.TrimPrefix(r, "UUID="))
		case strings.HasPrefix(r, "LABEL="):
			add("/dev/disk/by-label/" + strings.TrimPrefix(r, "LABEL="))
		case strings.HasPrefix(r, "PARTUUID="):
			add("/dev/disk/by-partuuid/" + strings.TrimPrefix(r, "PARTUUID="))
		default:
			add(r)
		}
	}
	for _, e := range strings.Split(extra, ",") {
		add(e)
	}
	return out
}

// notifyReady tells systemd (Type=notify) that the screens are being served, so the kiosk opens them only then.
func notifyReady() {
	sock := os.Getenv("NOTIFY_SOCKET")
	if sock == "" {
		return
	}
	if strings.HasPrefix(sock, "@") {
		sock = "\x00" + sock[1:]
	}
	c, err := net.DialUnix("unixgram", nil, &net.UnixAddr{Name: sock, Net: "unixgram"})
	if err != nil {
		log.Printf("sd_notify: %v", err)
		return
	}
	defer c.Close()
	_, _ = c.Write([]byte("READY=1"))
}

func power(action string) error {
	out, err := exec.Command("systemctl", "--no-block", action).CombinedOutput()
	if err != nil {
		return fmt.Errorf("systemctl %s: %v: %s", action, err, out)
	}
	return nil
}
