package tutor

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

// Manifest pins llama.cpp and the model files. It lives in the repo as tutor/models.json
// and is installed as /usr/share/khoj-tutor/models.json. The weights are never in the repo.
type Manifest struct {
	LlamaCpp struct {
		Repo   string `json:"repo"`
		Tag    string `json:"tag"`
		Commit string `json:"commit"`
	} `json:"llama_cpp"`
	// Models are in order of preference: the first one that fits the PC is used.
	Models []Model `json:"models"`
}

// Model is one GGUF file pinned by Hugging Face revision and sha256.
type Model struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Repo      string `json:"repo"`
	Revision  string `json:"revision"`
	File      string `json:"file"`
	SHA256    string `json:"sha256"`
	Size      int64  `json:"size"`
	MinRAMMiB int64  `json:"min_ram_mib"`
	Ctx       int    `json:"ctx"`
	License   string `json:"license"`
}

var (
	hex40 = regexp.MustCompile(`^[0-9a-f]{40}$`)
	hex64 = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// LoadManifest reads and checks a manifest file.
func LoadManifest(path string) (*Manifest, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var m Manifest
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if len(m.Models) == 0 {
		return nil, fmt.Errorf("%s: no models", path)
	}
	seen := map[string]bool{}
	for _, md := range m.Models {
		switch {
		case md.ID == "" || seen[md.ID]:
			return nil, fmt.Errorf("%s: missing or repeated model id %q", path, md.ID)
		case md.File == "" || filepath.Base(md.File) != md.File:
			return nil, fmt.Errorf("%s: model %s: bad file name", path, md.ID)
		case !hex40.MatchString(md.Revision):
			return nil, fmt.Errorf("%s: model %s: revision must be a full commit hash", path, md.ID)
		case !hex64.MatchString(md.SHA256):
			return nil, fmt.Errorf("%s: model %s: bad sha256", path, md.ID)
		case md.Size <= 0:
			return nil, fmt.Errorf("%s: model %s: bad size", path, md.ID)
		}
		seen[md.ID] = true
	}
	return &m, nil
}

// Installed returns the models whose files are present in dir, in preference order.
func (m *Manifest) Installed(dir string) []Model {
	var out []Model
	for _, md := range m.Models {
		if st, err := os.Stat(filepath.Join(dir, md.File)); err == nil && st.Mode().IsRegular() {
			out = append(out, md)
		}
	}
	return out
}

// loadHeadroomMiB is the memory needed beyond the weights: KV cache (q8_0, 4096 tokens),
// compute buffers and the process itself.
const loadHeadroomMiB = 768

// Choose picks the model to load. override (a model id) wins if it is installed.
// Otherwise the first installed model whose min_ram_mib fits the total RAM is used, and a
// model is also skipped when the memory available right now cannot hold it. The last
// installed model is always the fallback.
func (m *Manifest) Choose(dir string, totalMiB, availMiB int64, override string) (*Model, string, error) {
	inst := m.Installed(dir)
	if len(inst) == 0 {
		return nil, "", fmt.Errorf("no model files in %s", dir)
	}
	if override != "" {
		for i := range inst {
			if inst[i].ID == override {
				return &inst[i], filepath.Join(dir, inst[i].File), nil
			}
		}
		return nil, "", fmt.Errorf("model %q is not installed in %s", override, dir)
	}
	for i := range inst {
		md := &inst[i]
		fitsTotal := totalMiB <= 0 || totalMiB >= md.MinRAMMiB
		fitsNow := availMiB <= 0 || availMiB >= md.Size/(1<<20)+loadHeadroomMiB
		if (fitsTotal && fitsNow) || i == len(inst)-1 {
			return md, filepath.Join(dir, md.File), nil
		}
	}
	panic("unreachable")
}
