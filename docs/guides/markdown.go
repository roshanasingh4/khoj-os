package guides

import (
	"errors"
	"fmt"
	"html"
	"html/template"
	"regexp"
	"strconv"
	"strings"
)

// The guides use a small, strict part of Markdown (README.md): ## and ### headings, paragraphs, numbered steps,
// bullet lists, callouts (> [!tip], > [!note], > [!warning]), screenshots (![caption](shot:id) on a line of its
// own), ``` code blocks, **bold**, `code`, [[Button label]] and links to other guides ([text](slug)) or to https:// pages. There
// is no raw HTML: everything is escaped, so a guide cannot break the page or its security policy.

type blockKind int

const (
	bPara blockKind = iota
	bHeading
	bSteps
	bList
	bCallout
	bShot
	bCode
)

type block struct {
	kind     blockKind
	level    int    // headings: 2 or 3
	text     string // paragraph or heading text, or a screenshot's caption, as inline Markdown
	id       string // a screenshot's id
	callout  string // tip, note or warning
	items    [][]block
	children []block
}

var (
	reOrdered = regexp.MustCompile(`^(\d{1,2})\. +(.*)$`)
	reBullet  = regexp.MustCompile(`^- +(.*)$`)
	reShot    = regexp.MustCompile(`^!\[([^\]]+)\]\(shot:([a-z0-9-]+)\)$`)
	reCallout = regexp.MustCompile(`^\[!(tip|note|warning)\]$`)
	reTarget  = regexp.MustCompile(`^([a-z0-9]+(?:-[a-z0-9]+)*)?(#[a-z0-9-]+)?$`)
)

func indented(l string) bool { return strings.HasPrefix(l, "  ") || strings.HasPrefix(l, "\t") }

func dedent(l string) string {
	if strings.HasPrefix(l, "\t") {
		return l[1:]
	}
	for i := 0; i < 3 && strings.HasPrefix(l, " "); i++ {
		l = l[1:]
	}
	return l
}

func parseBlocks(lines []string, depth int) ([]block, error) {
	var out []block
	var para []string
	flush := func() {
		if len(para) > 0 {
			out = append(out, block{kind: bPara, text: strings.Join(para, " ")})
			para = nil
		}
	}
	for i := 0; i < len(lines); {
		line := strings.TrimRight(lines[i], " \t")
		trimmed := strings.TrimSpace(line)
		switch {
		case trimmed == "":
			flush()
			i++
		case indented(line):
			return nil, fmt.Errorf("%q: indent a line only to continue a step or list item", trimmed)
		case strings.HasPrefix(trimmed, "```"):
			flush()
			var code []string
			i++
			for i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), "```") {
				code = append(code, lines[i])
				i++
			}
			if i == len(lines) {
				return nil, errors.New("a code block with no closing ```")
			}
			i++
			out = append(out, block{kind: bCode, text: strings.Join(code, "\n")})
		case strings.HasPrefix(line, "#"):
			flush()
			level := len(line) - len(strings.TrimLeft(line, "#"))
			text := strings.TrimSpace(line[level:])
			if level < 2 || level > 3 || text == "" || line[level] != ' ' {
				return nil, fmt.Errorf("%q: use ## or ### headings; the title comes from the front matter", trimmed)
			}
			if depth > 0 {
				return nil, fmt.Errorf("%q: no headings inside steps, lists or callouts", trimmed)
			}
			out = append(out, block{kind: bHeading, level: level, text: text})
			i++
		case strings.HasPrefix(line, ">"):
			flush()
			var body []string
			for i < len(lines) && strings.HasPrefix(lines[i], ">") {
				body = append(body, strings.TrimPrefix(strings.TrimPrefix(lines[i], ">"), " "))
				i++
			}
			kind := "note"
			if m := reCallout.FindStringSubmatch(strings.TrimSpace(body[0])); m != nil {
				kind, body = m[1], body[1:]
			}
			children, err := parseBlocks(body, depth+1)
			if err != nil {
				return nil, err
			}
			if len(children) == 0 {
				return nil, errors.New("an empty callout")
			}
			out = append(out, block{kind: bCallout, callout: kind, children: children})
		case reShot.MatchString(trimmed):
			flush()
			m := reShot.FindStringSubmatch(trimmed)
			out = append(out, block{kind: bShot, text: m[1], id: m[2]})
			i++
		case strings.HasPrefix(trimmed, "!["):
			return nil, fmt.Errorf("%q: pictures are screenshots, ![caption](shot:id), on a line of their own", trimmed)
		case reOrdered.MatchString(line) || reBullet.MatchString(line):
			flush()
			ordered := reOrdered.MatchString(line)
			items, next, err := parseList(lines, i, ordered, depth)
			if err != nil {
				return nil, err
			}
			kind := bList
			if ordered {
				kind = bSteps
			}
			out = append(out, block{kind: kind, items: items})
			i = next
		case strings.HasPrefix(trimmed, "<"):
			return nil, fmt.Errorf("%q: no HTML in guides", trimmed)
		default:
			para = append(para, trimmed)
			i++
		}
	}
	flush()
	return out, nil
}

// parseList reads list items from lines[i]. An item goes on over lines indented by at least two spaces, including
// after a blank line; a line that is not indented ends it.
func parseList(lines []string, i int, ordered bool, depth int) ([][]block, int, error) {
	first := func(l string) (string, bool) {
		if ordered {
			if m := reOrdered.FindStringSubmatch(l); m != nil {
				return m[2], true
			}
		} else if m := reBullet.FindStringSubmatch(l); m != nil {
			return m[1], true
		}
		return "", false
	}
	var items [][]block
	for i < len(lines) {
		text, ok := first(strings.TrimRight(lines[i], " \t"))
		if !ok {
			break
		}
		body := []string{text}
		i++
		for i < len(lines) {
			l := lines[i]
			if strings.TrimSpace(l) == "" {
				j := i
				for j < len(lines) && strings.TrimSpace(lines[j]) == "" {
					j++
				}
				if j < len(lines) && indented(lines[j]) {
					body = append(body, "")
					i++
					continue
				}
				break
			}
			if !indented(l) {
				break
			}
			body = append(body, dedent(l))
			i++
		}
		children, err := parseBlocks(body, depth+1)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, children)
		j := i
		for j < len(lines) && strings.TrimSpace(lines[j]) == "" {
			j++
		}
		if j < len(lines) {
			if _, ok := first(strings.TrimRight(lines[j], " \t")); ok {
				i = j
				continue
			}
		}
		break
	}
	return items, i, nil
}

// RenderOptions say where links and screenshots point.
type RenderOptions struct {
	// GuideURL returns the address of another guide in the same language.
	GuideURL func(slug string) string
	// ShotURL returns the address of a screenshot, or "" when there is none yet (the step is shown without it).
	ShotURL func(id string) string
}

// Heading is a section of a guide, for the "On this page" list.
type Heading struct {
	ID   string
	Text string
}

// Headings returns the guide's ## headings.
func (g *Guide) Headings() []Heading {
	var out []Heading
	n := 0
	for _, b := range g.blocks {
		if b.kind == bHeading {
			n++
			if b.level == 2 {
				r := &renderer{lang: g.Lang, plain: true}
				out = append(out, Heading{ID: "s" + strconv.Itoa(n), Text: r.inline(b.text)})
			}
		}
	}
	return out
}

// HTML renders the guide's body.
func (g *Guide) HTML(opt RenderOptions) template.HTML {
	r := &renderer{lang: g.Lang, opt: opt}
	r.blocks(g.blocks)
	// The input is escaped piece by piece by the renderer; nothing from a guide reaches the page unescaped.
	return template.HTML(r.b.String()) //nolint:gosec
}

type renderer struct {
	lang     string
	opt      RenderOptions
	plain    bool
	b        strings.Builder
	headings int
	links    []string
	shots    []string
	errs     []error
}

func esc(s string) string { return html.EscapeString(s) }

func (r *renderer) write(s ...string) {
	for _, x := range s {
		r.b.WriteString(x)
	}
}

func (r *renderer) blocks(bs []block) {
	for _, b := range bs {
		r.block(b)
	}
}

func (r *renderer) block(b block) {
	if r.plain {
		switch b.kind {
		case bPara, bHeading, bShot:
			r.write(r.inline(b.text), "\n")
		case bCode:
			r.write(b.text, "\n")
		}
		for _, it := range b.items {
			r.blocks(it)
		}
		r.blocks(b.children)
		return
	}
	switch b.kind {
	case bPara:
		r.write("<p>", r.inline(b.text), "</p>\n")
	case bHeading:
		r.headings++
		tag := "h" + strconv.Itoa(b.level)
		r.write("<", tag, ` id="s`, strconv.Itoa(r.headings), `">`, r.inline(b.text), "</", tag, ">\n")
	case bSteps:
		r.write(`<ol class="steps">`, "\n")
		for _, it := range b.items {
			r.write(`<li class="step"><div class="step-body">`)
			r.blocks(it)
			r.write("</div></li>\n")
		}
		r.write("</ol>\n")
	case bList:
		r.write("<ul>\n")
		for _, it := range b.items {
			r.write("<li>")
			if len(it) == 1 && it[0].kind == bPara {
				r.write(r.inline(it[0].text))
			} else {
				r.blocks(it)
			}
			r.write("</li>\n")
		}
		r.write("</ul>\n")
	case bCallout:
		r.write(`<aside class="callout callout-`, b.callout, `"><p class="callout-label">`, esc(Label(r.lang, "callout."+b.callout)), "</p>\n")
		r.blocks(b.children)
		r.write("</aside>\n")
	case bShot:
		r.shot(b)
	case bCode:
		r.write(`<pre class="code"><code>`, esc(b.text), "</code></pre>\n")
	}
}

func (r *renderer) shot(b block) {
	r.shots = append(r.shots, b.id)
	caption := r.inline(b.text)
	plainR := &renderer{lang: r.lang, plain: true}
	alt := esc(plainR.inline(b.text))
	url := ""
	if r.opt.ShotURL != nil {
		url = r.opt.ShotURL(b.id)
	}
	if url != "" {
		r.write(`<figure class="shot"><img src="`, esc(url), `" alt="`, alt, `" loading="lazy" decoding="async">`,
			"<figcaption>", caption, "</figcaption></figure>\n")
		return
	}
	// No picture yet: show nothing, so the step reads on its own. The comment lets reviews count what is missing.
	r.write("<!-- shot-missing ", esc(b.id), " -->\n")
}

// inline renders **bold**, `code`, [[Button]] and [links](target). In plain mode it returns the text only.
func (r *renderer) inline(s string) string {
	var b strings.Builder
	text := func(t string) {
		if r.plain {
			b.WriteString(t)
		} else {
			b.WriteString(esc(t))
		}
	}
	for len(s) > 0 {
		switch {
		case strings.HasPrefix(s, "`"):
			end := strings.Index(s[1:], "`")
			if end < 0 {
				r.errs = append(r.errs, fmt.Errorf("an unclosed ` in %q", s))
				text(s)
				return b.String()
			}
			if r.plain {
				b.WriteString(s[1 : 1+end])
			} else {
				b.WriteString("<code>" + esc(s[1:1+end]) + "</code>")
			}
			s = s[2+end:]
		case strings.HasPrefix(s, "**"):
			end := strings.Index(s[2:], "**")
			if end < 0 {
				r.errs = append(r.errs, fmt.Errorf("an unclosed ** in %q", s))
				text(s)
				return b.String()
			}
			inner := r.inline(s[2 : 2+end])
			if r.plain {
				b.WriteString(inner)
			} else {
				b.WriteString("<strong>" + inner + "</strong>")
			}
			s = s[4+end:]
		case strings.HasPrefix(s, "[["):
			end := strings.Index(s, "]]")
			if end < 0 {
				r.errs = append(r.errs, fmt.Errorf("an unclosed [[ in %q", s))
				text(s)
				return b.String()
			}
			label := s[2:end]
			if r.plain {
				b.WriteString(label)
			} else {
				b.WriteString(`<span class="ui">` + esc(label) + "</span>")
			}
			s = s[end+2:]
		case strings.HasPrefix(s, "["):
			mid := strings.Index(s, "](")
			if mid < 0 {
				text("[")
				s = s[1:]
				continue
			}
			end := strings.Index(s[mid:], ")")
			if end < 0 {
				r.errs = append(r.errs, fmt.Errorf("an unclosed link in %q", s))
				text(s)
				return b.String()
			}
			label, target := s[1:mid], s[mid+2:mid+end]
			s = s[mid+end+1:]
			b.WriteString(r.link(label, target))
		default:
			n := strings.IndexAny(s[1:], "`*[")
			if n < 0 {
				n = len(s)
			} else {
				n++
			}
			text(s[:n])
			s = s[n:]
		}
	}
	return b.String()
}

func (r *renderer) link(label, target string) string {
	inner := r.inline(label)
	if r.plain {
		return inner
	}
	if strings.HasPrefix(target, "https://") && !strings.ContainsAny(target, " \"'<>") {
		return `<a href="` + esc(target) + `" rel="noopener noreferrer">` + inner + "</a>"
	}
	m := reTarget.FindStringSubmatch(target)
	if m == nil || target == "" {
		r.errs = append(r.errs, fmt.Errorf("link %q: use a guide's file name without .md, #section or https://", target))
		return inner
	}
	slug, frag := m[1], m[2]
	href := frag
	if slug != "" {
		r.links = append(r.links, slug)
		if r.opt.GuideURL != nil {
			href = r.opt.GuideURL(slug) + frag
		} else {
			href = slug + frag
		}
	}
	return `<a href="` + esc(href) + `">` + inner + "</a>"
}

// --- Labels ---

var labels = map[string]map[string]string{
	"en": {
		"section.parents":               "For parents",
		"section.parents.intro":         "Link your child's computer, set its rules and see its time.",
		"section.teachers":              "For teachers",
		"section.teachers.intro":        "Use Khoj OS in a classroom: the hub for phones and exam mode.",
		"section.admins":                "For schools and advanced users",
		"section.admins.intro":          "Install Khoj OS on lab computers, keep them updated, protect them and set them up again.",
		"section.later":                 "Coming later",
		"section.later.intro":           "These are not in Khoj OS yet. Each guide says what you can do today.",
		"section.troubleshooting":       "Fix a problem",
		"section.troubleshooting.intro": "Short checks for the most common problems. These guides are also on every Khoj OS computer, for when there is no internet.",
		"section.students":              "For students",
		"section.students.intro":        "How to use your Khoj OS computer.",
		"status.ready":                  "",
		"status.early":                  "Early version",
		"status.planned":                "Coming later",
		"status.early.long":             "This works in the current development builds of Khoj OS. Some parts may change.",
		"status.planned.long":           "This is not in Khoj OS yet. This guide says what you can do today.",
		"callout.tip":                   "Tip",
		"callout.note":                  "Good to know",
		"callout.warning":               "Careful",
		"shot.missing":                  "Picture coming soon",
		"steps":                         "{n} steps",
		"steps.1":                       "1 step",
		"fallback":                      "This guide is not in {lang} yet, so it is shown in {shown}.",
	},
	"hi": {
		"section.parents":               "माता-पिता के लिए",
		"section.parents.intro":         "बच्चे का कंप्यूटर जोड़ें, उसके नियम तय करें और उसका समय देखें।",
		"section.teachers":              "शिक्षकों के लिए",
		"section.teachers.intro":        "कक्षा में Khoj OS चलाएँ: फ़ोन के लिए हब और परीक्षा मोड।",
		"section.admins":                "स्कूलों और जानकार यूज़र के लिए",
		"section.admins.intro":          "लैब के कंप्यूटरों पर Khoj OS लगाएँ, उन्हें अपडेट और सुरक्षित रखें, और फिर से सेट करें।",
		"section.later":                 "बाद में आएगा",
		"section.later.intro":           "ये अभी Khoj OS में नहीं हैं। हर गाइड बताती है कि आज आप क्या कर सकते हैं।",
		"section.troubleshooting":       "कोई दिक्कत ठीक करें",
		"section.troubleshooting.intro": "सबसे आम दिक्कतों के लिए छोटी जाँच। ये गाइड हर Khoj OS कंप्यूटर पर भी हैं, ताकि इंटरनेट न हो तब भी काम आएँ।",
		"section.students":              "छात्रों के लिए",
		"section.students.intro":        "अपना Khoj OS कंप्यूटर कैसे चलाएँ।",
		"status.ready":                  "",
		"status.early":                  "शुरुआती रूप",
		"status.planned":                "बाद में आएगा",
		"status.early.long":             "यह Khoj OS के अभी के डेवलपमेंट वर्शन में चलता है। कुछ बातें बदल सकती हैं।",
		"status.planned.long":           "यह अभी Khoj OS में नहीं है। यह गाइड बताती है कि आज आप क्या कर सकते हैं।",
		"callout.tip":                   "सुझाव",
		"callout.note":                  "जानने की बात",
		"callout.warning":               "ध्यान दें",
		"shot.missing":                  "तस्वीर जल्द आएगी",
		"steps":                         "{n} चरण",
		"steps.1":                       "1 चरण",
		"fallback":                      "यह गाइड अभी {lang} में नहीं है, इसलिए {shown} में दिखाई गई है।",
	},
}

// Label returns one of the guides' own labels in lang (sections, statuses, callouts), else in its fallback.
func Label(lang, key string) string {
	for _, l := range Chain(lang) {
		if v, ok := labels[l][key]; ok && v != "" {
			return v
		}
	}
	return labels["en"][key]
}

// SectionTitle returns a section's title in lang.
func SectionTitle(lang, section string) string { return Label(lang, "section."+section) }

// SectionIntro returns a section's one-line description in lang.
func SectionIntro(lang, section string) string { return Label(lang, "section."+section+".intro") }

// StepsLabel says how many steps a guide has, in lang, or "" when it has none.
func StepsLabel(lang string, n int) string {
	if n == 0 {
		return "" // a guide without numbered steps (helplines) shows no count
	}
	if n == 1 {
		return Label(lang, "steps.1")
	}
	return strings.ReplaceAll(Label(lang, "steps"), "{n}", strconv.Itoa(n))
}
