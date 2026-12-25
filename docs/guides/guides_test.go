package guides

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// The embedded guides load, and every check in Check passes: Hindi for every English guide, the same structure in
// both, screenshots listed in shots.tsv and links that resolve.
func TestEmbeddedGuides(t *testing.T) {
	l, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	for _, lang := range Languages {
		list := l.List(lang, nil)
		if len(list) < 30 {
			t.Fatalf("%s: %d guides", lang, len(list))
		}
		for _, g := range list {
			if g.Steps() == 0 && g.Section != "students" && g.Slug != "helplines" {
				t.Errorf("%s/%s: no numbered steps", lang, g.Slug)
			}
			body := string(g.HTML(RenderOptions{GuideURL: func(s string) string { return "/help/" + s }}))
			if strings.Contains(body, "<script") || strings.Contains(body, " style=") || strings.Contains(body, " onclick") {
				t.Errorf("%s/%s: unsafe HTML", lang, g.Slug)
			}
		}
	}
	for _, s := range Sections {
		if SectionTitle("hi", s) == SectionTitle("en", s) {
			t.Errorf("section %s has no Hindi title", s)
		}
	}
}

func lib(t *testing.T, files map[string]string) (*Library, error) {
	t.Helper()
	fsys := fstest.MapFS{"shots.tsv": {Data: []byte("a\t-\t-\n")}}
	for k, v := range files {
		fsys[k] = &fstest.MapFile{Data: []byte(v)}
	}
	return Load(fsys)
}

const head = "---\ntitle: T\nsummary: S\nsection: parents\norder: 1\nstatus: ready\n---\n\n"

func TestChecks(t *testing.T) {
	ok := head + "1. Tap [[Save]].\n\n   ![The page](shot:a)\n"
	if _, err := lib(t, map[string]string{"en/x.md": ok, "hi/x.md": ok}); err != nil {
		t.Fatal(err)
	}
	for name, files := range map[string]map[string]string{
		"no Hindi":          {"en/x.md": ok},
		"other screenshots": {"en/x.md": ok, "hi/x.md": head + "1. Tap.\n"},
		"unknown shot":      {"en/x.md": head + "![p](shot:b)\n", "hi/x.md": head + "![p](shot:b)\n"},
		"broken link":       {"en/x.md": head + "See [y](y).\n", "hi/x.md": head + "See [y](y).\n"},
		"raw HTML":          {"en/x.md": head + "<b>x</b>\n", "hi/x.md": head + "<b>x</b>\n"},
		"other status":      {"en/x.md": ok, "hi/x.md": strings.Replace(ok, "ready", "planned", 1)},
		"title heading":     {"en/x.md": head + "# Title\n", "hi/x.md": head + "# Title\n"},
		"em dash":           {"en/x.md": head + "a — b\n", "hi/x.md": head + "a — b\n"},
		"bad link scheme":   {"en/x.md": head + "[a](javascript:x)\n", "hi/x.md": head + "[a](javascript:x)\n"},
	} {
		if _, err := lib(t, files); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestRender(t *testing.T) {
	src := head + "Intro with `code` and **bold <i>**.\n\n## First\n\n1. Tap [[Save rules]].\n\n   ![Caption](shot:a)\n\n" +
		"2. Then this:\n\n   - one\n   - two\n\n> [!tip]\n> A tip.\n\n```sh\necho '<x>'\n```\n\n[Out](https://example.org/a?b=1) and [here](#s1).\n"
	g, err := Parse("en", "x", src)
	if err != nil {
		t.Fatal(err)
	}
	if g.Steps() != 2 || len(g.Shots()) != 1 || len(g.Headings()) != 1 {
		t.Fatalf("steps %d, shots %v, headings %v", g.Steps(), g.Shots(), g.Headings())
	}
	out := string(g.HTML(RenderOptions{ShotURL: func(string) string { return "" }}))
	for _, want := range []string{
		"<code>code</code>", "<strong>bold &lt;i&gt;</strong>", `<h2 id="s1">First</h2>`, `<ol class="steps">`,
		`<span class="ui">Save rules</span>`, "<!-- shot-missing ", "<ul>\n<li>one</li>", `callout-tip`,
		`<pre class="code"><code>echo &#39;&lt;x&gt;&#39;</code></pre>`, `href="https://example.org/a?b=1"`, `href="#s1"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	real := string(g.HTML(RenderOptions{ShotURL: func(id string) string { return "/shots/" + id + ".png" }}))
	if !strings.Contains(real, `<img src="/shots/a.png" alt="Caption"`) {
		t.Errorf("no screenshot image in\n%s", real)
	}
}

func TestSearch(t *testing.T) {
	l, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ lang, q string }{{"en", "wi-fi"}, {"en", "wifi"}, {"hi", "वाई-फ़ाई"}} {
		lang, q := c.lang, c.q
		hits := Search(l.List(lang, nil), q)
		if len(hits) == 0 || hits[0].Slug != "no-wifi" {
			t.Errorf("%s: %q finds %v first", lang, q, hits)
		}
	}
	if len(Search(l.List("en", nil), "zzzz")) != 0 {
		t.Error("nonsense matches")
	}
	// Typos, Hinglish and words that mean the same.
	for _, c := range []struct{ lang, q, want string }{
		{"en", "pin bhool gaya", "forgotten-pin"}, {"en", "forgoten pin", "forgotten-pin"}, {"hi", "pin bhool gaya", "forgotten-pin"},
		{"en", "how do i link", "link-a-computer"},
	} {
		hits := Search(l.List(c.lang, nil), c.q)
		if len(hits) == 0 || hits[0].Slug != c.want {
			t.Errorf("%s: %q finds %s first, want %s", c.lang, c.q, slugs(hits), c.want)
		}
	}
	// Hinglish "kitab" finds the books guides near the top (several have "books" in the title).
	if hits := slugs(Search(l.List("en", nil), "kitab")); len(hits) < 3 || !slices.Contains(hits[:3], "books") {
		t.Errorf(`"kitab" finds %s`, hits)
	}
}

func slugs(gs []*Guide) []string {
	out := make([]string, len(gs))
	for i, g := range gs {
		out[i] = g.Slug
	}
	return out
}

// A locale may have only some guides: the rest come from its fallback language, with a note in the language shown.
func TestLocales(t *testing.T) {
	// Only the built-in English and Hindi labels: the translators' labels.tsv files change as they work.
	saved := labels
	labels = map[string]map[string]string{"en": saved["en"], "hi": saved["hi"]}
	defer func() { labels = saved }()
	ok := head + "1. Tap [[Save]].\n\n   ![The page](shot:a)\n"
	mr := strings.Replace(ok, "title: T", "title: मराठी", 1)
	l, err := lib(t, map[string]string{"en/x.md": ok, "hi/x.md": ok, "en/y.md": ok, "hi/y.md": ok, "mr/x.md": mr})
	if err != nil {
		t.Fatal(err)
	}
	if g := l.Resolve("mr", "x"); g == nil || g.Lang != "mr" {
		t.Errorf("mr/x: %+v", g)
	}
	if g := l.Resolve("mr", "y"); g == nil || g.Lang != "hi" {
		t.Errorf("mr/y should fall back to Hindi: %+v", g)
	}
	if g := l.Resolve("ta", "y"); g == nil || g.Lang != "en" {
		t.Errorf("ta/y should fall back to English: %+v", g)
	}
	if n := len(l.List("ta", nil)); n != 2 {
		t.Errorf("ta lists %d guides", n)
	}
	if g := l.Resolve("xx", "x"); g == nil || g.Lang != "en" {
		t.Errorf("an unknown language is English: %+v", g)
	}
	if note := FallbackNote("mr", "hi"); !strings.Contains(note, "मराठी") || !strings.Contains(note, "हिंदी") {
		t.Errorf("note %q", note)
	}
	if note := FallbackNote("ta", "en"); note != "This guide is not in Tamil yet, so it is shown in English." {
		t.Errorf("note %q", note)
	}
	if Label("mr", "section.parents") != Label("hi", "section.parents") || Label("ta", "status.early") != Label("en", "status.early") {
		t.Error("labels do not fall back")
	}
	if StepsLabel("en", 3) != "3 steps" || StepsLabel("hi", 0) != "" {
		t.Errorf("steps label %q", StepsLabel("en", 3))
	}
	for name, files := range map[string]map[string]string{
		"no English":   {"en/x.md": ok, "hi/x.md": ok, "mr/z.md": ok},
		"other steps":  {"en/x.md": ok, "hi/x.md": ok, "mr/x.md": head + "Text.\n"},
		"other status": {"en/x.md": ok, "hi/x.md": ok, "mr/x.md": strings.Replace(ok, "ready", "early", 1)},
		"broken link":  {"en/x.md": ok, "hi/x.md": ok, "mr/x.md": ok + "\n[y](y)\n"},
	} {
		if _, err := lib(t, files); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if err := loadLabels(fstest.MapFS{"mr/labels.tsv": {Data: []byte("no tab here\n")}}, "mr"); err == nil {
		t.Error("a label line without a tab loads")
	}
	if err := loadLabels(fstest.MapFS{"ta/labels.tsv": {Data: []byte("fallback\t{lang} {shown}\n")}}, "ta"); err != nil {
		t.Fatal(err)
	}
	if note := FallbackNote("ta", "en"); note != "தமிழ் English" {
		t.Errorf("a locale's own note: %q", note)
	}
}

// The embedded library lists every guide in every locale, translated or not.
func TestEmbeddedLocales(t *testing.T) {
	l, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	for _, lang := range Locales {
		if a, b := len(l.List(lang, nil)), len(l.List("en", nil)); a != b {
			t.Errorf("%s lists %d guides, English %d", lang, a, b)
		}
	}
}
