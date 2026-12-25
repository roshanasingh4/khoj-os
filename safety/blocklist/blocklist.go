// Package blocklist reads and writes the Khoj OS safety blocklists (format version 1, see docs/contracts.md).
//
// A blocklist folder holds manifest.json and one text file per category. Each file has one domain per line: lower-case
// ASCII (punycode), no trailing dot, sorted bytewise, no duplicates, and no entry that is a subdomain of another entry in
// the same file. Lines starting with '#' are comments. A name is listed when it equals an entry or ends with "." plus an
// entry. allow.txt, in the same format, lists names that are never blocked, whatever the categories say.
//
// Lookups binary-search the file contents in place (one string plus an offset table per category), so a set of a few
// hundred thousand domains costs about as much memory as the files themselves.
package blocklist

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Schema is the manifest format version this package reads and writes.
const Schema = 1

// Categories, in the order a lookup reports them when a name is in more than one list.
var Categories = []string{"phishing", "malware", "gambling", "adult"}

// Manifest describes a blocklist folder.
type Manifest struct {
	Schema     int                 `json:"schema"`
	Version    string              `json:"version"` // YYYY.MM.DD of the newest pinned source
	Categories map[string]FileInfo `json:"categories"`
	Allow      *FileInfo           `json:"allow,omitempty"`
	Sources    []SourceInfo        `json:"sources"`
}

// FileInfo is one list file in the folder.
type FileInfo struct {
	File   string `json:"file"`
	Count  int    `json:"count"`
	SHA256 string `json:"sha256"`
}

// SourceInfo records where entries came from, for the licence notices.
type SourceInfo struct {
	Name     string `json:"name"`
	Category string `json:"category"`
	URL      string `json:"url"`
	Licence  string `json:"licence"`
	SHA256   string `json:"sha256,omitempty"`
	Entries  int    `json:"entries"`
}

// list is a sorted set of domains stored as one string.
type list struct {
	data string
	offs []uint32 // start of each line in data; lines end at the next '\n'
}

func (l *list) at(i int) string {
	s := l.data[l.offs[i]:]
	if j := strings.IndexByte(s, '\n'); j >= 0 {
		s = s[:j]
	}
	return s
}

func (l *list) has(d string) bool {
	n := len(l.offs)
	i := sort.Search(n, func(i int) bool { return l.at(i) >= d })
	return i < n && l.at(i) == d
}

// matches reports whether name or one of its parent domains (with at least two labels) is in the list.
func (l *list) matches(name string) bool {
	for s := name; strings.Contains(s, "."); {
		if l.has(s) {
			return true
		}
		s = s[strings.IndexByte(s, '.')+1:]
	}
	return false
}

func parseList(b []byte) (*list, error) {
	data := string(b)
	l := &list{}
	prev := ""
	for pos := 0; pos < len(data); {
		end := strings.IndexByte(data[pos:], '\n')
		if end < 0 {
			end = len(data) - pos
		}
		line := data[pos : pos+end]
		start := pos
		pos += end + 1
		if line == "" || line[0] == '#' {
			continue
		}
		if !ValidDomain(line) {
			return nil, fmt.Errorf("bad entry %q", line)
		}
		if line <= prev {
			return nil, fmt.Errorf("entries not sorted or repeated at %q", line)
		}
		prev = line
		l.offs = append(l.offs, uint32(start))
	}
	l.data = data
	return l, nil
}

// Set is a loaded blocklist folder.
type Set struct {
	Manifest Manifest
	cats     map[string]*list
	allow    *list
}

// Load reads a blocklist folder and checks every file against the manifest's SHA-256.
func Load(dir string) (*Set, error) {
	b, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return nil, err
	}
	s := &Set{cats: map[string]*list{}}
	if err := json.Unmarshal(b, &s.Manifest); err != nil {
		return nil, fmt.Errorf("manifest: %w", err)
	}
	if s.Manifest.Schema != Schema {
		return nil, fmt.Errorf("manifest schema %d, want %d", s.Manifest.Schema, Schema)
	}
	read := func(fi FileInfo) (*list, error) {
		if fi.File == "" || filepath.Base(fi.File) != fi.File {
			return nil, fmt.Errorf("bad file name %q", fi.File)
		}
		b, err := os.ReadFile(filepath.Join(dir, fi.File))
		if err != nil {
			return nil, err
		}
		sum := sha256.Sum256(b)
		if hex.EncodeToString(sum[:]) != fi.SHA256 {
			return nil, fmt.Errorf("%s: sha256 does not match the manifest", fi.File)
		}
		l, err := parseList(b)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", fi.File, err)
		}
		if len(l.offs) != fi.Count {
			return nil, fmt.Errorf("%s: %d entries, manifest says %d", fi.File, len(l.offs), fi.Count)
		}
		return l, nil
	}
	for cat, fi := range s.Manifest.Categories {
		if !knownCategory(cat) {
			continue // a newer list may add categories; old readers ignore them
		}
		l, err := read(fi)
		if err != nil {
			return nil, err
		}
		s.cats[cat] = l
	}
	if s.Manifest.Allow != nil {
		if s.allow, err = read(*s.Manifest.Allow); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func knownCategory(c string) bool {
	for _, k := range Categories {
		if k == c {
			return true
		}
	}
	return false
}

// Lookup returns the category that blocks name, or "" when it is not blocked. name may have a trailing dot and any case.
func (s *Set) Lookup(name string) string {
	name = strings.TrimSuffix(strings.ToLower(name), ".")
	if !ValidDomain(name) {
		return ""
	}
	if s.allow != nil && s.allow.matches(name) {
		return ""
	}
	for _, c := range Categories {
		if l := s.cats[c]; l != nil && l.matches(name) {
			return c
		}
	}
	return ""
}

// Len returns the number of entries in a category.
func (s *Set) Len(category string) int {
	if l := s.cats[category]; l != nil {
		return len(l.offs)
	}
	return 0
}

// ValidDomain reports whether d is a lower-case ASCII host name with at least two labels.
func ValidDomain(d string) bool {
	if len(d) < 3 || len(d) > 253 || !strings.Contains(d, ".") {
		return false
	}
	for _, label := range strings.Split(d, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for i := 0; i < len(label); i++ {
			c := label[i]
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
				return false
			}
		}
	}
	// A purely numeric last label is an IP address, not a name.
	last := d[strings.LastIndexByte(d, '.')+1:]
	return strings.Trim(last, "0123456789") != ""
}

// Normalize turns an entry from an upstream list into a domain, or "" if it is not one. It lower-cases, strips a
// trailing dot and a leading "*." or ".", and refuses IP addresses, single labels and non-ASCII names.
func Normalize(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.TrimSuffix(s, ".")
	s = strings.TrimPrefix(s, "*.")
	s = strings.TrimPrefix(s, ".")
	if !ValidDomain(s) {
		return ""
	}
	return s
}

// Compact sorts and de-duplicates domains and drops every entry that a parent domain in the same set already covers.
func Compact(domains []string) []string {
	set := make(map[string]struct{}, len(domains))
	for _, d := range domains {
		set[d] = struct{}{}
	}
	out := make([]string, 0, len(set))
	for d := range set {
		covered := false
		for s := d; ; {
			i := strings.IndexByte(s, '.')
			if i < 0 {
				break
			}
			s = s[i+1:]
			if !strings.Contains(s, ".") {
				break
			}
			if _, ok := set[s]; ok {
				covered = true
				break
			}
		}
		if !covered {
			out = append(out, d)
		}
	}
	sort.Strings(out)
	return out
}

// Covered reports whether name equals one of domains (a set) or is a subdomain of one.
func Covered(name string, domains map[string]struct{}) bool {
	for s := name; strings.Contains(s, "."); s = s[strings.IndexByte(s, '.')+1:] {
		if _, ok := domains[s]; ok {
			return true
		}
	}
	return false
}

// WriteList writes a list file (header comment lines, then the domains) and returns its FileInfo.
func WriteList(dir, file string, header []string, domains []string) (FileInfo, error) {
	var b strings.Builder
	for _, h := range header {
		b.WriteString("# " + h + "\n")
	}
	for _, d := range domains {
		b.WriteString(d)
		b.WriteByte('\n')
	}
	data := []byte(b.String())
	if _, err := parseList(data); err != nil {
		return FileInfo{}, err
	}
	if err := os.WriteFile(filepath.Join(dir, file), data, 0o644); err != nil {
		return FileInfo{}, err
	}
	sum := sha256.Sum256(data)
	return FileInfo{File: file, Count: len(domains), SHA256: hex.EncodeToString(sum[:])}, nil
}
