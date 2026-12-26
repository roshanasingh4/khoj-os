package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func TestChoosePlace(t *testing.T) {
	dir := t.TempDir()
	docs := filepath.Join(dir, "home", "Documents", "My Documents")
	myWork := filepath.Join(dir, "home", "My work")
	if err := os.MkdirAll(myWork, 0o700); err != nil {
		t.Fatal(err)
	}
	conf := filepath.Join(dir, "lab.conf")
	inMyWork := Place{Dir: filepath.Join(myWork, "My Documents"), Location: "My work/My Documents"}
	home := Place{Dir: docs, Location: "Documents/My Documents"}
	temp := Place{Dir: docs, Location: "Documents/My Documents", Temporary: true}
	for _, c := range []struct {
		name, conf string // conf "-": no lab.conf at all
		myWork     string
		want       Place
	}{
		{"no lab.conf", "-", myWork, home},
		{"lab mode off", "LAB_MODE=off\nMY_WORK=usb\n", myWork, home},
		{"lab mode on, My work on a USB stick", "LAB_MODE=on\nMY_WORK=usb\n", myWork, inMyWork},
		{"lab mode on, My work on the hub", "MY_WORK=hub\nLAB_MODE=on\nHUB_URL=http://10.0.0.2:8080\n", myWork, inMyWork},
		{"lab mode on, MY_WORK left out (khoj-lab's default, usb)", "LAB_MODE=on\n", myWork, inMyWork},
		{"lab mode on, a bad MY_WORK is usb", "LAB_MODE=on\nMY_WORK=cloud\n", myWork, inMyWork},
		{"quotes, spaces and CRLF as khoj-lab reads them", "LAB_MODE = \"yes\"\r\nMY_WORK='usb'\r\n", myWork, inMyWork},
		{"the last line wins", "LAB_MODE=on\nLAB_MODE=off\n", myWork, home},
		{"lab mode on, My work off: temporary", "LAB_MODE=on\nMY_WORK=off\n", myWork, temp},
		{"lab mode on, no My work folder: temporary", "LAB_MODE=1\nMY_WORK=usb\n", filepath.Join(dir, "missing"), temp},
	} {
		t.Run(c.name, func(t *testing.T) {
			os.Remove(conf)
			if c.conf != "-" {
				if err := os.WriteFile(conf, []byte(c.conf), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if got := choosePlace(docs, conf, c.myWork); got != c.want {
				t.Errorf("got %+v, want %+v", got, c.want)
			}
		})
	}
}

// In lab mode documents are saved in My work, and the listing says so.
func TestLabModeSavesInMyWork(t *testing.T) {
	dir := t.TempDir()
	www := filepath.Join(dir, "www")
	if err := os.MkdirAll(www, 0o755); err != nil {
		t.Fatal(err)
	}
	myWork := filepath.Join(dir, "home", "My work")
	if err := os.MkdirAll(myWork, 0o700); err != nil {
		t.Fatal(err)
	}
	conf := filepath.Join(dir, "lab.conf")
	if err := os.WriteFile(conf, []byte("LAB_MODE=on\nMY_WORK=usb\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	docs := filepath.Join(dir, "home", "Documents", "My Documents")
	p := choosePlace(docs, conf, myWork)
	s, err := New(Config{Root: www, Docs: p.Dir, Upstream: "http://127.0.0.1:1", Quota: 1 << 20,
		Location: p.Location, Temporary: p.Temporary})
	if err != nil {
		t.Fatal(err)
	}
	if w := do(s, http.MethodPut, "/api/docs/v1/files/photos/Photo.jpg", jpeg, nil); w.Code != http.StatusCreated {
		t.Fatalf("PUT: %d %s", w.Code, w.Body)
	}
	if _, err := os.Stat(filepath.Join(myWork, "My Documents", "photos", "Photo.jpg")); err != nil {
		t.Errorf("not saved in My work: %v", err)
	}
	if _, err := os.Stat(docs); err == nil {
		t.Errorf("the home's My Documents was made in lab mode")
	}
	w := do(s, http.MethodGet, "/api/docs/v1/files", nil, nil)
	var res struct {
		Location  string `json:"location"`
		Temporary *bool  `json:"temporary"`
		Files     []FileInfo
	}
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if res.Location != "My work/My Documents" || res.Temporary == nil || *res.Temporary || len(res.Files) != 1 {
		t.Errorf("listing: %s", w.Body)
	}
}

// Outside lab mode the listing is as before, and says the folder is kept.
func TestListingNotTemporary(t *testing.T) {
	s, _ := newTest(t)
	w := do(s, http.MethodGet, "/api/docs/v1/files", nil, nil)
	var res struct {
		Location  string `json:"location"`
		Temporary *bool  `json:"temporary"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if res.Location != "Documents/My Documents" || res.Temporary == nil || *res.Temporary {
		t.Errorf("listing: %s", w.Body)
	}
}
