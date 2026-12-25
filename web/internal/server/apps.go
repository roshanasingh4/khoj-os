package server

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// App is one launcher entry, /usr/share/khoj-os/apps.d/<id>.json (see docs/contracts.md).
type App struct {
	ID          string            `json:"id"`
	URL         string            `json:"url"`
	ShellPath   string            `json:"shell_path,omitempty"`
	Icon        string            `json:"icon,omitempty"`
	AppIcon     string            `json:"app_icon,omitempty"`
	Name        map[string]string `json:"name"`
	Description map[string]string `json:"description,omitempty"`
	Category    string            `json:"category,omitempty"`
	Offline     bool              `json:"offline"`
}

// apps reads the launcher entries. Bad files are skipped; the list is sorted by id.
func (s *Server) apps() []App {
	out := []App{}
	if s.cfg.AppsDir == "" {
		return out
	}
	names, _ := filepath.Glob(filepath.Join(s.cfg.AppsDir, "*.json"))
	for _, n := range names {
		b, err := os.ReadFile(n)
		if err != nil || len(b) > 64<<10 {
			continue
		}
		var a App
		if json.Unmarshal(b, &a) != nil || a.ID == "" || a.Name["en"] == "" {
			continue
		}
		// Only local addresses: the shell never links anywhere else.
		if !localURL(a.URL) || (a.ShellPath != "" && !strings.HasPrefix(a.ShellPath, "/")) {
			continue
		}
		if strings.HasPrefix(a.ShellPath, "//") {
			continue
		}
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func localURL(u string) bool {
	for _, p := range []string{"http://127.0.0.1:", "http://localhost:", "/"} {
		if strings.HasPrefix(u, p) && !strings.HasPrefix(u, "//") {
			return true
		}
	}
	return false
}
