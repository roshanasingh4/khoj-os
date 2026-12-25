// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package probe

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Activity says when someone last used the keyboard, mouse or touch screen.
type Activity interface {
	LastInput() time.Time
}

// InputWatcher notices input on /dev/input/event* devices. It only notes
// that a read returned; it never looks at which key or where the pointer
// went, and keeps nothing but the time of the last event.
type InputWatcher struct {
	Dir  string // /dev/input
	last atomic.Int64
	mu   sync.Mutex
	open map[string]*os.File
}

// NewInputWatcher watches dir.
func NewInputWatcher(dir string) *InputWatcher {
	return &InputWatcher{Dir: dir, open: map[string]*os.File{}}
}

// LastInput implements Activity.
func (w *InputWatcher) LastInput() time.Time {
	n := w.last.Load()
	if n == 0 {
		return time.Time{}
	}
	return time.Unix(0, n)
}

// Run watches until ctx ends, picking up devices plugged in later.
func (w *InputWatcher) Run(ctx context.Context) {
	t := time.NewTicker(30 * time.Second)
	defer t.Stop()
	for {
		w.scan()
		select {
		case <-ctx.Done():
			w.mu.Lock()
			for _, f := range w.open {
				f.Close()
			}
			w.mu.Unlock()
			return
		case <-t.C:
		}
	}
}

func (w *InputWatcher) scan() {
	paths, _ := filepath.Glob(filepath.Join(w.Dir, "event*"))
	w.mu.Lock()
	defer w.mu.Unlock()
	for _, p := range paths {
		if w.open[p] != nil {
			continue
		}
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		w.open[p] = f
		go w.read(p, f)
	}
}

func (w *InputWatcher) read(p string, f *os.File) {
	buf := make([]byte, 24*64)
	for {
		if _, err := f.Read(buf); err != nil {
			break
		}
		// The contents are dropped unread: only the time is kept.
		w.last.Store(time.Now().UnixNano())
	}
	f.Close()
	w.mu.Lock()
	delete(w.open, p)
	w.mu.Unlock()
}

// RunningApps lists the Flatpak apps running in user sessions, newest
// first, from their systemd scopes (app-flatpak-<id>-<n>.scope).
func RunningApps(root string) []string {
	pattern := filepath.Join(root, "sys/fs/cgroup/user.slice/*/user@*.service/app.slice/app-flatpak-*.scope")
	paths, _ := filepath.Glob(pattern)
	type app struct {
		id string
		t  time.Time
	}
	var apps []app
	seen := map[string]bool{}
	for _, p := range paths {
		name := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(p), "app-flatpak-"), ".scope")
		if i := strings.LastIndexByte(name, '-'); i > 0 {
			name = name[:i]
		}
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		var t time.Time
		if st, err := os.Stat(p); err == nil {
			t = st.ModTime()
		}
		apps = append(apps, app{name, t})
	}
	sort.Slice(apps, func(i, j int) bool { return apps[i].t.After(apps[j].t) })
	out := make([]string, len(apps))
	for i, a := range apps {
		out[i] = a.id
	}
	return out
}
