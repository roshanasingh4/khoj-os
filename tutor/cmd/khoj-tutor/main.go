// khoj-tutor answers students' questions from their NCERT textbook pages with a small local
// model (llama.cpp's llama-server, started on demand). See docs/contracts.md for the API.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/roshanasingh4/khoj-os/tutor/internal/tutor"
)

var version = "dev"

func main() {
	var c tutor.Config
	flag.StringVar(&c.Listen, "listen", "127.0.0.1:8733", "address to listen on (keep it on 127.0.0.1)")
	flag.StringVar(&c.PolicydURL, "policyd", "http://127.0.0.1:8731", "khoj-policyd base URL")
	flag.StringVar(&c.BinDir, "bin-dir", "/usr/lib/khoj-tutor", "directory with llama-server-avx2 and llama-server-baseline")
	flag.StringVar(&c.Build, "build", "auto", "llama-server build: auto (from /proc/cpuinfo), avx2 or baseline")
	flag.StringVar(&c.ManifestPath, "manifest", "/usr/share/khoj-tutor/models.json", "model manifest")
	flag.StringVar(&c.ModelDir, "model-dir", "/usr/share/khoj-tutor/models", "directory with the GGUF files")
	flag.StringVar(&c.ModelID, "model", "", "force a model id from the manifest (default: by RAM)")
	flag.IntVar(&c.Threads, "threads", 0, "CPU threads for the model (0: llama.cpp default)")
	flag.DurationVar(&c.IdleTimeout, "idle-timeout", 0, "unload the model after this long idle (default 5m)")
	flag.StringVar(&c.RuntimeDir, "runtime-dir", "/run/khoj-tutor", "directory for the model socket")
	flag.IntVar(&c.MaxTokens, "max-tokens", 0, "longest answer in tokens (default 320)")
	flag.StringVar(&c.I18nDir, "i18n-dir", "", "directory of <lang>.json catalogs overriding the built-in texts")
	showVersion := flag.Bool("version", false, "print the version")
	flag.Parse()
	tutor.Version = version
	if *showVersion {
		fmt.Println(version)
		return
	}
	s, err := tutor.New(c)
	if err != nil {
		fmt.Fprintln(os.Stderr, "khoj-tutor:", err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	if err := s.ListenAndServe(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "khoj-tutor:", err)
		os.Exit(1)
	}
}
