// khoj-reading is the reading coach: a child reads a page aloud, and speech recognition on this computer follows
// along, word by word, against the words of that page.
//
//	khoj-reading [serve] [flags]     the app on 127.0.0.1:8749 (pages, recogniser, fluency records)
//	khoj-reading eval [flags]        recognise one WAV file against a text, as a reading would (CI accuracy and speed)
//	khoj-reading coverage [flags]    how many words of the content each model can hear
//
// Audio is never stored or logged: each piece goes to the recogniser and is dropped. Records keep numbers only.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

// AllLangs are the languages of Khoj OS, in the order pickers show them (docs/i18n.md).
var AllLangs = []string{"en", "hi", "mr", "bn", "ta", "te", "gu", "kn"}

func main() {
	cmd := "serve"
	args := os.Args[1:]
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		cmd, args = args[0], args[1:]
	}
	var err error
	switch cmd {
	case "serve":
		err = serveCmd(args)
	case "eval":
		err = evalCmd(args)
	case "coverage":
		err = coverageCmd(args)
	default:
		err = fmt.Errorf("unknown command %q (serve, eval, coverage)", cmd)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "khoj-reading:", err)
		os.Exit(1)
	}
}

func serveCmd(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	addr := fs.String("addr", "127.0.0.1:8749", "listen address (loopback only)")
	root := fs.String("root", "/usr/share/khoj-os/apps/reading-coach/www", "app pages")
	content := fs.String("content", "/usr/share/khoj-os/apps/reading-coach/content", "reading content")
	shared := fs.String("shared", "/usr/share/khoj-os/www/shared", "the OS design system (served at /shared/)")
	reader := fs.String("reader", "/usr/share/khoj-os/www/reader-mode", "the reading layer (served at /reader-mode/)")
	web := fs.String("web", "http://127.0.0.1:8730", "khoj-web: system bar state and the NCERT books on this computer")
	tts := fs.String("tts", "http://127.0.0.1:8738", "khoj-tts (read-aloud), proxied at /api/tts/")
	models := fs.String("models", "/usr/share/khoj-os/apps/reading-coach/models", "speech recognition models")
	state := fs.String("state", "/var/lib/khoj-reading", "fluency records, one file per family profile")
	script := fs.String("script-engine", "", "test only: a JSON file {lang: [words]} heard instead of real speech")
	idleExit := fs.Duration("idle-exit", 10*time.Minute, "with socket activation, exit after this long without a request (0: never)")
	fs.Parse(args)

	if !loopbackAddr(*addr) {
		return fmt.Errorf("refusing to listen on %s: loopback only", *addr)
	}
	cfg := Config{Root: *root, Content: *content, Shared: *shared, Reader: *reader, Web: *web, TTS: *tts, Langs: AllLangs}
	if *script != "" {
		b, err := os.ReadFile(*script)
		if err != nil {
			return err
		}
		se := &ScriptEngine{}
		if err := json.Unmarshal(b, &se.Script); err != nil {
			return fmt.Errorf("%s: %w", *script, err)
		}
		cfg.Engine = se
	} else if eng, err := newVoskEngine(*models); err != nil {
		cfg.Disabled = err.Error()
		log.Printf("speech recognition is off: %v", err)
	} else {
		cfg.Engine = eng
		var langs []string
		for _, m := range eng.Langs() {
			langs = append(langs, m.Lang+" ("+m.Name+")")
		}
		log.Printf("listening in: %s", strings.Join(langs, ", "))
	}
	store, err := NewStore(*state)
	if err != nil {
		log.Printf("records are off: %v", err)
	} else {
		cfg.Store = store
	}
	srv, err := New(cfg)
	if err != nil {
		return err
	}
	defer srv.Close()
	hs := &http.Server{
		Addr:              *addr,
		Handler:           srv,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      90 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
	go func() {
		ch := make(chan os.Signal, 1)
		signal.Notify(ch, syscall.SIGTERM, os.Interrupt)
		<-ch
		_ = hs.Close()
	}()
	ln, activated, err := listen(*addr)
	if err != nil {
		return err
	}
	log.Printf("khoj-reading on http://%s/ (socket activated: %v)", ln.Addr(), activated)
	// nil after an idle exit (activation.go); http.ErrServerClosed after SIGTERM.
	if err := serve(hs, ln, activated, *idleExit); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

func loopbackAddr(a string) bool {
	return strings.HasPrefix(a, "127.0.0.1:") || strings.HasPrefix(a, "[::1]:") || strings.HasPrefix(a, "localhost:")
}
