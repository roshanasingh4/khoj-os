package main

// The kiosk API's idle exit. It is serve (activation.go) with one difference: an agent in a class does not exit.
// A paired agent sends the teacher a heartbeat every few seconds and takes signed commands on :8743 by itself, with
// no kiosk request, so only an agent in no class goes away after a while unused. systemd starts it again on the
// next kiosk request (khoj-classroom-agent.socket), and at boot while it is in a class (khoj-classroom-agent.path).

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

// serveKiosk returns the agent's ServeLocal. When the process was socket-activated and idle > 0, it shuts the kiosk
// API down after idle with no open request while paired() is false, and returns nil, so the agent stops and the
// process exits with status 0 (the unit has Restart=on-failure). Otherwise it is srv.Serve(ln).
func serveKiosk(activated bool, idle time.Duration) func(*http.Server, net.Listener, func() bool) error {
	return func(srv *http.Server, ln net.Listener, paired func() bool) error {
		if !activated || idle <= 0 {
			return srv.Serve(ln)
		}
		var once sync.Once
		var idled atomic.Bool
		done := make(chan struct{})
		w := newIdleWatch(idle, func() {
			if paired() {
				// Asked again once the next request ends: idleWatch starts its timer again then.
				return
			}
			once.Do(func() {
				idled.Store(true)
				fmt.Fprintf(os.Stderr, "no kiosk request for %s and in no class: exiting until the next one\n", idle)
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
}
