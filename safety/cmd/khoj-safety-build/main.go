// Command khoj-safety-build prepares the safety component's data at image build time (in GitHub Actions only):
//
//	khoj-safety-build lists  -sources lists/sources.json -out dist/blocklists -cache .work/sources
//	khoj-safety-build check  -dir dist/blocklists -max-total-mib 8 -min gambling=20000,adult=50000
//	khoj-safety-build lookup -dir dist/blocklists name...
//	khoj-safety-build crx    -src extension -out dist/extension -version 1.0.0 [-key-file f]
//
// lists downloads every pinned source, refuses any whose SHA-256 differs from the pin, and writes the lists in the
// format described in docs/contracts.md. crx packs and signs the browser extension and writes the files that install it.
package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/safety/blocklist"
	"github.com/roshanasingh4/khoj-os/safety/crx"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	var err error
	switch os.Args[1] {
	case "lists":
		err = cmdLists(os.Args[2:])
	case "check":
		err = cmdCheck(os.Args[2:])
	case "lookup":
		err = cmdLookup(os.Args[2:])
	case "crx":
		err = cmdCRX(os.Args[2:])
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "khoj-safety-build:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: khoj-safety-build lists|check|lookup|crx [flags]")
	os.Exit(2)
}

// Sources is lists/sources.json.
type Sources struct {
	Sources []Source  `json:"sources"`
	Curated []Curated `json:"curated"`
	Allow   string    `json:"allow"`
}

// Source is one pinned upstream list.
type Source struct {
	Name       string `json:"name"`
	Category   string `json:"category"`
	Format     string `json:"format"` // hosts | domains
	URL        string `json:"url"`
	SHA256     string `json:"sha256"`
	Date       string `json:"date"` // YYYY-MM-DD of the pinned commit
	Licence    string `json:"licence"`
	LicenceURL string `json:"licence_url"`
}

// Curated is a list kept in this repo.
type Curated struct {
	Category string `json:"category"`
	File     string `json:"file"`
	Licence  string `json:"licence"`
}

func cmdLists(args []string) error {
	fs := flag.NewFlagSet("lists", flag.ExitOnError)
	src := fs.String("sources", "lists/sources.json", "sources file")
	out := fs.String("out", "dist/blocklists", "output folder")
	cache := fs.String("cache", ".work/sources", "download cache (files are named by their pinned sha256)")
	offline := fs.Bool("offline", false, "use only the cache")
	_ = fs.Parse(args)

	b, err := os.ReadFile(*src)
	if err != nil {
		return err
	}
	var s Sources
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err != nil {
		return fmt.Errorf("%s: %w", *src, err)
	}
	base := filepath.Dir(*src)
	if err := os.MkdirAll(*cache, 0o755); err != nil {
		return err
	}

	allow := map[string]struct{}{}
	if s.Allow != "" {
		ds, err := readLocal(filepath.Join(base, s.Allow))
		if err != nil {
			return err
		}
		for _, d := range ds {
			allow[d] = struct{}{}
		}
	}

	perCat := map[string][]string{}
	m := blocklist.Manifest{Schema: blocklist.Schema, Categories: map[string]blocklist.FileInfo{}}
	var unpinned []string
	for _, so := range s.Sources {
		if !known(so.Category) {
			return fmt.Errorf("%s: unknown category %q", so.Name, so.Category)
		}
		data, sum, err := fetch(so, *cache, *offline)
		if err != nil {
			return fmt.Errorf("%s: %w", so.Name, err)
		}
		if so.SHA256 == "" {
			unpinned = append(unpinned, fmt.Sprintf("%s: sha256 %s", so.Name, sum))
			continue
		}
		ds, bad := parse(data, so.Format)
		fmt.Printf("%-34s %-9s %8d entries (%d skipped)\n", so.Name, so.Category, len(ds), bad)
		perCat[so.Category] = append(perCat[so.Category], ds...)
		m.Sources = append(m.Sources, blocklist.SourceInfo{Name: so.Name, Category: so.Category, URL: so.URL,
			Licence: so.Licence, SHA256: so.SHA256, Entries: len(ds)})
		if d := strings.ReplaceAll(so.Date, "-", "."); d > m.Version {
			m.Version = d
		}
	}
	if len(unpinned) > 0 {
		return fmt.Errorf("sources without a pinned sha256 (check the files, then pin these):\n  %s", strings.Join(unpinned, "\n  "))
	}
	for _, c := range s.Curated {
		if !known(c.Category) {
			return fmt.Errorf("%s: unknown category %q", c.File, c.Category)
		}
		ds, err := readLocal(filepath.Join(base, c.File))
		if err != nil {
			return err
		}
		fmt.Printf("%-34s %-9s %8d entries\n", "curated "+filepath.Base(c.File), c.Category, len(ds))
		perCat[c.Category] = append(perCat[c.Category], ds...)
		m.Sources = append(m.Sources, blocklist.SourceInfo{Name: "Khoj OS curated " + filepath.Base(c.File),
			Category: c.Category, URL: "safety/lists/" + c.File, Licence: c.Licence, Entries: len(ds)})
	}

	if err := os.RemoveAll(*out); err != nil {
		return err
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}
	header := func(cat string) []string {
		return []string{"Khoj OS safety blocklist, category " + cat + ", version " + m.Version,
			"Format: docs/contracts.md (safety blocklists). Sources and licences: manifest.json."}
	}
	for _, cat := range blocklist.Categories {
		ds := perCat[cat]
		kept := ds[:0]
		dropped := 0
		for _, d := range ds {
			if blocklist.Covered(d, allow) {
				dropped++
				continue
			}
			kept = append(kept, d)
		}
		final := blocklist.Compact(kept)
		fi, err := blocklist.WriteList(*out, cat+".txt", header(cat), final)
		if err != nil {
			return err
		}
		m.Categories[cat] = fi
		fmt.Printf("=> %-9s %8d domains (%d allowlisted removed)\n", cat, fi.Count, dropped)
	}
	al := make([]string, 0, len(allow))
	for d := range allow {
		al = append(al, d)
	}
	fi, err := blocklist.WriteList(*out, "allow.txt", []string{"Names that are never blocked."}, blocklist.Compact(al))
	if err != nil {
		return err
	}
	m.Allow = &fi
	mb, _ := json.MarshalIndent(m, "", "  ")
	if err := os.WriteFile(filepath.Join(*out, "manifest.json"), append(mb, '\n'), 0o644); err != nil {
		return err
	}
	// Self-check: the folder loads with the reader policyd uses.
	if _, err := blocklist.Load(*out); err != nil {
		return fmt.Errorf("written lists do not load: %w", err)
	}
	return nil
}

func known(c string) bool {
	for _, k := range blocklist.Categories {
		if k == c {
			return true
		}
	}
	return false
}

func readLocal(path string) ([]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	ds, bad := parse(b, "domains")
	if bad > 0 {
		return nil, fmt.Errorf("%s: %d lines are not domains", path, bad)
	}
	return ds, nil
}

// parse reads a hosts file ("0.0.0.0 name") or a domain list (one name per line, optionally "*.name"), ignoring
// comments. It returns the normalized domains and the number of entries it could not use.
func parse(data []byte, format string) ([]string, int) {
	var out []string
	bad := 0
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = line[:i]
		}
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "!") {
			continue
		}
		f := strings.Fields(line)
		var name string
		switch format {
		case "hosts":
			if len(f) < 2 || (f[0] != "0.0.0.0" && f[0] != "127.0.0.1" && f[0] != "::" && f[0] != "::1") {
				bad++
				continue
			}
			name = f[1]
		default:
			name = f[0]
		}
		switch name {
		case "localhost", "localhost.localdomain", "local", "broadcasthost", "0.0.0.0", "ip6-localhost", "ip6-loopback":
			continue
		}
		d := blocklist.Normalize(name)
		if d == "" {
			bad++
			continue
		}
		out = append(out, d)
	}
	return out, bad
}

// fetch returns a source's bytes, from the cache when a file with the pinned hash is there.
func fetch(so Source, cache string, offline bool) ([]byte, string, error) {
	if so.SHA256 != "" {
		if b, err := os.ReadFile(filepath.Join(cache, so.SHA256)); err == nil && hashOf(b) == so.SHA256 {
			return b, so.SHA256, nil
		}
	}
	if offline {
		return nil, "", errors.New("not in the cache (-offline)")
	}
	if !strings.HasPrefix(so.URL, "https://") {
		return nil, "", errors.New("only https sources")
	}
	var b []byte
	var err error
	for try := 1; try <= 3; try++ {
		if b, err = download(so.URL); err == nil {
			break
		}
		time.Sleep(time.Duration(try*3) * time.Second)
	}
	if err != nil {
		return nil, "", err
	}
	sum := hashOf(b)
	if so.SHA256 != "" && sum != so.SHA256 {
		return nil, "", fmt.Errorf("sha256 is %s, pinned %s: refusing a changed file", sum, so.SHA256)
	}
	if so.SHA256 != "" {
		_ = os.WriteFile(filepath.Join(cache, sum), b, 0o644)
	}
	return b, sum, nil
}

func download(url string) ([]byte, error) {
	c := &http.Client{Timeout: 3 * time.Minute}
	res, err := c.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", url, res.Status)
	}
	const limit = 64 << 20
	b, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if len(b) > limit {
		return nil, fmt.Errorf("GET %s: larger than 64 MiB", url)
	}
	return b, nil
}

func hashOf(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func cmdCheck(args []string) error {
	fs := flag.NewFlagSet("check", flag.ExitOnError)
	dir := fs.String("dir", "dist/blocklists", "blocklist folder")
	maxMiB := fs.Float64("max-total-mib", 8, "largest total size of the list files")
	mins := fs.String("min", "", "smallest entry counts, e.g. gambling=20000,adult=50000")
	must := fs.String("blocked", "", "comma-separated names that must be blocked")
	never := fs.String("never", "", "comma-separated names that must never be blocked")
	_ = fs.Parse(args)
	s, err := blocklist.Load(*dir)
	if err != nil {
		return err
	}
	var total int64
	ents, _ := os.ReadDir(*dir)
	for _, e := range ents {
		fi, _ := e.Info()
		total += fi.Size()
		fmt.Printf("%-16s %9d bytes\n", e.Name(), fi.Size())
	}
	fmt.Printf("total %.2f MiB, version %s\n", float64(total)/(1<<20), s.Manifest.Version)
	var problems []string
	if float64(total) > *maxMiB*(1<<20) {
		problems = append(problems, fmt.Sprintf("total %.2f MiB is over %.1f MiB", float64(total)/(1<<20), *maxMiB))
	}
	for _, c := range blocklist.Categories {
		fmt.Printf("%-9s %8d\n", c, s.Len(c))
	}
	for _, kv := range splitList(*mins) {
		k, v, _ := strings.Cut(kv, "=")
		n, err := strconv.Atoi(v)
		if err != nil {
			return fmt.Errorf("-min %q", kv)
		}
		if s.Len(k) < n {
			problems = append(problems, fmt.Sprintf("%s has %d entries, fewer than %d", k, s.Len(k), n))
		}
	}
	for _, n := range splitList(*must) {
		if s.Lookup(n) == "" {
			problems = append(problems, n+" is not blocked")
		}
	}
	for _, n := range splitList(*never) {
		if c := s.Lookup(n); c != "" {
			problems = append(problems, n+" is blocked as "+c)
		}
	}
	if len(problems) > 0 {
		return errors.New(strings.Join(problems, "; "))
	}
	return nil
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func cmdLookup(args []string) error {
	fs := flag.NewFlagSet("lookup", flag.ExitOnError)
	dir := fs.String("dir", "dist/blocklists", "blocklist folder")
	_ = fs.Parse(args)
	s, err := blocklist.Load(*dir)
	if err != nil {
		return err
	}
	for _, n := range fs.Args() {
		c := s.Lookup(n)
		if c == "" {
			c = "-"
		}
		fmt.Println(n, c)
	}
	return nil
}

// Paths on the device (docs/contracts.md, safety).
const (
	extDir    = "/usr/share/khoj/extensions"
	crxPath   = extDir + "/khoj-safety.crx"
	updateXML = extDir + "/khoj-safety-updates.xml"
)

func cmdCRX(args []string) error {
	fs := flag.NewFlagSet("crx", flag.ExitOnError)
	src := fs.String("src", "extension", "extension folder (manifest.json)")
	out := fs.String("out", "dist/extension", "output folder")
	version := fs.String("version", "", "extension version (default: manifest version)")
	keyFile := fs.String("key-file", "", "PEM key; empty: $KHOJ_SAFETY_EXTENSION_KEY, else a new key for this build")
	_ = fs.Parse(args)

	var keyPEM []byte
	if *keyFile != "" {
		b, err := os.ReadFile(*keyFile)
		if err != nil {
			return err
		}
		keyPEM = b
	} else {
		keyPEM = []byte(os.Getenv("KHOJ_SAFETY_EXTENSION_KEY"))
	}
	k, keyPEM, err := crx.LoadOrCreateKey(keyPEM)
	if err != nil {
		return err
	}
	mb, err := os.ReadFile(filepath.Join(*src, "manifest.json"))
	if err != nil {
		return err
	}
	var man map[string]any
	if err := json.Unmarshal(mb, &man); err != nil {
		return fmt.Errorf("manifest.json: %w", err)
	}
	if *version == "" {
		*version, _ = man["version"].(string)
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}
	z, err := crx.Zip(*src)
	if err != nil {
		return err
	}
	data, id, err := crx.Pack(k, z)
	if err != nil {
		return err
	}
	write := func(name string, b []byte, mode os.FileMode) error {
		return os.WriteFile(filepath.Join(*out, name), b, mode)
	}
	if err := write("khoj-safety.crx", data, 0o644); err != nil {
		return err
	}
	_ = write("id.txt", []byte(id+"\n"), 0o644)
	// The key never goes into the image; it stays in the build folder (ignored by git) for this build only.
	_ = write("key.pem", keyPEM, 0o600)
	upd := fmt.Sprintf("<?xml version='1.0' encoding='UTF-8'?>\n<gupdate xmlns='http://www.google.com/update2/response' protocol='2.0'>\n"+
		"  <app appid='%s'>\n    <updatecheck codebase='file://%s' version='%s' />\n  </app>\n</gupdate>\n", id, crxPath, *version)
	if err := write("khoj-safety-updates.xml", []byte(upd), 0o644); err != nil {
		return err
	}
	ext, _ := json.MarshalIndent(map[string]string{"external_crx": crxPath, "external_version": *version}, "", "  ")
	if err := write(id+".json", append(ext, '\n'), 0o644); err != nil {
		return err
	}
	pol := map[string]any{
		"ExtensionSettings": map[string]any{
			"*": map[string]any{"installation_mode": "blocked"},
			id: map[string]any{"installation_mode": "force_installed", "update_url": "file://" + updateXML,
				"toolbar_pin": "default_unpinned"},
		},
	}
	pb, _ := json.MarshalIndent(pol, "", "  ")
	if err := write("chromium-policy.json", append(pb, '\n'), 0o644); err != nil {
		return err
	}
	names := []string{"khoj-safety.crx", "khoj-safety-updates.xml", id + ".json", "chromium-policy.json"}
	sort.Strings(names)
	fmt.Printf("extension %s version %s (%d bytes): %s\n", id, *version, len(data), strings.Join(names, ", "))
	return nil
}
