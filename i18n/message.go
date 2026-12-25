package i18n

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// Args are the values for a message's placeholders.
type Args map[string]any

// part is one piece of a parsed message: literal text, "#", or an argument.
type part struct {
	text    string
	kind    string // "" text, "#", "arg", "number", "date", "time", "plural", "selectordinal", "select"
	name    string
	style   string
	offset  float64
	options map[string][]part
}

type parser struct {
	s string
	i int
}

func (p *parser) fail(m string) error { return fmt.Errorf("%s at %d in %q", m, p.i, p.s) }

func (p *parser) ws() {
	for p.i < len(p.s) && (p.s[p.i] == ' ' || p.s[p.i] == '\t' || p.s[p.i] == '\n' || p.s[p.i] == '\r') {
		p.i++
	}
}

func (p *parser) ident() (string, error) {
	p.ws()
	start := p.i
	for p.i < len(p.s) {
		r := rune(p.s[p.i])
		if r >= 0x80 || unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '.' || r == '-' {
			p.i++
			continue
		}
		break
	}
	if start == p.i {
		return "", p.fail("expected a name")
	}
	return p.s[start:p.i], nil
}

// Parse checks a message's syntax and returns its parts.
func Parse(msg string) ([]part, error) {
	p := &parser{s: msg}
	out, err := p.parts(false, 0)
	if err != nil {
		return nil, err
	}
	if p.i < len(p.s) {
		return nil, p.fail("unmatched }")
	}
	return out, nil
}

func (p *parser) parts(inPlural bool, depth int) ([]part, error) {
	var out []part
	var text strings.Builder
	flush := func() {
		if text.Len() > 0 {
			out = append(out, part{text: text.String()})
			text.Reset()
		}
	}
	for p.i < len(p.s) {
		c := p.s[p.i]
		switch {
		case c == '\'':
			if p.i+1 < len(p.s) && p.s[p.i+1] == '\'' {
				text.WriteByte('\'')
				p.i += 2
				continue
			}
			if p.i+1 < len(p.s) && (p.s[p.i+1] == '{' || p.s[p.i+1] == '}' || (inPlural && p.s[p.i+1] == '#')) {
				p.i++
				for p.i < len(p.s) {
					if p.s[p.i] == '\'' {
						if p.i+1 < len(p.s) && p.s[p.i+1] == '\'' {
							text.WriteByte('\'')
							p.i += 2
							continue
						}
						p.i++
						break
					}
					text.WriteByte(p.s[p.i])
					p.i++
				}
				continue
			}
			text.WriteByte(c)
			p.i++
		case c == '}':
			if depth == 0 {
				return nil, p.fail("unmatched }")
			}
			flush()
			return out, nil
		case c == '#' && inPlural:
			flush()
			out = append(out, part{kind: "#"})
			p.i++
		case c == '{':
			flush()
			p.i++
			a, err := p.arg(depth, inPlural)
			if err != nil {
				return nil, err
			}
			out = append(out, a)
		default:
			text.WriteByte(c)
			p.i++
		}
	}
	flush()
	return out, nil
}

func (p *parser) arg(depth int, inPlural bool) (part, error) {
	name, err := p.ident()
	if err != nil {
		return part{}, err
	}
	p.ws()
	if p.i < len(p.s) && p.s[p.i] == '}' {
		p.i++
		return part{kind: "arg", name: name}, nil
	}
	if p.i >= len(p.s) || p.s[p.i] != ',' {
		return part{}, p.fail("expected , or }")
	}
	p.i++
	kind, err := p.ident()
	if err != nil {
		return part{}, err
	}
	p.ws()
	switch kind {
	case "number", "date", "time":
		a := part{kind: kind, name: name}
		if p.i < len(p.s) && p.s[p.i] == ',' {
			p.i++
			if a.style, err = p.ident(); err != nil {
				return part{}, err
			}
			p.ws()
		}
		if p.i >= len(p.s) || p.s[p.i] != '}' {
			return part{}, p.fail("expected }")
		}
		p.i++
		return a, nil
	case "plural", "selectordinal", "select":
	default:
		return part{}, p.fail("unknown argument type " + kind)
	}
	if p.i >= len(p.s) || p.s[p.i] != ',' {
		return part{}, p.fail("expected ,")
	}
	p.i++
	a := part{kind: kind, name: name, options: map[string][]part{}}
	for {
		p.ws()
		if p.i >= len(p.s) {
			return part{}, p.fail("unclosed {")
		}
		if p.s[p.i] == '}' {
			p.i++
			break
		}
		var key string
		if kind != "select" && strings.HasPrefix(p.s[p.i:], "offset:") {
			p.i += 7
			p.ws()
			start := p.i
			for p.i < len(p.s) && p.s[p.i] >= '0' && p.s[p.i] <= '9' {
				p.i++
			}
			a.offset, _ = strconv.ParseFloat(p.s[start:p.i], 64)
			continue
		}
		if p.s[p.i] == '=' {
			p.i++
			start := p.i
			for p.i < len(p.s) && p.s[p.i] >= '0' && p.s[p.i] <= '9' {
				p.i++
			}
			key = "=" + p.s[start:p.i]
		} else if key, err = p.ident(); err != nil {
			return part{}, err
		}
		p.ws()
		if p.i >= len(p.s) || p.s[p.i] != '{' {
			return part{}, p.fail("expected { after " + key)
		}
		p.i++
		opt, err := p.parts(kind != "select" || inPlural, depth+1)
		if err != nil {
			return part{}, err
		}
		if p.i >= len(p.s) || p.s[p.i] != '}' {
			return part{}, p.fail("unclosed option")
		}
		p.i++
		a.options[key] = opt
	}
	if _, ok := a.options["other"]; !ok {
		return part{}, p.fail(kind + ` needs an "other" option`)
	}
	return a, nil
}

// Placeholders returns the argument names a message uses, each with its kinds ("arg", "number", "plural", ...),
// sorted, e.g. {"count": ["plural"]}. CI compares these across locales.
func Placeholders(msg string) (map[string][]string, error) {
	parts, err := Parse(msg)
	if err != nil {
		return nil, err
	}
	seen := map[string]map[string]bool{}
	var walk func([]part)
	walk = func(ps []part) {
		for _, p := range ps {
			if p.kind == "" || p.kind == "#" {
				continue
			}
			k := p.kind
			if k == "selectordinal" {
				k = "plural"
			}
			if seen[p.name] == nil {
				seen[p.name] = map[string]bool{}
			}
			seen[p.name][k] = true
			for _, o := range p.options {
				walk(o)
			}
		}
	}
	walk(parts)
	out := map[string][]string{}
	for n, ks := range seen {
		for k := range ks {
			out[n] = append(out[n], k)
		}
		sort.Strings(out[n])
	}
	return out, nil
}

// Format fills a message for a locale. Missing values become "". Bad syntax returns the message unchanged.
func Format(locale, msg string, args Args) string {
	parts, err := Parse(msg)
	if err != nil {
		return msg
	}
	var b strings.Builder
	render(&b, Normalize(locale), parts, args, math.NaN())
	return b.String()
}

func render(b *strings.Builder, loc string, parts []part, args Args, num float64) {
	for _, p := range parts {
		switch p.kind {
		case "":
			b.WriteString(p.text)
		case "#":
			if !math.IsNaN(num) {
				b.WriteString(formatNumber(num, ""))
			}
		case "arg":
			switch v := args[p.name].(type) {
			case nil:
			case string:
				b.WriteString(v)
			default:
				if f, ok := toFloat(v); ok {
					b.WriteString(formatNumber(f, ""))
				} else {
					fmt.Fprint(b, v)
				}
			}
		case "number":
			if f, ok := toFloat(args[p.name]); ok {
				b.WriteString(formatNumber(f, p.style))
			}
		case "date", "time":
			if t, ok := args[p.name].(time.Time); ok {
				b.WriteString(formatTime(loc, p.kind, p.style, t))
			}
		case "select":
			key := ""
			if v := args[p.name]; v != nil {
				key = fmt.Sprint(v)
			}
			opt, ok := p.options[key]
			if !ok {
				opt = p.options["other"]
			}
			render(b, loc, opt, args, num)
		default: // plural, selectordinal
			f, _ := toFloat(args[p.name])
			if opt, ok := p.options["="+strconv.FormatFloat(f, 'f', -1, 64)]; ok {
				render(b, loc, opt, args, f-p.offset)
				continue
			}
			var cat string
			if p.kind == "plural" {
				cat = PluralCategory(loc, f-p.offset)
			} else {
				cat = OrdinalCategory(loc, f-p.offset)
			}
			opt, ok := p.options[cat]
			if !ok {
				opt = p.options["other"]
			}
			render(b, loc, opt, args, f-p.offset)
		}
	}
}

func toFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case int:
		return float64(n), true
	case int8:
		return float64(n), true
	case int16:
		return float64(n), true
	case int32:
		return float64(n), true
	case int64:
		return float64(n), true
	case uint:
		return float64(n), true
	case uint8:
		return float64(n), true
	case uint16:
		return float64(n), true
	case uint32:
		return float64(n), true
	case uint64:
		return float64(n), true
	case float32:
		return float64(n), true
	case float64:
		return n, true
	case string:
		f, err := strconv.ParseFloat(n, 64)
		return f, err == nil
	}
	return 0, false
}

// formatNumber writes Latin digits with Indian grouping (12,34,567), as every Khoj screen does.
func formatNumber(f float64, style string) string {
	suffix := ""
	switch style {
	case "integer":
		f = math.Round(f)
	case "percent":
		f, suffix = math.Round(f*100), "%"
	}
	neg := f < 0
	if neg {
		f = -f
	}
	s := strconv.FormatFloat(f, 'f', -1, 64)
	if i := strings.IndexByte(s, '.'); i >= 0 && len(s)-i > 4 {
		s = strconv.FormatFloat(f, 'f', 3, 64)
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	intPart, frac := s, ""
	if i := strings.IndexByte(s, '.'); i >= 0 {
		intPart, frac = s[:i], s[i:]
	}
	if len(intPart) > 3 {
		head, tail := intPart[:len(intPart)-3], intPart[len(intPart)-3:]
		var groups []string
		for len(head) > 2 {
			groups = append([]string{head[len(head)-2:]}, groups...)
			head = head[:len(head)-2]
		}
		if head != "" {
			groups = append([]string{head}, groups...)
		}
		intPart = strings.Join(append(groups, tail), ",")
	}
	if neg {
		intPart = "-" + intPart
	}
	return intPart + frac + suffix
}

// formatTime is deliberately plain: day month-number year and 24-hour-free h:mm with am/pm, Latin digits.
// Screens that need month names should pass them in as strings from their own catalog.
func formatTime(_ string, kind, style string, t time.Time) string {
	if kind == "time" {
		return t.Format("3:04 pm")
	}
	if style == "short" {
		return t.Format("2/1/06")
	}
	return t.Format("2/1/2006")
}
