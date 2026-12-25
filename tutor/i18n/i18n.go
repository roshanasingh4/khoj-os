// Package i18n holds the tutor's texts in every language: refusals, the companion refusal,
// the Tele-MANAS helpline, and the phrase lists used to spot distress, chit-chat and refusals.
//
// One file per language tag (en, hi, hi-Latn for Hinglish, mr, bn, ta, te, gu, kn), with
// flat "tutor.*" keys so the files can be merged into the shared OS catalogs (docs/i18n.md).
// The files are built into the binary; Load can overlay a directory of catalogs on top.
package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

//go:embed *.json
var files embed.FS

// Catalog is one language's texts.
type Catalog struct {
	Language string `json:"language"` // English name, used in the prompt ("Write in simple Tamil")
	Script   string `json:"script"`

	LanguageRule     string   `json:"tutor.language_rule"` // optional; generated from Language and Script
	Refusal          string   `json:"tutor.refusal"`       // has {class}
	Companion        string   `json:"tutor.companion"`
	Helpline         string   `json:"tutor.helpline"`
	RefusalMarkers   []string `json:"tutor.refusal_markers"`
	Distress         []string `json:"tutor.distress"`
	ChitChat         []string `json:"tutor.chit_chat"`
	CompanionPhrases []string `json:"tutor.companion_phrases"`
}

// overlay copies the fields that are set in o.
func (c *Catalog) overlay(o *Catalog) {
	set := func(dst *string, v string) {
		if v != "" {
			*dst = v
		}
	}
	set(&c.Language, o.Language)
	set(&c.Script, o.Script)
	set(&c.LanguageRule, o.LanguageRule)
	set(&c.Refusal, o.Refusal)
	set(&c.Companion, o.Companion)
	set(&c.Helpline, o.Helpline)
	list := func(dst *[]string, v []string) {
		if v != nil {
			*dst = v
		}
	}
	list(&c.RefusalMarkers, o.RefusalMarkers)
	list(&c.Distress, o.Distress)
	list(&c.ChitChat, o.ChitChat)
	list(&c.CompanionPhrases, o.CompanionPhrases)
}

// Load returns the built-in catalogs by tag. If dir is not empty, a <tag>.json file there
// overrides the "tutor.*" keys it sets (other keys in a shared catalog are ignored).
func Load(dir string) (map[string]*Catalog, error) {
	out := map[string]*Catalog{}
	entries, err := files.ReadDir(".")
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		tag := strings.TrimSuffix(e.Name(), ".json")
		b, err := files.ReadFile(e.Name())
		if err != nil {
			return nil, err
		}
		var c Catalog
		if err := json.Unmarshal(b, &c); err != nil {
			return nil, fmt.Errorf("i18n/%s: %w", e.Name(), err)
		}
		out[tag] = &c
	}
	if dir == "" {
		return out, nil
	}
	for tag, c := range out {
		b, err := os.ReadFile(filepath.Join(dir, tag+".json"))
		if err != nil {
			continue
		}
		var o Catalog
		if err := json.Unmarshal(b, &o); err != nil {
			return nil, fmt.Errorf("%s/%s.json: %w", dir, tag, err)
		}
		c.overlay(&o)
	}
	return out, nil
}

// Tags lists the built-in language tags.
func Tags() []string {
	cs, _ := Load("")
	var t []string
	for k := range cs {
		t = append(t, k)
	}
	sort.Strings(t)
	return t
}
