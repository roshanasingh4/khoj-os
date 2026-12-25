package books

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func pdf(s string) []byte { return []byte("%PDF-1.4\n" + s) }

func hash(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

var (
	ch1 = pdf("chapter one")
	ch2 = pdf("chapter two")
	ch3 = pdf("chapter three, no pinned hash")
)

func testManifest(src string) *Manifest {
	return &Manifest{Version: 1, Source: src, Examples: map[string][]string{"6": {"what is a map"}},
		Books: []Book{
			{Key: "fecu1", Class: 6, Subject: "Science", Title: "Curiosity", Files: []File{
				{Name: "fecu101.pdf", Size: int64(len(ch1)), SHA256: hash(ch1)},
				{Name: "fecu102.pdf", Size: int64(len(ch2)), SHA256: hash(ch2)},
			}},
			{Key: "fees1", Class: 6, Subject: "Social Science", Title: "Exploring Society", Files: []File{{Name: "fees101.pdf"}}},
			{Key: "hecu1", Class: 8, Subject: "Science", Title: "Curiosity", Files: []File{{Name: "hecu101.pdf"}}},
		}}
}

type fakeNCERT struct {
	srv       *httptest.Server
	challenge bool
	files     map[string][]byte
}

func newNCERT(t *testing.T) *fakeNCERT {
	f := &fakeNCERT{files: map[string][]byte{"fecu101.pdf": ch1, "fecu102.pdf": ch2, "fees101.pdf": ch3, "hecu101.pdf": pdf("8")}}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if f.challenge {
			w.Header().Set("Content-Type", "text/html")
			w.Header().Set("Cf-Mitigated", "challenge")
			w.WriteHeader(http.StatusForbidden)
			w.Write([]byte("<title>Just a moment...</title>"))
			return
		}
		b, ok := f.files[strings.TrimPrefix(r.URL.Path, "/pdf/")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		http.ServeContent(w, r, "x.pdf", time.Time{}, bytes.NewReader(b))
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func wait(t *testing.T, s *Store) JobStatus {
	t.Helper()
	for i := 0; i < 200; i++ {
		j := s.Status().Job
		if j.State != "downloading" {
			return j
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("download did not finish")
	return JobStatus{}
}

func TestDownloadVerifyAndResume(t *testing.T) {
	n := newNCERT(t)
	dir := t.TempDir()
	s, err := NewStore(testManifest(n.srv.URL+"/pdf"), dir)
	if err != nil {
		t.Fatal(err)
	}
	// A partial earlier download of chapter 1 is resumed.
	os.WriteFile(filepath.Join(dir, "pdf", "fecu101.pdf.part"), ch1[:5], 0o644)
	if err := s.Download([]int{6}, ""); err != nil {
		t.Fatal(err)
	}
	j := wait(t, s)
	if j.State != "done" || j.Done != 3 || j.Failed != 0 {
		t.Fatalf("job %+v", j)
	}
	got, _ := os.ReadFile(filepath.Join(dir, "pdf", "fecu101.pdf"))
	if !bytes.Equal(got, ch1) {
		t.Fatalf("resumed file is %q", got)
	}
	st := s.Status()
	if st.Classes[0].Class != 6 || st.Classes[0].Downloaded != 3 || st.Classes[1].Downloaded != 0 {
		t.Fatalf("status %+v", st.Classes)
	}
	// A fresh store (after a restart) still knows the files are verified.
	s2, _ := NewStore(testManifest(n.srv.URL+"/pdf"), dir)
	if s2.Status().Classes[0].Downloaded != 3 {
		t.Fatal("verified state not kept")
	}
	if len(s2.Pending()) != 3 {
		t.Fatalf("pending %+v", s2.Pending())
	}
}

func TestWrongHashRejected(t *testing.T) {
	n := newNCERT(t)
	n.files["fecu102.pdf"] = pdf("tampered")
	s, _ := NewStore(testManifest(n.srv.URL+"/pdf"), t.TempDir())
	s.Download([]int{6}, "")
	j := wait(t, s)
	if j.Done != 2 || j.Failed != 1 {
		t.Fatalf("job %+v", j)
	}
	if s.Status().Classes[0].Downloaded != 2 {
		t.Fatal("tampered file counted")
	}
}

func TestChallengeDetected(t *testing.T) {
	n := newNCERT(t)
	n.challenge = true
	s, _ := NewStore(testManifest(n.srv.URL+"/pdf"), t.TempDir())
	s.Download([]int{6}, "")
	j := wait(t, s)
	if j.State != "challenge" || j.OpenURL == "" {
		t.Fatalf("job %+v", j)
	}
}

func TestOffline(t *testing.T) {
	s, _ := NewStore(testManifest("http://127.0.0.1:1/pdf"), t.TempDir())
	s.Download([]int{8}, "")
	if j := wait(t, s); j.State != "offline" {
		t.Fatalf("job %+v", j)
	}
}

func TestImportPDFAndZip(t *testing.T) {
	s, _ := NewStore(testManifest("https://example.invalid"), t.TempDir())
	// A renamed copy is matched by its hash.
	res, err := s.Import(bytes.NewReader(ch1), "my book (2).pdf")
	if err != nil || len(res.Imported) != 1 || res.Imported[0] != "fecu101.pdf" {
		t.Fatalf("pdf import %+v %v", res, err)
	}
	var zb bytes.Buffer
	zw := zip.NewWriter(&zb)
	for name, b := range map[string][]byte{"fecu1dd/fecu102.pdf": ch2, "fecu1dd/fees101 (1).pdf": ch3, "x/readme.txt": []byte("x"), "x/other.pdf": pdf("?")} {
		w, _ := zw.Create(name)
		w.Write(b)
	}
	zw.Close()
	res, err = s.Import(&zb, "fecu1dd.zip")
	if err != nil || len(res.Imported) != 2 || len(res.Skipped) != 1 {
		t.Fatalf("zip import %+v %v", res, err)
	}
	if s.Status().Classes[0].Downloaded != 3 {
		t.Fatalf("status %+v", s.Status())
	}
	if res, _ := s.Import(bytes.NewReader([]byte("not a pdf")), "fecu101.pdf"); len(res.Imported) != 0 {
		t.Fatalf("junk imported: %+v", res)
	}
}

func TestIndexMerge(t *testing.T) {
	dir := t.TempDir()
	s, _ := NewStore(testManifest("https://example.invalid"), dir)
	s.Import(bytes.NewReader(ch1), "fecu101.pdf")
	s.Import(bytes.NewReader(ch2), "fecu102.pdf")
	title := "Food"
	page := 3
	if err := s.SaveChapter(ChapterIndex{Name: "fecu102.pdf", Chunks: []Chunk{{ChapterTitle: &title, Page: &page, PDFPage: 1, Text: "rice and dal"}}, Emb: make([]byte, dim)}); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveChapter(ChapterIndex{Name: "fecu101.pdf", Chunks: []Chunk{{PDFPage: 1, Text: "a"}, {PDFPage: 2, Text: "b"}}, Emb: make([]byte, 2*dim)}); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveChapter(ChapterIndex{Name: "fecu101.pdf", Chunks: []Chunk{{PDFPage: 1, Text: "a"}}, Emb: make([]byte, 5)}); !IsInvalid(err) {
		t.Fatalf("bad embedding size: %v", err)
	}
	if err := s.SaveChapter(ChapterIndex{Name: "hecu101.pdf", Chunks: []Chunk{{PDFPage: 1, Text: "a"}}, Emb: make([]byte, dim)}); !IsInvalid(err) {
		t.Fatalf("not downloaded: %v", err)
	}
	var entries []indexEntry
	b, _ := os.ReadFile(filepath.Join(dir, "index", "class6.json"))
	json.Unmarshal(b, &entries)
	if len(entries) != 3 || entries[0].File != "fecu101" || entries[2].Text != "rice and dal" || entries[2].Chapter != float64(2) || entries[2].ID != 2 {
		t.Fatalf("entries %+v", entries)
	}
	if fi, _ := os.Stat(filepath.Join(dir, "index", "class6.emb")); fi.Size() != 3*dim {
		t.Fatalf("emb size %d", fi.Size())
	}
	var man []classEntry
	b, _ = os.ReadFile(filepath.Join(dir, "index", "manifest.json"))
	json.Unmarshal(b, &man)
	if len(man) != 1 || man[0].Class != 6 || man[0].N != 3 || man[0].Books != 1 || len(man[0].Shelf[0].Chapters) != 2 || man[0].Examples[0] != "what is a map" {
		t.Fatalf("manifest %+v", man)
	}
	if len(s.Pending()) != 0 {
		t.Fatalf("pending %+v", s.Pending())
	}
	if err := s.Remove([]int{6}); err != nil {
		t.Fatal(err)
	}
	b, _ = os.ReadFile(filepath.Join(dir, "index", "manifest.json"))
	if string(b) != "[]" {
		t.Fatalf("after remove: %s", b)
	}
}
