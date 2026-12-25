// Package books gets NCERT textbooks onto the device and keeps their search index.
//
// NCERT books may not be redistributed, so Khoj OS ships only a manifest (book codes, file names, sizes and sha256).
// The device downloads the PDFs itself from ncert.nic.in on the family's or school's own connection, or imports them
// from a USB stick, the Downloads folder or a school hub. The search index is built on the device: the browser
// extracts text and computes embeddings (books/indexer.js) and posts each chapter here; this package stores the
// chapters and merges them into the per-class index the Books screen loads.
package books

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Manifest is the shipped list of books (no content).
type Manifest struct {
	Version  int                 `json:"version"`
	Source   string              `json:"source"` // base URL of the PDFs, e.g. https://ncert.nic.in/textbook/pdf
	Books    []Book              `json:"books"`
	Examples map[string][]string `json:"examples"` // class -> example searches
}

// Book is one textbook (or one part of it).
type Book struct {
	Key     string `json:"key"`
	Class   int    `json:"cls"`
	Subject string `json:"subject"`
	Title   string `json:"title"`
	Files   []File `json:"files"`
}

// File is one chapter PDF. SHA256 is empty when no hash is pinned yet; such files are checked to be PDFs only.
type File struct {
	Name   string `json:"name"`
	Size   int64  `json:"size,omitempty"`
	SHA256 string `json:"sha256,omitempty"`
}

// LoadManifest reads the manifest file.
func LoadManifest(path string) (*Manifest, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var m Manifest
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, fmt.Errorf("manifest: %w", err)
	}
	return &m, nil
}

var fileName = regexp.MustCompile(`^([a-z]{4}[0-9])([0-9]{2}|a[0-9]|[a-z][0-9]?)\.pdf$`)

// Store keeps downloaded PDFs and the built index under Dir (pdf/, work/, index/).
type Store struct {
	M      *Manifest
	Dir    string
	Client *http.Client
	Log    *log.Logger

	mu       sync.Mutex
	job      JobStatus
	cancel   context.CancelFunc
	files    map[string]fileRef // name -> book and file
	byHash   map[string]string  // sha256 -> name
	verified map[string]string  // name -> sha256 of the copy on disk
	indexMu  sync.Mutex
}

type fileRef struct {
	book *Book
	file File
}

// NewStore prepares the folders.
func NewStore(m *Manifest, dir string) (*Store, error) {
	for _, d := range []string{"pdf", "work", "index"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o755); err != nil {
			return nil, err
		}
	}
	s := &Store{M: m, Dir: dir, Client: &http.Client{Timeout: 10 * time.Minute}, Log: log.New(io.Discard, "", 0),
		files: map[string]fileRef{}, byHash: map[string]string{}, verified: map[string]string{}, job: JobStatus{State: "idle"}}
	for i := range m.Books {
		b := &m.Books[i]
		for _, f := range b.Files {
			s.files[f.Name] = fileRef{b, f}
			if f.SHA256 != "" {
				s.byHash[f.SHA256] = f.Name
			}
		}
	}
	if b, err := os.ReadFile(filepath.Join(dir, "pdf", "verified.json")); err == nil {
		_ = json.Unmarshal(b, &s.verified)
	}
	return s, nil
}

// JobStatus is the state of the download job.
type JobStatus struct {
	State     string `json:"state"` // idle, downloading, done, challenge, offline, error, cancelled
	Classes   []int  `json:"classes"`
	File      string `json:"file"`
	Done      int    `json:"done"`
	Total     int    `json:"total"`
	Failed    int    `json:"failed"`
	BytesDone int64  `json:"bytes_done"`
	Bytes     int64  `json:"bytes"`
	Error     string `json:"error,omitempty"`
	OpenURL   string `json:"open_url,omitempty"` // for "challenge": the page to open so the user can download by hand
}

// ClassStatus says how much of a class is on the device.
type ClassStatus struct {
	Class      int      `json:"cls"`
	Books      int      `json:"books"`
	Files      int      `json:"files"`
	Downloaded int      `json:"downloaded"`
	Indexed    int      `json:"indexed"`
	Bytes      int64    `json:"bytes"` // download size, when every file's size is known
	Subjects   []string `json:"subjects"`
}

// Status is GET /api/books/status.
type Status struct {
	Job     JobStatus     `json:"job"`
	Classes []ClassStatus `json:"classes"`
}

func (s *Store) pdfPath(name string) string { return filepath.Join(s.Dir, "pdf", name) }

func (s *Store) workPath(name string) string {
	return filepath.Join(s.Dir, "work", strings.TrimSuffix(name, ".pdf"))
}

// have reports whether a verified copy of the file is on disk.
func (s *Store) have(name string) bool {
	fi, err := os.Stat(s.pdfPath(name))
	if err != nil || fi.Size() == 0 {
		return false
	}
	ref := s.files[name]
	if ref.file.SHA256 != "" {
		return s.verified[name] == ref.file.SHA256
	}
	return s.verified[name] != ""
}

func (s *Store) indexed(name string) bool {
	_, err := os.Stat(s.workPath(name) + ".json")
	return err == nil
}

// Status reports the job and every class.
func (s *Store) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	by := map[int]*ClassStatus{}
	subj := map[int]map[string]bool{}
	unsized := map[int]bool{}
	for _, b := range s.M.Books {
		c := by[b.Class]
		if c == nil {
			c = &ClassStatus{Class: b.Class}
			by[b.Class] = c
			subj[b.Class] = map[string]bool{}
		}
		c.Books++
		subj[b.Class][b.Subject] = true
		for _, f := range b.Files {
			c.Files++
			c.Bytes += f.Size
			unsized[b.Class] = unsized[b.Class] || f.Size == 0
			if s.have(f.Name) {
				c.Downloaded++
				if s.indexed(f.Name) {
					c.Indexed++
				}
			}
		}
	}
	st := Status{Job: s.job, Classes: []ClassStatus{}}
	for cls, c := range by {
		if unsized[cls] {
			c.Bytes = 0 // only some sizes are known: a total would mislead
		}
		for x := range subj[cls] {
			c.Subjects = append(c.Subjects, x)
		}
		sort.Strings(c.Subjects)
		st.Classes = append(st.Classes, *c)
	}
	sort.Slice(st.Classes, func(i, j int) bool { return st.Classes[i].Class < st.Classes[j].Class })
	return st
}

// ErrBusy means a download job is already running.
var ErrBusy = errors.New("busy")

// Download starts fetching the classes' PDFs in the background. source overrides the manifest's base URL (e.g. a
// school hub).
func (s *Store) Download(classes []int, source string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.job.State == "downloading" {
		return ErrBusy
	}
	if source == "" {
		source = s.M.Source
	}
	if !strings.HasPrefix(source, "https://") && !strings.HasPrefix(source, "http://") {
		return errors.New("invalid source")
	}
	want := map[int]bool{}
	for _, c := range classes {
		want[c] = true
	}
	var todo []fileRef
	var bytesTotal int64
	for i := range s.M.Books {
		b := &s.M.Books[i]
		if !want[b.Class] {
			continue
		}
		for _, f := range b.Files {
			if !s.have(f.Name) {
				todo = append(todo, fileRef{b, f})
				bytesTotal += f.Size
			}
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	s.job = JobStatus{State: "downloading", Classes: classes, Total: len(todo), Bytes: bytesTotal}
	go s.run(ctx, todo, strings.TrimSuffix(source, "/"))
	return nil
}

// Cancel stops the download job; finished files are kept and the next start resumes.
func (s *Store) Cancel() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *Store) setJob(fn func(j *JobStatus)) {
	s.mu.Lock()
	fn(&s.job)
	s.mu.Unlock()
}

// errChallenge means the site answered with a bot check (a web page) instead of the PDF.
var errChallenge = errors.New("challenge")

func (s *Store) run(ctx context.Context, todo []fileRef, base string) {
	for _, ref := range todo {
		if ctx.Err() != nil {
			s.setJob(func(j *JobStatus) { j.State = "cancelled" })
			return
		}
		s.setJob(func(j *JobStatus) { j.File = ref.file.Name })
		err := s.fetch(ctx, base, ref)
		switch {
		case err == nil:
			s.setJob(func(j *JobStatus) { j.Done++ })
		case errors.Is(err, errChallenge):
			s.Log.Printf("books: %s: the site asked for a browser check", ref.file.Name)
			s.setJob(func(j *JobStatus) {
				j.State = "challenge"
				j.OpenURL = "https://ncert.nic.in/textbook.php"
			})
			return
		case ctx.Err() != nil:
			s.setJob(func(j *JobStatus) { j.State = "cancelled" })
			return
		default:
			var ne interface{ Timeout() bool }
			s.Log.Printf("books: %s: %v", ref.file.Name, err)
			if errors.As(err, &ne) || isNetErr(err) {
				s.setJob(func(j *JobStatus) { j.State = "offline"; j.Error = err.Error() })
				return
			}
			s.setJob(func(j *JobStatus) { j.Failed++ })
		}
	}
	s.setJob(func(j *JobStatus) {
		j.File = ""
		if j.Failed > 0 && j.Done == 0 {
			j.State = "error"
		} else {
			j.State = "done"
		}
	})
}

func isNetErr(err error) bool {
	msg := err.Error()
	for _, s := range []string{"no such host", "connection refused", "network is unreachable", "dial tcp", "i/o timeout", "connection reset"} {
		if strings.Contains(msg, s) {
			return true
		}
	}
	return false
}

// fetch downloads one PDF into pdf/<name>.part (resuming a partial file), checks it and moves it into place.
func (s *Store) fetch(ctx context.Context, base string, ref fileRef) error {
	name := ref.file.Name
	part := s.pdfPath(name) + ".part"
	var have int64
	if fi, err := os.Stat(part); err == nil {
		have = fi.Size()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/"+name, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) KhojOS")
	if have > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", have))
	}
	res, err := s.Client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	ct := res.Header.Get("Content-Type")
	if res.Header.Get("Cf-Mitigated") == "challenge" || strings.HasPrefix(ct, "text/html") {
		return errChallenge
	}
	flags := os.O_CREATE | os.O_WRONLY
	switch res.StatusCode {
	case http.StatusOK:
		flags |= os.O_TRUNC
		have = 0
	case http.StatusPartialContent:
		flags |= os.O_APPEND
	case http.StatusRequestedRangeNotSatisfiable:
		// The partial file is already complete (or wrong): check it below, else start over next time.
	case http.StatusForbidden, http.StatusServiceUnavailable:
		return errChallenge
	default:
		return fmt.Errorf("%s: HTTP %d", name, res.StatusCode)
	}
	if res.StatusCode != http.StatusRequestedRangeNotSatisfiable {
		f, err := os.OpenFile(part, flags, 0o644)
		if err != nil {
			return err
		}
		_, err = io.Copy(f, io.TeeReader(res.Body, progressWriter{s}))
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return err
		}
	}
	return s.accept(part, name, true)
}

type progressWriter struct{ s *Store }

func (p progressWriter) Write(b []byte) (int, error) {
	p.s.setJob(func(j *JobStatus) { j.BytesDone += int64(len(b)) })
	return len(b), nil
}

// ErrUnknown means a file isn't one of the manifest's books, or its contents don't match.
var ErrUnknown = errors.New("unknown file")

// accept checks a candidate file for name and moves it into pdf/. With removeBad, a bad candidate is deleted.
func (s *Store) accept(path, name string, removeBad bool) error {
	sum, isPDF, err := hashFile(path)
	if err != nil {
		return err
	}
	ref, ok := s.files[name]
	bad := !ok || !isPDF || (ref.file.SHA256 != "" && ref.file.SHA256 != sum)
	if bad {
		if removeBad {
			os.Remove(path)
		}
		if ok && isPDF {
			return fmt.Errorf("%w: %s does not match its pinned sha256", ErrUnknown, name)
		}
		return fmt.Errorf("%w: %s", ErrUnknown, name)
	}
	if err := os.Rename(path, s.pdfPath(name)); err != nil {
		return err
	}
	s.mu.Lock()
	s.verified[name] = sum
	b, _ := json.Marshal(s.verified)
	s.mu.Unlock()
	tmp := s.pdfPath("verified.json.part")
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	// A changed PDF needs indexing again.
	os.Remove(s.workPath(name) + ".json")
	os.Remove(s.workPath(name) + ".emb")
	return os.Rename(tmp, s.pdfPath("verified.json"))
}

func hashFile(path string) (sum string, isPDF bool, err error) {
	f, err := os.Open(path)
	if err != nil {
		return "", false, err
	}
	defer f.Close()
	head := make([]byte, 5)
	n, _ := io.ReadFull(f, head)
	isPDF = n == 5 && string(head) == "%PDF-"
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return "", false, err
	}
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", false, err
	}
	return hex.EncodeToString(h.Sum(nil)), isPDF, nil
}

// ImportResult is what POST /api/books/import returns.
type ImportResult struct {
	Imported []string `json:"imported"`
	Skipped  []string `json:"skipped"`
}

// Import takes one uploaded file: a chapter PDF (matched by its sha256, else its NCERT file name) or an NCERT zip
// of a whole book. The upload is read from r into a temporary file first.
func (s *Store) Import(r io.Reader, uploadName string) (ImportResult, error) {
	res := ImportResult{Imported: []string{}, Skipped: []string{}}
	tmp, err := os.CreateTemp(filepath.Join(s.Dir, "pdf"), "import-*.part")
	if err != nil {
		return res, err
	}
	defer os.Remove(tmp.Name())
	_, err = io.Copy(tmp, io.LimitReader(r, 2<<30))
	tmp.Close()
	if err != nil {
		return res, err
	}
	if zr, err := zip.OpenReader(tmp.Name()); err == nil {
		defer zr.Close()
		for _, zf := range zr.File {
			base := strings.ToLower(filepath.Base(zf.Name))
			if !strings.HasSuffix(base, ".pdf") || zf.FileInfo().IsDir() {
				continue
			}
			name, err := s.importOne(func(w io.Writer) error {
				rc, err := zf.Open()
				if err != nil {
					return err
				}
				defer rc.Close()
				_, err = io.Copy(w, io.LimitReader(rc, 1<<30))
				return err
			}, base)
			if err != nil {
				res.Skipped = append(res.Skipped, base)
			} else {
				res.Imported = append(res.Imported, name)
			}
		}
		return res, nil
	}
	name, err := s.importOne(func(w io.Writer) error {
		f, err := os.Open(tmp.Name())
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = io.Copy(w, f)
		return err
	}, strings.ToLower(filepath.Base(uploadName)))
	if err != nil {
		res.Skipped = append(res.Skipped, filepath.Base(uploadName))
	} else {
		res.Imported = append(res.Imported, name)
	}
	return res, nil
}

var copySuffix = regexp.MustCompile(`\s*\(\d+\)(\.pdf)$`) // "fecu101 (1).pdf" from a browser download

func (s *Store) importOne(copyTo func(io.Writer) error, guess string) (string, error) {
	f, err := os.CreateTemp(filepath.Join(s.Dir, "pdf"), "one-*.part")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name())
	h := sha256.New()
	err = copyTo(io.MultiWriter(f, h))
	f.Close()
	if err != nil {
		return "", err
	}
	sum := hex.EncodeToString(h.Sum(nil))
	name := s.byHash[sum]
	if name == "" {
		name = copySuffix.ReplaceAllString(guess, "$1")
		if !fileName.MatchString(name) {
			return "", ErrUnknown
		}
	}
	s.mu.Lock()
	same := s.have(name) && s.verified[name] == sum
	s.mu.Unlock()
	if same {
		return name, nil
	}
	return name, s.accept(f.Name(), name, true)
}

// Remove deletes the classes' PDFs and index data from the device.
func (s *Store) Remove(classes []int) error {
	want := map[int]bool{}
	for _, c := range classes {
		want[c] = true
	}
	s.mu.Lock()
	for _, b := range s.M.Books {
		if !want[b.Class] {
			continue
		}
		for _, f := range b.Files {
			os.Remove(s.pdfPath(f.Name))
			os.Remove(s.workPath(f.Name) + ".json")
			os.Remove(s.workPath(f.Name) + ".emb")
			delete(s.verified, f.Name)
		}
	}
	b, _ := json.Marshal(s.verified)
	s.mu.Unlock()
	if err := os.WriteFile(s.pdfPath("verified.json"), b, 0o644); err != nil {
		return err
	}
	for _, c := range classes {
		if err := s.RebuildClass(c); err != nil {
			return err
		}
	}
	return nil
}

// PendingFile is a downloaded chapter that still needs indexing.
type PendingFile struct {
	Name    string `json:"name"`
	Class   int    `json:"cls"`
	Book    string `json:"book"`
	Subject string `json:"subject"`
	Title   string `json:"title"`
	Chapter any    `json:"chapter"`
}

// chapterOf turns "fecu103.pdf" into 3 and "fecu1a1.pdf" into "a1".
func chapterOf(book, name string) any {
	suf := strings.TrimSuffix(strings.TrimPrefix(name, book), ".pdf")
	if n, err := strconv.Atoi(suf); err == nil {
		return n
	}
	return suf
}

// Pending lists chapters to index, smallest class first.
func (s *Store) Pending() []PendingFile {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []PendingFile{}
	for _, b := range s.M.Books {
		for _, f := range b.Files {
			if strings.HasSuffix(f.Name, "ps.pdf") || !s.have(f.Name) || s.indexed(f.Name) {
				continue
			}
			out = append(out, PendingFile{f.Name, b.Class, b.Key, b.Subject, b.Title, chapterOf(b.Key, f.Name)})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Class < out[j].Class })
	return out
}

// Chunk is one passage of a chapter, as the indexer sends it.
type Chunk struct {
	ChapterTitle *string `json:"chapter_title"`
	Page         *int    `json:"page"`
	PDFPage      int     `json:"pdf_page"`
	Text         string  `json:"text"`
}

// ChapterIndex is POST /api/books/indexed.
type ChapterIndex struct {
	Name   string  `json:"name"`
	Chunks []Chunk `json:"chunks"`
	Emb    []byte  `json:"emb"` // int8 vectors, 384 per chunk (base64 in JSON)
}

const dim = 384

// SaveChapter stores one indexed chapter and rebuilds its class's index.
func (s *Store) SaveChapter(ci ChapterIndex) error {
	ref, ok := s.files[ci.Name]
	s.mu.Lock()
	have := ok && s.have(ci.Name)
	s.mu.Unlock()
	if !have {
		return ErrUnknown
	}
	if len(ci.Emb) != len(ci.Chunks)*dim {
		return fmt.Errorf("%w: %d chunks but %d embedding bytes", errInvalid, len(ci.Chunks), len(ci.Emb))
	}
	for _, c := range ci.Chunks {
		if c.Text == "" || len(c.Text) > 20000 || c.PDFPage < 1 {
			return errInvalid
		}
	}
	b, err := json.Marshal(ci.Chunks)
	if err != nil {
		return err
	}
	base := s.workPath(ci.Name)
	if err := writeAtomic(base+".emb", ci.Emb); err != nil {
		return err
	}
	if err := writeAtomic(base+".json", b); err != nil { // written last: its presence means "indexed"
		return err
	}
	return s.RebuildClass(ref.book.Class)
}

var errInvalid = errors.New("invalid")

// IsInvalid reports a bad request.
func IsInvalid(err error) bool { return errors.Is(err, errInvalid) || errors.Is(err, ErrUnknown) }

func writeAtomic(path string, b []byte) error {
	tmp := path + ".part"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

type indexEntry struct {
	ID           int     `json:"id"`
	Book         string  `json:"book"`
	File         string  `json:"file"`
	Subject      string  `json:"subject"`
	Title        string  `json:"title"`
	Chapter      any     `json:"chapter"`
	ChapterTitle *string `json:"chapter_title"`
	Page         *int    `json:"page"`
	PDFPage      int     `json:"pdf_page"`
	Text         string  `json:"text"`
}

type shelfChapter struct {
	File    string  `json:"file"`
	Chapter any     `json:"chapter"`
	Title   *string `json:"title"`
}

type shelfBook struct {
	Key      string         `json:"key"`
	Title    string         `json:"title"`
	Subject  string         `json:"subject"`
	Chapters []shelfChapter `json:"chapters"`
}

type classEntry struct {
	Class    int         `json:"cls"`
	V        string      `json:"v"`
	N        int         `json:"n"`
	Books    int         `json:"books"`
	Subjects []string    `json:"subjects"`
	Examples []string    `json:"examples"`
	Bytes    int64       `json:"bytes"`
	Shelf    []shelfBook `json:"shelf"`
}

// RebuildClass merges the class's indexed chapters into index/class<N>.json and .emb, then rewrites
// index/manifest.json. The format is the one the Books screen loads (see www/books/books.js).
func (s *Store) RebuildClass(cls int) error {
	s.indexMu.Lock()
	defer s.indexMu.Unlock()
	var entries []indexEntry
	var emb bytes.Buffer
	for _, b := range s.M.Books {
		if b.Class != cls {
			continue
		}
		for _, f := range b.Files {
			base := s.workPath(f.Name)
			jb, err := os.ReadFile(base + ".json")
			if err != nil {
				continue
			}
			eb, err := os.ReadFile(base + ".emb")
			var chunks []Chunk
			if err != nil || json.Unmarshal(jb, &chunks) != nil || len(eb) != len(chunks)*dim || len(chunks) == 0 {
				continue
			}
			stem := strings.TrimSuffix(f.Name, ".pdf")
			ch := chapterOf(b.Key, f.Name)
			for _, c := range chunks {
				entries = append(entries, indexEntry{len(entries), b.Key, stem, b.Subject, b.Title, ch, c.ChapterTitle, c.Page, c.PDFPage, c.Text})
			}
			emb.Write(eb)
		}
	}
	idx := filepath.Join(s.Dir, "index")
	jp, ep := filepath.Join(idx, fmt.Sprintf("class%d.json", cls)), filepath.Join(idx, fmt.Sprintf("class%d.emb", cls))
	if len(entries) == 0 {
		os.Remove(jp)
		os.Remove(ep)
	} else {
		jb, err := json.Marshal(entries)
		if err != nil {
			return err
		}
		if err := writeAtomic(ep, emb.Bytes()); err != nil {
			return err
		}
		if err := writeAtomic(jp, jb); err != nil {
			return err
		}
	}
	return s.writeManifest()
}

// writeManifest lists every class with an index (called with indexMu held).
func (s *Store) writeManifest() error {
	idx := filepath.Join(s.Dir, "index")
	classes := map[int]bool{}
	for _, b := range s.M.Books {
		classes[b.Class] = true
	}
	out := []classEntry{}
	for cls := range classes {
		jp, ep := filepath.Join(idx, fmt.Sprintf("class%d.json", cls)), filepath.Join(idx, fmt.Sprintf("class%d.emb", cls))
		jb, err := os.ReadFile(jp)
		if err != nil {
			continue
		}
		eb, err := os.ReadFile(ep)
		if err != nil {
			continue
		}
		var entries []indexEntry
		if json.Unmarshal(jb, &entries) != nil {
			continue
		}
		h := sha256.Sum256(append(append([]byte{}, jb...), eb...))
		e := classEntry{Class: cls, V: hex.EncodeToString(h[:5]), N: len(entries), Bytes: int64(len(jb) + len(eb)),
			Examples: s.M.Examples[strconv.Itoa(cls)], Subjects: []string{}}
		if e.Examples == nil {
			e.Examples = []string{}
		}
		books := map[string]*shelfBook{}
		var order []string
		for _, x := range entries {
			b := books[x.Book]
			if b == nil {
				b = &shelfBook{Key: x.Book, Title: x.Title, Subject: x.Subject}
				books[x.Book] = b
				order = append(order, x.Book)
			}
			if len(b.Chapters) == 0 || b.Chapters[len(b.Chapters)-1].File != x.File {
				b.Chapters = append(b.Chapters, shelfChapter{x.File, x.Chapter, x.ChapterTitle})
			}
		}
		subj := map[string]bool{}
		for _, k := range order {
			e.Shelf = append(e.Shelf, *books[k])
			subj[books[k].Subject] = true
		}
		for x := range subj {
			e.Subjects = append(e.Subjects, x)
		}
		sort.Strings(e.Subjects)
		sort.SliceStable(e.Shelf, func(i, j int) bool {
			if e.Shelf[i].Subject != e.Shelf[j].Subject {
				return e.Shelf[i].Subject < e.Shelf[j].Subject
			}
			return e.Shelf[i].Title < e.Shelf[j].Title
		})
		e.Books = len(e.Shelf)
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Class < out[j].Class })
	b, err := json.Marshal(out)
	if err != nil {
		return err
	}
	return writeAtomic(filepath.Join(idx, "manifest.json"), b)
}
