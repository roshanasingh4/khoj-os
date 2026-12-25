// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

// Socket activation (docs/review-notes.md, Performance): systemd holds the
// listening socket (the .socket unit) and starts this service on the first
// connection; after a while with no request the service exits and systemd
// starts it again on the next one. The same code is copied into each
// component's main package (each has its own Go module).

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

// listen returns the socket systemd passed in (sd_listen_fds(3): LISTEN_PID
// and LISTEN_FDS, the first socket is fd 3) and true, or a new TCP listener
// on addr and false when the process was not socket-activated.
func listen(addr string) (net.Listener, bool, error) {
	if os.Getenv("LISTEN_PID") == strconv.Itoa(os.Getpid()) {
		n, _ := strconv.Atoi(os.Getenv("LISTEN_FDS"))
		os.Unsetenv("LISTEN_PID")
		os.Unsetenv("LISTEN_FDS")
		os.Unsetenv("LISTEN_FDNAMES")
		if n >= 1 {
			f := os.NewFile(3, "systemd-socket")
			l, err := net.FileListener(f) // dups the descriptor
			f.Close()
			return l, true, err
		}
	}
	l, err := net.Listen("tcp", addr)
	return l, false, err
}

// idleWatch calls stop once no request has been open for idle. Keep-alive
// connections waiting for their next request do not count; a request that
// streams (server-sent events) counts for as long as it lasts. Hijacked
// connections (WebSockets) are not tracked: do not use this for a server
// that keeps WebSockets open.
type idleWatch struct {
	mu     sync.Mutex
	active map[net.Conn]bool
	idle   time.Duration
	timer  *time.Timer
}

// idleBusy, when set (before serve), reports work this service does without
// a request open, such as an install still running. The idle exit waits
// while it returns true and checks again after another idle period.
var idleBusy func() bool

func newIdleWatch(idle time.Duration, stop func()) *idleWatch {
	w := &idleWatch{active: map[net.Conn]bool{}, idle: idle}
	w.timer = time.AfterFunc(idle, func() {
		w.mu.Lock()
		busy := len(w.active) > 0
		if !busy && idleBusy != nil && idleBusy() {
			busy = true
			w.timer.Reset(w.idle)
		}
		w.mu.Unlock()
		if !busy {
			stop()
		}
	})
	return w
}

// connState is the http.Server ConnState hook.
func (w *idleWatch) connState(c net.Conn, s http.ConnState) {
	w.mu.Lock()
	defer w.mu.Unlock()
	switch s {
	case http.StateNew, http.StateActive:
		w.active[c] = true
	default: // StateIdle, StateHijacked, StateClosed
		delete(w.active, c)
	}
	if len(w.active) == 0 {
		w.timer.Reset(w.idle)
	} else {
		w.timer.Stop()
	}
}

// serve runs srv on ln. When the process was socket-activated and idle > 0,
// it shuts srv down after idle without a request and returns nil, so the
// process exits with status 0 (the unit has Restart=on-failure) and systemd
// starts it again on the next connection. Otherwise it is srv.Serve(ln). A
// Shutdown from elsewhere (SIGTERM) returns http.ErrServerClosed as before.
func serve(srv *http.Server, ln net.Listener, activated bool, idle time.Duration) error {
	if !activated || idle <= 0 {
		return srv.Serve(ln)
	}
	var once sync.Once
	var idled atomic.Bool
	done := make(chan struct{})
	w := newIdleWatch(idle, func() {
		once.Do(func() {
			idled.Store(true)
			fmt.Fprintf(os.Stderr, "no request for %s: exiting until the next one\n", idle)
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			srv.Shutdown(ctx)
			close(done)
		})
	})
	prev := srv.ConnState
	srv.ConnState = func(c net.Conn, s http.ConnState) {
		w.connState(c, s)
		if prev != nil {
			prev(c, s)
		}
	}
	err := srv.Serve(ln)
	if err != http.ErrServerClosed || !idled.Load() {
		return err
	}
	<-done
	return nil
}
