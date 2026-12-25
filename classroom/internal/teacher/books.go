package teacher

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/roshanasingh4/khoj-os/classroom/internal/httpx"
)

// The books list comes from khoj-web's book index (web/books-pipeline writes index/manifest.json), so the
// teacher can pick a chapter. The page itself opens in khoj-web's reader on each lab PC (/books/page?f=&p=&b=).

type bookChapter struct {
	File    string `json:"file"`
	Chapter any    `json:"chapter"`
	Title   string `json:"title"`
	URL     string `json:"url"`
}

type book struct {
	Key      string        `json:"key"`
	Title    string        `json:"title"`
	Subject  string        `json:"subject"`
	Chapters []bookChapter `json:"chapters"`
}

type bookClass struct {
	Cls   int    `json:"cls"`
	Books []book `json:"books"`
}

type booksCache struct {
	mu    sync.Mutex
	mtime time.Time
	data  []bookClass
}

func (s *Server) loadBooks() []bookClass {
	p := filepath.Join(s.cfg.BooksDir, "index", "manifest.json")
	st, err := os.Stat(p)
	c := &s.books
	c.mu.Lock()
	defer c.mu.Unlock()
	if err != nil {
		return []bookClass{}
	}
	if c.data != nil && st.ModTime().Equal(c.mtime) {
		return c.data
	}
	var raw []struct {
		Cls   int `json:"cls"`
		Shelf []struct {
			Key, Title, Subject string
			Chapters            []struct {
				File    string `json:"file"`
				Chapter any    `json:"chapter"`
				Title   string `json:"title"`
			}
		} `json:"shelf"`
	}
	b, err := os.ReadFile(p)
	if err != nil || json.Unmarshal(b, &raw) != nil {
		return []bookClass{}
	}
	out := []bookClass{}
	for _, m := range raw {
		bc := bookClass{Cls: m.Cls, Books: []book{}}
		for _, sh := range m.Shelf {
			bk := book{Key: sh.Key, Title: sh.Title, Subject: sh.Subject, Chapters: []bookChapter{}}
			for _, ch := range sh.Chapters {
				u := "/books/page?f=" + url.QueryEscape(ch.File) + "&p=1&b=" + url.QueryEscape(sh.Key)
				bk.Chapters = append(bk.Chapters, bookChapter{File: ch.File, Chapter: ch.Chapter, Title: ch.Title, URL: u})
			}
			bc.Books = append(bc.Books, bk)
		}
		out = append(out, bc)
	}
	c.data, c.mtime = out, st.ModTime()
	return out
}

func (s *Server) rBooks(w http.ResponseWriter, r *http.Request, _ []byte) {
	httpx.JSON(w, 200, map[string]any{"classes": s.loadBooks()})
}
