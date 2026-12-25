// Package guides holds the Khoj OS user guides and renders them.
//
// The guides are Markdown files in en/ and hi/, one file per guide with the same name in both languages (see
// README.md for the format). They are the single source for two builds: the parent dashboard serves them at /help
// (dashboard/internal/web/handlers_help.go), and the OS Help app renders the student guides and the offline
// troubleshooting guides to static pages (help/cmd/khoj-help-build). Nothing here needs a network or a third-party
// package.
package guides

import (
	"bufio"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// Files are the guides, the screenshot list and the shared assets, embedded at build time.
//
//go:embed en/*.md hi/*.md shots.tsv assets mr gu bn ta te kn
var Files embed.FS

// Languages are the guide languages. English is the reference: every English guide must have a Hindi one.
var Languages = []string{"en", "hi"}

// Sections, in the order they are shown.
var Sections = []string{"parents", "teachers", "admins", "troubleshooting", "students"}

// Later is the index group for guides whose feature is not in Khoj OS yet (status planned). Indexes list them there,
// after the sections, so they are not mixed in with what works today.
const Later = "later"

// IndexGroup is where an index lists g: Later for a planned guide, else its section.
func IndexGroup(g *Guide) string {
	if g.Status == "planned" {
		return Later
	}
	return g.Section
}

// Statuses a guide can have: ready (the feature works), early (it works in development builds, with limits the
// guide names) and planned (the feature is not in Khoj OS yet; the guide says what to do today).
var Statuses = []string{"ready", "early", "planned"}

// Where a guide is shown: on the dashboard, in the OS Help app, or both.
var Places = []string{"both", "dashboard", "os"}

// Guide is one guide in one language.
type Guide struct {
	Slug    string
	Lang    string
	Title   string
	Summary string
	Section string
	Status  string
	Where   string
	Order   int

	blocks []block
	links  []string // guide slugs this guide links to
	shots  []string // screenshot ids, in order
}

// OnDashboard reports whether the dashboard shows the guide.
func (g *Guide) OnDashboard() bool { return g.Where != "os" }

// InOS reports whether the OS Help app has an offline copy of the guide.
func (g *Guide) InOS() bool { return g.Where != "dashboard" }

// Shots returns the guide's screenshot ids, in order.
func (g *Guide) Shots() []string { return slices.Clone(g.shots) }

// Steps counts the numbered steps in the guide.
func (g *Guide) Steps() int {
	n := 0
	var walk func([]block)
	walk = func(bs []block) {
		for _, b := range bs {
			if b.kind == bSteps {
				n += len(b.items)
			}
			for _, it := range b.items {
				walk(it)
			}
			walk(b.children)
		}
	}
	walk(g.blocks)
	return n
}

// Shot says where a screenshot comes from: a file in a CI artifact. Path may contain {lang}; an empty Artifact means
// no workflow takes this screenshot yet, so the guide shows a placeholder.
type Shot struct {
	ID       string
	Artifact string
	Path     string
}

// File returns the shot's path inside its artifact for lang.
func (s Shot) File(lang string) string { return strings.ReplaceAll(s.Path, "{lang}", lang) }

// Library is every guide in every language.
type Library struct {
	guides map[string]map[string]*Guide // lang -> slug -> guide
	Shots  map[string]Shot
}

var (
	reSlug    = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	reShotID  = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	reArtName = regexp.MustCompile(`^[a-z0-9-]+$`)
)

// Default loads the embedded guides.
func Default() (*Library, error) { return Load(Files) }

// Load reads en/*.md, hi/*.md, the locales' guides (locales.go) and shots.tsv from fsys and checks them (see Check). Any problem is an error, so a
// broken guide fails the build instead of showing a broken page.
func Load(fsys fs.FS) (*Library, error) {
	l := &Library{guides: map[string]map[string]*Guide{}, Shots: map[string]Shot{}}
	var errs []error
	if err := l.loadShots(fsys); err != nil {
		errs = append(errs, err)
	}
	for _, lang := range All() {
		l.guides[lang] = map[string]*Guide{}
		names, err := fs.Glob(fsys, lang+"/*.md")
		if err != nil {
			return nil, err
		}
		for _, name := range names {
			slug := strings.TrimSuffix(path.Base(name), ".md")
			b, err := fs.ReadFile(fsys, name)
			if err != nil {
				return nil, err
			}
			g, err := Parse(lang, slug, string(b))
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", name, err))
				continue
			}
			l.guides[lang][slug] = g
		}
	}
	errs = append(errs, l.Check()...)
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return l, nil
}

func (l *Library) loadShots(fsys fs.FS) error {
	f, err := fsys.Open("shots.tsv")
	if err != nil {
		return fmt.Errorf("shots.tsv: %w", err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	n := 0
	for sc.Scan() {
		n++
		line := sc.Text()
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) != 3 {
			return fmt.Errorf("shots.tsv:%d: want id, artifact and path separated by tabs", n)
		}
		s := Shot{ID: parts[0], Artifact: parts[1], Path: parts[2]}
		if s.Artifact == "-" {
			s.Artifact, s.Path = "", ""
		}
		switch {
		case !reShotID.MatchString(s.ID):
			return fmt.Errorf("shots.tsv:%d: bad id %q", n, s.ID)
		case s.Artifact != "" && (!reArtName.MatchString(s.Artifact) || s.Path == "" || strings.Contains(s.Path, "..")):
			return fmt.Errorf("shots.tsv:%d: bad artifact or path", n)
		}
		if _, dup := l.Shots[s.ID]; dup {
			return fmt.Errorf("shots.tsv:%d: %s is listed twice", n, s.ID)
		}
		l.Shots[s.ID] = s
	}
	return sc.Err()
}

// Check returns every problem with the library: a guide in one language but not the other, front matter that
// differs between the languages, screenshots that differ or are not in shots.tsv, and links to guides that do not
// exist.
func (l *Library) Check() []error {
	var errs []error
	for _, lang := range Languages {
		other := "hi"
		if lang == "hi" {
			other = "en"
		}
		for slug, g := range l.guides[lang] {
			t := l.guides[other][slug]
			if t == nil {
				errs = append(errs, fmt.Errorf("%s/%s.md has no %s version (%s/%s.md)", lang, slug, other, other, slug))
				continue
			}
			for _, link := range g.links {
				if l.guides[lang][link] == nil {
					errs = append(errs, fmt.Errorf("%s/%s.md links to %q, which is not a guide", lang, slug, link))
				}
			}
			for _, id := range g.shots {
				if _, ok := l.Shots[id]; !ok {
					errs = append(errs, fmt.Errorf("%s/%s.md: screenshot %q is not in shots.tsv", lang, slug, id))
				}
			}
			if lang != "en" {
				continue
			}
			if g.Section != t.Section || g.Status != t.Status || g.Where != t.Where || g.Order != t.Order {
				errs = append(errs, fmt.Errorf("%s.md: section, status, where and order must be the same in en and hi", slug))
			}
			if !slices.Equal(g.shots, t.shots) {
				errs = append(errs, fmt.Errorf("%s.md: en and hi must show the same screenshots in the same order", slug))
			}
			if g.Steps() != t.Steps() {
				errs = append(errs, fmt.Errorf("%s.md: en has %d steps, hi has %d", slug, g.Steps(), t.Steps()))
			}
		}
	}
	errs = append(errs, l.checkLocales()...)
	sort.Slice(errs, func(i, j int) bool { return errs[i].Error() < errs[j].Error() })
	return errs
}

// Guide returns the guide, or nil.
func (l *Library) Guide(lang, slug string) *Guide { return l.guides[lang][slug] }

// List returns the guides in lang that match keep (nil keeps all), by section and then order. A guide that is not
// in lang yet comes from its fallback language (Resolve).
func (l *Library) List(lang string, keep func(*Guide) bool) []*Guide {
	var out []*Guide
	for slug := range l.guides["en"] {
		if g := l.Resolve(lang, slug); g != nil && (keep == nil || keep(g)) {
			out = append(out, g)
		}
	}
	sort.Slice(out, func(i, j int) bool { return less(out[i], out[j]) })
	return out
}

func less(a, b *Guide) bool {
	sa, sb := slices.Index(Sections, a.Section), slices.Index(Sections, b.Section)
	if sa != sb {
		return sa < sb
	}
	if a.Order != b.Order {
		return a.Order < b.Order
	}
	return a.Slug < b.Slug
}

// Parse reads one guide: front matter between --- lines, then the Markdown body.
func Parse(lang, slug, src string) (*Guide, error) {
	if !reSlug.MatchString(slug) {
		return nil, fmt.Errorf("file names are lower-case words joined by dashes")
	}
	src = strings.ReplaceAll(src, "\r\n", "\n")
	rest, ok := strings.CutPrefix(src, "---\n")
	if !ok {
		return nil, errors.New("a guide starts with front matter between --- lines")
	}
	head, body, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		return nil, errors.New("the front matter has no closing --- line")
	}
	g := &Guide{Slug: slug, Lang: lang, Where: "both"}
	for _, line := range strings.Split(head, "\n") {
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			return nil, fmt.Errorf("front matter line %q is not key: value", line)
		}
		v = strings.TrimSpace(v)
		if len(v) >= 2 && v[0] == '"' && v[len(v)-1] == '"' {
			v = v[1 : len(v)-1]
		}
		switch strings.TrimSpace(k) {
		case "title":
			g.Title = v
		case "summary":
			g.Summary = v
		case "section":
			g.Section = v
		case "status":
			g.Status = v
		case "where":
			g.Where = v
		case "order":
			n, err := strconv.Atoi(v)
			if err != nil || n < 0 {
				return nil, fmt.Errorf("order must be a number")
			}
			g.Order = n
		default:
			return nil, fmt.Errorf("unknown front matter key %q", k)
		}
	}
	switch {
	case g.Title == "" || g.Summary == "":
		return nil, errors.New("title and summary are required")
	case !slices.Contains(Sections, g.Section):
		return nil, fmt.Errorf("section must be one of %v", Sections)
	case !slices.Contains(Statuses, g.Status):
		return nil, fmt.Errorf("status must be one of %v", Statuses)
	case !slices.Contains(Places, g.Where):
		return nil, fmt.Errorf("where must be one of %v", Places)
	case strings.Contains(g.Title+g.Summary, "—"):
		return nil, errors.New("no em dashes")
	}
	blocks, err := parseBlocks(strings.Split(strings.Trim(body, "\n"), "\n"), 0)
	if err != nil {
		return nil, err
	}
	if len(blocks) == 0 {
		return nil, errors.New("the guide is empty")
	}
	g.blocks = blocks
	// A render without URLs collects the links and screenshots and finds inline mistakes.
	r := &renderer{lang: lang, opt: RenderOptions{}}
	r.blocks(blocks)
	if len(r.errs) > 0 {
		return nil, errors.Join(r.errs...)
	}
	if strings.Contains(body, "—") {
		return nil, errors.New("no em dashes: use a comma, a colon or a new sentence")
	}
	g.links, g.shots = r.links, r.shots
	return g, nil
}

// --- Search ---

// Tokens splits s into lower-case words. Devanagari vowel signs are marks, so they stay in their word.
func Tokens(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsMark(r) && !unicode.IsDigit(r)
	})
}

var reHyphenated = regexp.MustCompile(`[\p{L}\p{M}\p{N}]+(?:-[\p{L}\p{M}\p{N}]+)+`)

// docTokens are a text's words, plus each hyphenated word joined up, so "wifi" finds "Wi-Fi".
func docTokens(s string) []string {
	out := Tokens(s)
	for _, m := range reHyphenated.FindAllString(strings.ToLower(s), -1) {
		out = append(out, strings.ReplaceAll(m, "-", ""))
	}
	return out
}

// Text is the guide's plain text, for search.
func (g *Guide) Text() string {
	r := &renderer{lang: g.Lang, plain: true}
	r.blocks(g.blocks)
	return r.b.String()
}

// searchWords are the words that mean the same and the words a search skips, read from assets/search.js (the
// JSON between its /* search-words */ markers), so the server search and the browser's agree.
var searchWords = func() (w struct {
	Same [][]string `json:"same"`
	Skip []string   `json:"skip"`
}) {
	b, err := Files.ReadFile("assets/search.js")
	if err != nil {
		panic(err)
	}
	src := string(b)
	i, j := strings.Index(src, "/* search-words */"), strings.Index(src, "/* end search-words */")
	if i < 0 || j < i {
		panic("assets/search.js: no /* search-words */ block")
	}
	js := src[i+len("/* search-words */") : j]
	js = js[strings.Index(js, "{") : strings.LastIndex(js, "}")+1]
	if err := json.Unmarshal([]byte(js), &w); err != nil {
		panic("assets/search.js: search words: " + err.Error())
	}
	return w
}()

// Query turns what was typed into its words, each with the words that mean the same ("bhool" also finds
// "forgot"). Words like "kaise" or "how" are left out, unless nothing else was typed.
func Query(q string) [][]string {
	all := Tokens(q)
	var kept []string
	for _, w := range all {
		if !slices.Contains(searchWords.Skip, w) {
			kept = append(kept, w)
		}
	}
	if len(kept) == 0 {
		kept = all
	}
	out := make([][]string, 0, len(kept))
	for _, w := range kept {
		alts := []string{w}
		for _, g := range searchWords.Same {
			if slices.Contains(g, w) {
				for _, x := range g {
					if !slices.Contains(alts, x) {
						alts = append(alts, x)
					}
				}
			}
		}
		out = append(out, alts)
	}
	return out
}

// Score says how well the guide matches the query (from Query): 0 when a word is missing, unless some is true, when
// it counts the words found first. Title words count most, then the summary, then the body. A word matches the start
// of a guide word, so "wif" finds "Wi-Fi"; failing that, a word that means the same; failing that, a near spelling
// ("pasword"), at half the weight.
func (g *Guide) Score(q [][]string, some bool) int {
	if len(q) == 0 {
		return 0
	}
	title, summary, body := docTokens(g.Title), docTokens(g.Summary), docTokens(g.Text())
	total, found := 0, 0
	for _, alts := range q {
		s := 0
		for _, w := range alts {
			if s = 6*count(title, w) + 3*count(summary, w) + min(count(body, w), 4); s > 0 {
				break
			}
		}
		s *= 2
		if s == 0 {
			w := alts[0]
			s = 6*countNear(title, w) + 3*countNear(summary, w) + min(countNear(body, w), 4)
		}
		if s == 0 {
			if !some {
				return 0
			}
			continue
		}
		found++
		total += s
	}
	if found == 0 {
		return 0
	}
	return found*10000 + total
}

func count(words []string, prefix string) int {
	n := 0
	for _, w := range words {
		if strings.HasPrefix(w, prefix) {
			n++
		}
	}
	return n
}

func countNear(words []string, w string) int {
	n := 0
	for _, x := range words {
		if near(w, x) {
			n++
		}
	}
	return n
}

// near: a word of 4 letters or more may be one letter off (two from 7), against a guide word or its start.
func near(a, b string) bool {
	ra, rb := []rune(a), []rune(b)
	if len(ra) < 4 {
		return false
	}
	maxd := 1
	if len(ra) >= 7 {
		maxd = 2
	}
	if osa(ra, rb) <= maxd {
		return true
	}
	return len(rb) > len(ra) && osa(ra, rb[:len(ra)]) <= maxd
}

// osa is the edit distance with swapped neighbours counting as one (optimal string alignment).
func osa(a, b []rune) int {
	d := make([][]int, len(a)+1)
	for i := range d {
		d[i] = make([]int, len(b)+1)
		d[i][0] = i
	}
	for j := range d[0] {
		d[0][j] = j
	}
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			c := 1
			if a[i-1] == b[j-1] {
				c = 0
			}
			d[i][j] = min(d[i-1][j]+1, d[i][j-1]+1, d[i-1][j-1]+c)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				d[i][j] = min(d[i][j], d[i-2][j-2]+1)
			}
		}
	}
	return d[len(a)][len(b)]
}

// Search returns the guides in list that match q, best first. When no guide has every word, it returns the guides
// with the most of them.
func Search(list []*Guide, q string) []*Guide {
	words := Query(q)
	type hit struct {
		g *Guide
		s int
	}
	var hits []hit
	for pass := 0; pass < 2 && len(hits) == 0; pass++ {
		for _, g := range list {
			if s := g.Score(words, pass == 1); s > 0 {
				hits = append(hits, hit{g, s})
			}
		}
		if len(words) < 2 {
			break
		}
	}
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].s != hits[j].s {
			return hits[i].s > hits[j].s
		}
		return less(hits[i].g, hits[j].g)
	})
	out := make([]*Guide, len(hits))
	for i, h := range hits {
		out[i] = h.g
	}
	return out
}

// Entry is one guide in the search index sent to the browser, so search works as you type.
type Entry struct {
	Slug    string `json:"slug"`
	URL     string `json:"url"`
	Title   string `json:"title"`
	Summary string `json:"summary"`
	Section string `json:"section"`
	Label   string `json:"label"`
	Status  string `json:"status"`
	Text    string `json:"text"`
}

// Index builds the search index for list. url gives each guide's address.
func Index(list []*Guide, url func(*Guide) string) []Entry {
	out := make([]Entry, 0, len(list))
	for _, g := range list {
		out = append(out, Entry{Slug: g.Slug, URL: url(g), Title: g.Title, Summary: g.Summary, Section: g.Section,
			Label: SectionTitle(g.Lang, g.Section), Status: g.Status, Text: g.Text()})
	}
	return out
}
