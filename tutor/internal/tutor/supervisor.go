package tutor

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"
)

// SupervisorConfig describes how to run llama-server.
type SupervisorConfig struct {
	Binary string
	// Socket is the unix socket llama-server listens on (llama-server binds AF_UNIX
	// when --host ends in ".sock"), so the model is never reachable over TCP.
	Socket string
	// ChooseModel is called at every start, so the choice follows the memory free at that time.
	ChooseModel func() (*Model, string, error)
	Args        func(m *Model, path, socket string) []string
	Env         []string
	// IdleTimeout unloads the model after this long with no requests (0 = never).
	IdleTimeout  time.Duration
	StartTimeout time.Duration
	Log          io.Writer
}

// Supervisor starts llama-server on demand and stops it when idle.
type Supervisor struct {
	cfg    SupervisorConfig
	client *http.Client

	mu     sync.Mutex
	proc   *proc
	active int
	idle   *time.Timer
	starts int
}

type proc struct {
	cmd     *exec.Cmd
	model   *Model
	started time.Time
	exited  chan struct{}
	waitErr error // valid after exited is closed
	ready   chan struct{}
	err     error // valid after ready is closed
}

// Lease is a loaded model, held for the duration of one request.
type Lease struct {
	s     *Supervisor
	p     *proc
	once  sync.Once
	Model *Model
	// Loaded is true if this request had to start the model.
	Loaded bool
}

// Release returns the lease; the idle timer starts when no leases remain.
func (l *Lease) Release() { l.once.Do(func() { l.s.release(l.p) }) }

// NewSupervisor makes a supervisor. Nothing is started until Acquire.
func NewSupervisor(cfg SupervisorConfig) *Supervisor {
	if cfg.StartTimeout <= 0 {
		cfg.StartTimeout = 3 * time.Minute
	}
	if cfg.Log == nil {
		cfg.Log = os.Stderr
	}
	sock := cfg.Socket
	tr := &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, "unix", sock)
		},
		MaxIdleConns:    2,
		IdleConnTimeout: 30 * time.Second,
	}
	return &Supervisor{cfg: cfg, client: &http.Client{Transport: tr}}
}

// Client talks to llama-server; use base URL "http://llama".
func (s *Supervisor) Client() *http.Client { return s.client }

// Starts counts how many times llama-server was started.
func (s *Supervisor) Starts() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.starts
}

// State is "idle" (not running), "loading" or "ready", plus the model id when running.
func (s *Supervisor) State() (string, string) {
	s.mu.Lock()
	p := s.proc
	s.mu.Unlock()
	if p == nil {
		return "idle", ""
	}
	select {
	case <-p.ready:
		if p.err != nil {
			return "idle", ""
		}
		return "ready", p.model.ID
	default:
		return "loading", p.model.ID
	}
}

// Acquire starts llama-server if needed and waits until it is ready.
func (s *Supervisor) Acquire(ctx context.Context) (*Lease, error) {
	s.mu.Lock()
	if s.idle != nil {
		s.idle.Stop()
		s.idle = nil
	}
	p := s.proc
	loaded := false
	if p == nil {
		var err error
		p, err = s.startLocked()
		if err != nil {
			s.mu.Unlock()
			return nil, err
		}
		s.proc = p
		loaded = true
	}
	s.active++
	s.mu.Unlock()

	select {
	case <-p.ready:
	case <-ctx.Done():
		s.release(p)
		return nil, ctx.Err()
	}
	if p.err != nil {
		s.release(p)
		return nil, p.err
	}
	return &Lease{s: s, p: p, Model: p.model, Loaded: loaded}, nil
}

func (s *Supervisor) startLocked() (*proc, error) {
	model, path, err := s.cfg.ChooseModel()
	if err != nil {
		return nil, err
	}
	_ = os.Remove(s.cfg.Socket)
	cmd := exec.Command(s.cfg.Binary, s.cfg.Args(model, path, s.cfg.Socket)...)
	cmd.Env = append(os.Environ(), s.cfg.Env...)
	cmd.Stdout = s.cfg.Log
	cmd.Stderr = s.cfg.Log
	setProcAttr(cmd)
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start llama-server: %w", err)
	}
	s.starts++
	fmt.Fprintf(s.cfg.Log, "khoj-tutor: started llama-server pid %d with model %s\n", cmd.Process.Pid, model.ID)
	p := &proc{cmd: cmd, model: model, started: time.Now(), exited: make(chan struct{}), ready: make(chan struct{})}
	go func() {
		p.waitErr = cmd.Wait()
		close(p.exited)
		fmt.Fprintf(s.cfg.Log, "khoj-tutor: llama-server exited: %v\n", p.waitErr)
		s.mu.Lock()
		if s.proc == p {
			s.proc = nil
		}
		s.mu.Unlock()
	}()
	go s.waitHealthy(p)
	return p, nil
}

func (s *Supervisor) waitHealthy(p *proc) {
	deadline := time.Now().Add(s.cfg.StartTimeout)
	tick := time.NewTicker(150 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-p.exited:
			p.err = fmt.Errorf("llama-server exited while loading: %v", p.waitErr)
			close(p.ready)
			return
		case <-tick.C:
		}
		if s.healthy() {
			fmt.Fprintf(s.cfg.Log, "khoj-tutor: model %s ready in %s\n", p.model.ID, time.Since(p.started).Round(time.Millisecond))
			close(p.ready)
			return
		}
		if time.Now().After(deadline) {
			p.err = errors.New("llama-server did not become ready in time")
			close(p.ready)
			s.mu.Lock()
			if s.proc == p {
				s.proc = nil
			}
			s.mu.Unlock()
			s.kill(p)
			return
		}
	}
}

func (s *Supervisor) healthy() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "http://llama/health", nil)
	resp, err := s.client.Do(req)
	if err != nil {
		return false
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func (s *Supervisor) release(p *proc) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.active--
	if s.active == 0 && s.proc == p && s.cfg.IdleTimeout > 0 {
		if s.idle != nil {
			s.idle.Stop()
		}
		s.idle = time.AfterFunc(s.cfg.IdleTimeout, s.onIdle)
	}
}

func (s *Supervisor) onIdle() {
	s.mu.Lock()
	if s.active > 0 || s.proc == nil {
		s.mu.Unlock()
		return
	}
	p := s.proc
	s.proc = nil
	s.idle = nil
	s.mu.Unlock()
	fmt.Fprintf(s.cfg.Log, "khoj-tutor: idle, unloading model %s\n", p.model.ID)
	s.kill(p)
}

// Stop unloads the model now, even if requests are using it (SIGTERM, then SIGKILL after 5 s).
func (s *Supervisor) Stop() { s.stop(false) }

// Kill unloads the model at once with SIGKILL (exam mode).
func (s *Supervisor) Kill() { s.stop(true) }

func (s *Supervisor) stop(now bool) {
	s.mu.Lock()
	if s.idle != nil {
		s.idle.Stop()
		s.idle = nil
	}
	p := s.proc
	s.proc = nil
	s.mu.Unlock()
	if p == nil {
		return
	}
	if now {
		signalGroup(p.cmd, syscall.SIGKILL)
		<-p.exited
		return
	}
	s.kill(p)
}

// Busy reports whether llama-server is running or a request holds it.
func (s *Supervisor) Busy() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.proc != nil || s.active > 0
}

func (s *Supervisor) kill(p *proc) {
	select {
	case <-p.exited:
		return
	default:
	}
	signalGroup(p.cmd, syscall.SIGTERM)
	select {
	case <-p.exited:
	case <-time.After(5 * time.Second):
		signalGroup(p.cmd, syscall.SIGKILL)
		<-p.exited
	}
}
