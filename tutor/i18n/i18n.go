// Package i18n embeds the tutor's catalogs (tutor/i18n/<locale>.json, the shared format in
// docs/i18n.md) and loads them with the shared Go package. The tutor's texts are the
// refusal, the companion refusal and the Tele-MANAS helpline. Its phrase lists (distress,
// chit-chat, companion requests, refusal markers) are single strings separated by "|".
// Keys ending in ".latn" are the same texts for a student who types the language in English
// letters (in hi.json: Hinglish).
package i18n

import (
	"embed"
	"os"

	khoj "github.com/roshanasingh4/khoj-os/i18n"
)

//go:embed *.json
var files embed.FS

// Load returns the built-in catalogs, or the catalogs in dir (which must have en.json) when
// dir is set. The fallback chain follows docs/i18n.md (KHOJ_I18N_FALLBACK can change it).
func Load(dir string) (*khoj.Bundle, error) {
	if dir != "" {
		return khoj.Load(os.DirFS(dir), ".", khoj.Options{})
	}
	return khoj.Load(files, ".", khoj.Options{})
}
