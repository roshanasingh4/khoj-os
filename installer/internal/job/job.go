// Package job installs Khoj OS onto one chosen disk: GPT (BIOS boot, EFI, khoj-root), file systems, an OSTree
// sysroot with the live stick's commit pulled and deployed, fstab, and GRUB for UEFI and BIOS (the image's own
// install-bootloader.sh) plus a UEFI boot entry. In dry-run mode it only says what it would do.
package job

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/roshanasingh4/khoj-os/installer/internal/disk"
	"github.com/roshanasingh4/khoj-os/installer/internal/gpt"
)

// Steps, in order, with the share of the progress bar each one takes.
var Steps = []struct {
	Name   string
	Weight float64
}{
	{"prepare", 2}, {"partition", 2}, {"format", 3}, {"copy", 77}, {"deploy", 8}, {"bootloader", 6}, {"finish", 2},
}

// Config is how the job finds things on the live system.
type Config struct {
	DryRun           bool
	SourceRepo       string // the live stick's OSTree repo, /sysroot/ostree/repo
	Target           string // where the new root is mounted while installing
	BootloaderScript string // the image's scripts/install-bootloader.sh, shipped in /usr/lib/khoj-os/installer
	ESPScript        string // secureboot/install-esp.sh, shipped there too ("" or missing: skipped)
	OS               string // OSTree stateroot ("khoj")
	Refspec          string // "" = the live deployment's own refspec
	Cmdline          string // the live kernel command line (/proc/cmdline)
	EFIVars          string // /sys/firmware/efi/efivars ("" or missing = BIOS boot)
	Console          io.Writer
	ListDisks        func(context.Context) ([]disk.Disk, error)
	DryRunCopy       time.Duration // how long the pretend copy takes
	DryRunFailAt     string        // dry run only: pretend this step fails (screenshots of the error screen)
}

// Status is what the UI polls.
type Status struct {
	State   string     `json:"state"` // idle, running, done, failed
	Step    string     `json:"step"`
	Percent float64    `json:"percent"`
	Copied  int64      `json:"copied"`
	Total   int64      `json:"total"`
	Disk    *disk.Disk `json:"disk"`
	Error   string     `json:"error,omitempty"`
	Boot    string     `json:"boot_entry,omitempty"` // UEFI boot entry: "added", "failed", "bios"
	DryRun  bool       `json:"dry_run"`
	Log     []string   `json:"log"`
}

// Job is the one install this live session may run.
type Job struct {
	cfg Config
	mu  sync.Mutex
	st  Status
}

var (
	ErrBusy     = errors.New("busy")
	ErrRefused  = errors.New("refused")
	ErrChanged  = errors.New("changed")
	ErrNotFound = errors.New("not_found")
)

func New(cfg Config) *Job {
	if cfg.OS == "" {
		cfg.OS = "khoj"
	}
	if cfg.DryRunCopy == 0 {
		cfg.DryRunCopy = 8 * time.Second
	}
	return &Job{cfg: cfg, st: Status{State: "idle", Log: []string{}, DryRun: cfg.DryRun}}
}

func (j *Job) Status() Status {
	j.mu.Lock()
	defer j.mu.Unlock()
	s := j.st
	s.Log = append([]string(nil), j.st.Log...)
	return s
}

func (j *Job) logf(format string, a ...any) {
	line := fmt.Sprintf(format, a...)
	fmt.Println("khoj-installer:", line)
	j.mu.Lock()
	j.st.Log = append(j.st.Log, line)
	if len(j.st.Log) > 60 {
		j.st.Log = j.st.Log[len(j.st.Log)-60:]
	}
	j.mu.Unlock()
}

// Marker writes a line to the test console (the serial port in the CI install test).
func (j *Job) Marker(format string, a ...any) {
	if j.cfg.Console != nil {
		fmt.Fprintf(j.cfg.Console, "khoj-installer: "+format+"\n", a...)
	}
}

func (j *Job) setStep(name string, within float64) {
	done := 0.0
	for _, s := range Steps {
		if s.Name == name {
			done += s.Weight * within
			break
		}
		done += s.Weight
	}
	j.mu.Lock()
	changed := j.st.Step != name
	j.st.Step, j.st.Percent = name, done
	j.mu.Unlock()
	if changed {
		j.logf("step %s", name)
		j.Marker("step %s", name)
	}
}

// Start checks the request against a fresh look at the disks and starts the install in the background. id is the
// fingerprint the UI got when it listed the disks: if anything about the disk or its partitions changed since, the
// request is refused.
func (j *Job) Start(path, id string) (disk.Disk, error) {
	j.mu.Lock()
	if j.st.State == "running" || j.st.State == "done" {
		j.mu.Unlock()
		return disk.Disk{}, ErrBusy
	}
	j.st = Status{State: "running", Step: "prepare", Log: []string{}, DryRun: j.cfg.DryRun}
	j.mu.Unlock()
	d, err := j.check(context.Background(), path, id)
	if err != nil {
		j.mu.Lock()
		j.st.State = "idle"
		j.mu.Unlock()
		return d, err
	}
	j.mu.Lock()
	j.st.Disk = &d
	j.mu.Unlock()
	go j.run(d)
	return d, nil
}

func (j *Job) check(ctx context.Context, path, id string) (disk.Disk, error) {
	disks, err := j.cfg.ListDisks(ctx)
	if err != nil {
		return disk.Disk{}, err
	}
	d, ok := disk.Find(disks, path)
	switch {
	case !ok:
		return d, ErrNotFound
	case d.ID != id:
		return d, ErrChanged
	case d.Refused != "":
		return d, fmt.Errorf("%w: %s", ErrRefused, d.Refused)
	}
	return d, nil
}

func (j *Job) fail(err error) {
	j.logf("FAILED: %v", err)
	j.Marker("install FAILED: %v", err)
	j.mu.Lock()
	j.st.State, j.st.Error = "failed", err.Error()
	j.mu.Unlock()
}

func (j *Job) run(d disk.Disk) {
	j.logf("installing onto %s (%s, %d bytes)%s", d.Path, strings.TrimSpace(d.Vendor+" "+d.Model), d.Size,
		map[bool]string{true: " [dry run]", false: ""}[j.cfg.DryRun])
	j.Marker("install starting on %s", d.Path)
	var err error
	if j.cfg.DryRun {
		err = j.dryRun(d)
	} else {
		err = j.install(d)
	}
	if err != nil {
		j.fail(err)
		return
	}
	j.setStep("finish", 1)
	j.mu.Lock()
	j.st.State, j.st.Percent = "done", 100
	j.mu.Unlock()
	j.logf("done")
	j.Marker("install done")
}

func (j *Job) dryRun(d disk.Disk) error {
	pause := func() { time.Sleep(400 * time.Millisecond) }
	failAt := func(step string) error {
		if j.cfg.DryRunFailAt == step {
			return fmt.Errorf("%s: pretend failure (dry run)", step)
		}
		return nil
	}
	j.setStep("prepare", 0)
	if err := failAt("prepare"); err != nil {
		return err
	}
	j.logf("would check that %s is not mounted and open it exclusively", d.Path)
	pause()
	j.setStep("partition", 0)
	if err := failAt("partition"); err != nil {
		return err
	}
	j.logf("would write a GPT on %s: BIOS boot 1 MiB, EFI 256 MiB, khoj-root (the rest)", d.Path)
	pause()
	j.setStep("format", 0)
	if err := failAt("format"); err != nil {
		return err
	}
	j.logf("would run mkfs.vfat -F 32 -n EFI %s and mkfs.ext4 -L khoj-root %s", PartPath(d.Path, 2), PartPath(d.Path, 3))
	pause()
	j.setStep("copy", 0)
	total := int64(4_600_000_000)
	j.mu.Lock()
	j.st.Total = total
	j.mu.Unlock()
	t0 := time.Now()
	for {
		f := float64(time.Since(t0)) / float64(j.cfg.DryRunCopy)
		if f >= 1 {
			break
		}
		if f > 0.4 {
			if err := failAt("copy"); err != nil {
				return err
			}
		}
		j.mu.Lock()
		j.st.Copied = int64(f * float64(total))
		j.mu.Unlock()
		j.setStep("copy", f)
		time.Sleep(200 * time.Millisecond)
	}
	j.mu.Lock()
	j.st.Copied = total
	j.mu.Unlock()
	j.setStep("deploy", 0)
	if err := failAt("deploy"); err != nil {
		return err
	}
	j.logf("would run ostree admin deploy --os=%s with kernel arguments: %s", j.cfg.OS, strings.Join(Kargs(j.cfg.Cmdline), " "))
	pause()
	j.setStep("bootloader", 0)
	if err := failAt("bootloader"); err != nil {
		return err
	}
	j.logf("would run %s with IMAGE=%s and %s, then add a UEFI boot entry", j.cfg.BootloaderScript, d.Path, j.cfg.ESPScript)
	pause()
	j.mu.Lock()
	j.st.Boot = "added"
	j.mu.Unlock()
	return nil
}

// PartPath is the device of partition n: /dev/sda3, /dev/nvme0n1p3, /dev/mmcblk0p3.
func PartPath(diskPath string, n int) string {
	last := diskPath[len(diskPath)-1]
	if last >= '0' && last <= '9' {
		return fmt.Sprintf("%sp%d", diskPath, n)
	}
	return fmt.Sprintf("%s%d", diskPath, n)
}

// Kargs is the installed system's kernel command line, from the live one: the live stick's own arguments
// (root=, ostree=, khoj.live, khoj.session=kiosk, the installer's test flag, GRUB's BOOT_IMAGE) are dropped.
func Kargs(cmdline string) []string {
	var out []string
	for _, a := range strings.Fields(cmdline) {
		k := a
		if i := strings.IndexByte(a, '='); i >= 0 {
			k = a[:i]
		}
		switch {
		case k == "root", k == "ostree", k == "BOOT_IMAGE", k == "initrd", k == "khoj.live", k == "khoj.session",
			strings.HasPrefix(k, "khoj.installer"):
			continue
		}
		out = append(out, a)
	}
	return out
}

// run a command, logging its output; the error includes the last lines of output.
func (j *Job) cmd(env []string, name string, args ...string) (string, error) {
	j.logf("$ %s %s", name, strings.Join(args, " "))
	c := exec.Command(name, args...)
	c.Env = append(os.Environ(), env...)
	var buf bytes.Buffer
	c.Stdout, c.Stderr = &buf, &buf
	err := c.Run()
	out := buf.String()
	fmt.Print(out) // into the journal, in full
	if err != nil {
		lines := strings.Split(strings.TrimSpace(out), "\n")
		if len(lines) > 6 {
			lines = lines[len(lines)-6:]
		}
		return out, fmt.Errorf("%s: %v: %s", name, err, strings.Join(lines, " / "))
	}
	return out, nil
}

func (j *Job) install(d disk.Disk) (err error) {
	tgt := j.cfg.Target
	mounted := false
	defer func() {
		if mounted {
			// Leave nothing mounted, whatever happened. Lazy only if a normal unmount fails.
			if _, e := j.cmd(nil, "umount", "-R", tgt); e != nil {
				_, _ = j.cmd(nil, "umount", "-R", "-l", tgt)
			}
		}
	}()

	// 1. Check again, right before writing: same disk, same partitions, nothing mounted, not the stick.
	j.setStep("prepare", 0)
	if _, err := j.check(context.Background(), d.Path, d.ID); err != nil {
		return fmt.Errorf("the disk changed or is no longer allowed: %w", err)
	}
	if _, err := os.Stat(j.cfg.SourceRepo); err != nil {
		return fmt.Errorf("the Khoj OS files on the USB stick are missing: %w", err)
	}
	refspec, commit, err := j.source()
	if err != nil {
		return err
	}
	j.logf("source %s = %s", refspec, commit)

	// 2. Partition. O_EXCL on a block device fails if the kernel has any of it in use (mounted, swap, LVM, RAID).
	j.setStep("partition", 0)
	f, err := os.OpenFile(d.Path, os.O_RDWR|syscall.O_EXCL, 0)
	if err != nil {
		return fmt.Errorf("open %s exclusively: %w", d.Path, err)
	}
	size, err := f.Seek(0, io.SeekEnd)
	if err != nil || size != d.Size {
		f.Close()
		return fmt.Errorf("%s is %d bytes, expected %d: %v", d.Path, size, d.Size, err)
	}
	ss := sectorSize(d.Path)
	tab, err := gpt.KhojLayout(size, ss)
	if err != nil {
		f.Close()
		return err
	}
	if err := tab.Write(f); err != nil {
		f.Close()
		return fmt.Errorf("write the partition table: %w", err)
	}
	if _, err := gpt.Read(f, size, ss); err != nil {
		f.Close()
		return fmt.Errorf("the partition table did not read back: %w", err)
	}
	rrErr := rereadPartitions(f)
	f.Close()
	if rrErr != nil {
		j.logf("BLKRRPART: %v; asking partx", rrErr)
		if _, err := j.cmd(nil, "partx", "-u", d.Path); err != nil {
			return err
		}
	}
	_, _ = j.cmd(nil, "udevadm", "settle", "--timeout=30")
	parts := []string{PartPath(d.Path, 1), PartPath(d.Path, 2), PartPath(d.Path, 3)}
	for _, p := range parts {
		if err := waitPartition(d.Path, p, 20*time.Second); err != nil {
			return err
		}
	}
	bios, esp, root := parts[0], parts[1], parts[2]

	// 3. File systems. Old signatures inside the new partitions are wiped first, so nothing stale is detected.
	j.setStep("format", 0)
	if _, err := j.cmd(nil, "wipefs", "--all", "--force", bios, esp, root); err != nil {
		return err
	}
	if err := zeroStart(bios, gpt.MiB); err != nil {
		return err
	}
	if _, err := j.cmd(nil, "mkfs.vfat", "-F", "32", "-n", "EFI", esp); err != nil {
		return err
	}
	j.setStep("format", 0.3)
	if _, err := j.cmd(nil, "mkfs.ext4", "-F", "-q", "-L", disk.RootLabel, root); err != nil {
		return err
	}
	rootUUID, err := j.blkid(root)
	if err != nil {
		return err
	}
	espUUID, err := j.blkid(esp)
	if err != nil {
		return err
	}

	// 4. OSTree sysroot, then the commit from the stick.
	if err := os.MkdirAll(tgt, 0o755); err != nil {
		return err
	}
	if _, err := j.cmd(nil, "mount", root, tgt); err != nil {
		return err
	}
	mounted = true
	if _, err := j.cmd(nil, "ostree", "admin", "init-fs", tgt); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(tgt, "boot/efi"), 0o755); err != nil {
		return err
	}
	if _, err := j.cmd(nil, "mount", esp, filepath.Join(tgt, "boot/efi")); err != nil {
		return err
	}
	if _, err := j.cmd(nil, "ostree", "admin", "os-init", "--sysroot="+tgt, j.cfg.OS); err != nil {
		return err
	}
	repo := filepath.Join(tgt, "ostree/repo")
	if err := copyRemotes(j.cfg.SourceRepo, repo); err != nil {
		j.logf("remote config not copied: %v", err)
	}
	j.setStep("copy", 0)
	if err := j.pull(repo, commit); err != nil {
		return err
	}
	if _, err := j.cmd(nil, "ostree", "refs", "--repo="+repo, "--create="+refspec, commit); err != nil {
		return err
	}

	// 5. Deploy, with the live kernel arguments minus the live-only ones, and write fstab.
	j.setStep("deploy", 0)
	args := []string{"admin", "deploy", "--sysroot=" + tgt, "--os=" + j.cfg.OS, "--karg=root=UUID=" + rootUUID}
	for _, a := range Kargs(j.cfg.Cmdline) {
		args = append(args, "--karg="+a)
	}
	args = append(args, refspec)
	if _, err := j.cmd(nil, "ostree", args...); err != nil {
		return err
	}
	deps, _ := filepath.Glob(filepath.Join(tgt, "ostree/deploy", j.cfg.OS, "deploy/*.0"))
	if len(deps) != 1 {
		return fmt.Errorf("expected one deployment, found %d", len(deps))
	}
	dep := deps[0]
	fstab := fmt.Sprintf("# Written by the Khoj OS installer.\nUUID=%s / ext4 defaults 0 1\n"+
		"UUID=%s /boot/efi vfat x-systemd.automount,nofail,umask=0077 0 2\n", rootUUID, espUUID)
	if err := os.WriteFile(filepath.Join(dep, "etc/fstab"), []byte(fstab), 0o644); err != nil {
		return fmt.Errorf("fstab: %w", err)
	}

	// 6. GRUB for UEFI (removable path) and BIOS, and grub.cfg: the image's own script, unchanged.
	j.setStep("bootloader", 0)
	if _, err := j.cmd([]string{"IMAGEMNTDIR=" + tgt, "IMAGE=" + d.Path}, "sh", j.cfg.BootloaderScript); err != nil {
		return err
	}
	cfg, err := os.ReadFile(filepath.Join(tgt, "boot/grub/grub.cfg"))
	if err != nil || !bytes.Contains(cfg, []byte("root=UUID="+rootUUID)) {
		return fmt.Errorf("grub.cfg was not written for this disk: %v", err)
	}
	// The signed Secure Boot chain onto the EFI partition, when the image carries it (secureboot/install-esp.sh,
	// shipped next to the installer; it changes nothing without the signed files).
	if j.cfg.ESPScript != "" {
		if _, err := os.Stat(j.cfg.ESPScript); err == nil {
			if _, err := j.cmd(nil, "sh", j.cfg.ESPScript, dep, filepath.Join(tgt, "boot/efi")); err != nil {
				return err
			}
		}
	}
	j.setStep("bootloader", 0.6)
	j.bootEntry(tab)

	// 7. Flush everything to the disk before saying it's done (the deferred unmount runs after this).
	j.setStep("finish", 0)
	syscall.Sync()
	if _, err := j.cmd(nil, "umount", filepath.Join(tgt, "boot/efi")); err != nil {
		return err
	}
	if _, err := j.cmd(nil, "umount", tgt); err != nil {
		return err
	}
	mounted = false
	syscall.Sync()
	return nil
}

func (j *Job) blkid(dev string) (string, error) {
	_, _ = j.cmd(nil, "udevadm", "settle", "--timeout=10")
	out, err := j.cmd(nil, "blkid", "-p", "-s", "UUID", "-o", "value", dev)
	if err != nil {
		return "", err
	}
	u := strings.TrimSpace(out)
	if u == "" {
		return "", fmt.Errorf("no UUID on %s", dev)
	}
	return u, nil
}

// source finds what the live stick is running: its refspec (from the deployment's .origin file) and commit.
func (j *Job) source() (refspec, commit string, err error) {
	refspec = j.cfg.Refspec
	if refspec == "" {
		origins, _ := filepath.Glob(filepath.Join(filepath.Dir(j.cfg.SourceRepo), "deploy", j.cfg.OS, "deploy", "*.origin"))
		for _, o := range origins {
			b, _ := os.ReadFile(o)
			if m := regexp.MustCompile(`(?m)^refspec=(\S+)`).FindSubmatch(b); m != nil {
				refspec = string(m[1])
				break
			}
		}
	}
	if refspec == "" {
		out, err := j.cmd(nil, "ostree", "refs", "--repo="+j.cfg.SourceRepo)
		if err != nil {
			return "", "", err
		}
		for _, r := range strings.Fields(out) {
			if strings.Contains(r, "khoj-os/") {
				refspec = r
				break
			}
		}
	}
	if refspec == "" {
		return "", "", errors.New("no Khoj OS branch in the USB stick's repo")
	}
	out, err := j.cmd(nil, "ostree", "rev-parse", "--repo="+j.cfg.SourceRepo, refspec)
	if err != nil {
		return "", "", err
	}
	return refspec, strings.TrimSpace(out), nil
}

// copyRemotes copies the [remote "..."] sections of the source repo's config, so the installed system gets
// updates from the same place as the image.
func copyRemotes(src, dst string) error {
	b, err := os.ReadFile(filepath.Join(src, "config"))
	if err != nil {
		return err
	}
	var keep []string
	in := false
	sc := bufio.NewScanner(bytes.NewReader(b))
	for sc.Scan() {
		l := sc.Text()
		if strings.HasPrefix(strings.TrimSpace(l), "[") {
			in = strings.HasPrefix(strings.TrimSpace(l), `[remote "`)
		}
		if in {
			keep = append(keep, l)
		}
	}
	if len(keep) == 0 {
		return nil
	}
	f, err := os.OpenFile(filepath.Join(dst, "config"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString("\n" + strings.Join(keep, "\n") + "\n")
	return err
}

// pull copies the commit from the stick, checking every object (--untrusted: a worn USB stick must not make a
// broken install). Progress is the space used on the new disk against the size of the stick's objects.
func (j *Job) pull(repo, commit string) error {
	var total int64
	_ = filepath.WalkDir(filepath.Join(j.cfg.SourceRepo, "objects"), func(_ string, e fs.DirEntry, err error) error {
		if err == nil && e.Type().IsRegular() {
			if i, err := e.Info(); err == nil {
				total += i.Size()
			}
		}
		return nil
	})
	base := usedBytes(repo)
	j.mu.Lock()
	j.st.Total = total
	j.mu.Unlock()
	j.logf("copying %d MB", total/1e6)
	stop := make(chan struct{})
	go func() {
		t := time.NewTicker(time.Second)
		defer t.Stop()
		for {
			select {
			case <-stop:
				return
			case <-t.C:
				c := usedBytes(repo) - base
				if c < 0 {
					c = 0
				}
				f := 0.0
				if total > 0 {
					f = min(float64(c)/float64(total), 0.99)
				}
				j.mu.Lock()
				j.st.Copied = min(c, total)
				j.mu.Unlock()
				j.setStep("copy", f)
			}
		}
	}()
	_, err := j.cmd(nil, "ostree", "pull-local", "--untrusted", "--repo="+repo, j.cfg.SourceRepo, commit)
	close(stop)
	if err != nil {
		return err
	}
	j.mu.Lock()
	j.st.Copied = total
	j.mu.Unlock()
	if _, err := j.cmd(nil, "ostree", "fsck", "--repo="+repo, "--quiet", commit); err != nil {
		j.logf("fsck: %v", err)
	}
	return nil
}

func usedBytes(path string) int64 {
	var s syscall.Statfs_t
	if err := syscall.Statfs(path, &s); err != nil {
		return 0
	}
	return int64(s.Blocks-s.Bfree) * int64(s.Bsize)
}

func sectorSize(diskPath string) int64 {
	b, err := os.ReadFile(filepath.Join("/sys/class/block", filepath.Base(diskPath), "queue/logical_block_size"))
	if err == nil {
		if n, err := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64); err == nil && n > 0 {
			return n
		}
	}
	return 512
}

// waitPartition waits for the partition's device node, and checks in sysfs that it really is a partition of the
// chosen disk, so nothing outside that disk is ever formatted.
func waitPartition(diskPath, part string, timeout time.Duration) error {
	dl := time.Now().Add(timeout)
	sys := filepath.Join("/sys/class/block", filepath.Base(diskPath), filepath.Base(part), "partition")
	for {
		_, e1 := os.Stat(part)
		_, e2 := os.Stat(sys)
		if e1 == nil && e2 == nil {
			return nil
		}
		if time.Now().After(dl) {
			return fmt.Errorf("%s did not appear as a partition of %s", part, diskPath)
		}
		time.Sleep(250 * time.Millisecond)
	}
}

func zeroStart(dev string, n int64) error {
	f, err := os.OpenFile(dev, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.WriteAt(make([]byte, n), 0); err != nil {
		return err
	}
	return f.Sync()
}

// bootEntry adds one "Khoj OS" UEFI boot entry for \EFI\BOOT\BOOTX64.EFI (the removable path that
// install-bootloader.sh and secureboot/install-esp.sh fill), first in the boot order: the only firmware variable
// the installer writes (docs/contracts.md, Secure Boot). On BIOS machines there is nothing to do. A failure is logged,
// not fatal: firmware boots the removable path on its own.
func (j *Job) bootEntry(tab *gpt.Table) {
	set := func(s string) {
		j.mu.Lock()
		j.st.Boot = s
		j.mu.Unlock()
	}
	if j.cfg.EFIVars == "" {
		set("bios")
		return
	}
	if _, err := os.Stat(j.cfg.EFIVars); err != nil {
		set("bios")
		j.logf("BIOS boot: no UEFI boot entry needed")
		return
	}
	num, err := AddBootEntry(j.cfg.EFIVars, "Khoj OS", tab, 2, `\EFI\BOOT\BOOTX64.EFI`)
	if err == nil {
		j.logf("UEFI boot entry Boot%04X added; boot order now %s", num, describeBootOrder(j.cfg.EFIVars))
		j.Marker("boot entry Boot%04X added", num)
		set("added")
		return
	}
	j.logf("UEFI boot entry not added (the disk still boots through \\EFI\\BOOT\\BOOTX64.EFI): %v", err)
	j.Marker("boot entry failed: %v", err)
	set("failed")
}
