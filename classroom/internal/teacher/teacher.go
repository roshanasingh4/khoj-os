// Package teacher is khoj-classroom-teacher: the class's own server, on the teacher PC or the hub.
//
// It holds the class key, the paired lab PCs, the class register, quizzes and the weekly summary, all on this
// computer only. The teacher drives it from a phone (the remote, on the LAN) after scanning a QR code shown on
// the teacher screen (the display, on loopback only). Lab PCs talk to it through their khoj-classroom-agent.
package teacher

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/roshanasingh4/khoj-os/classroom/internal/mdns"
	"github.com/roshanasingh4/khoj-os/classroom/internal/proto"
	"github.com/roshanasingh4/khoj-os/classroom/internal/store"
)

// Config is set from the command line.
type Config struct {
	StateDir    string
	LANAddr     string // ":8744"
	DisplayAddr string // "127.0.0.1:8745"
	WWW         string // classroom/www
	Shared      string // web/www/shared
	BooksDir    string // /usr/share/khoj-os/books
	AdvertiseIP string // the address phones and PCs use; found from the interfaces when empty
	PublicURL   string // what phones open, when it isn't http://AdvertiseIP:port (on a hub: "http://khoj.lan")
	Host        string // mDNS host label
	ClassName   string // the name before the teacher sets one
	NoMDNS      bool
	Dev         bool // CI only: allow the display API from other origins
}

const (
	pairWindow   = 10 * time.Minute
	claimWindow  = 10 * time.Minute
	onlineWithin = 15 * time.Second
	maxRuns      = 100
)

// State is everything saved to disk.
type State struct {
	Seed          []byte                        `json:"seed"`
	ClassName     string                        `json:"class_name"`
	SeqFloor      uint64                        `json:"seq_floor"`
	Agents        map[string]*Agent             `json:"agents"`
	Roster        []proto.Student               `json:"roster"`
	RosterVersion int                           `json:"roster_version"`
	Quizzes       []Quiz                        `json:"quizzes"`
	Runs          []Run                         `json:"runs"`
	LastRun       *Run                          `json:"last_run"`
	Active        *Active                       `json:"active"`
	Desired       map[string]*proto.DeviceState `json:"desired"`
	Register      map[string]map[string]string  `json:"register"` // date -> student id -> "P" or "A" (the teacher's marks)
	Seen          map[string]map[string]bool    `json:"seen"`     // date -> student id -> signed in on a PC or answered on a phone
	Days          map[string]*Day               `json:"days"`
	Phones        map[string]*Phone             `json:"phones"`
}

type Agent struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Pub     []byte    `json:"pub"`
	LastSeq uint64    `json:"last_seq"`
	Paired  time.Time `json:"paired"`
}

type Phone struct {
	Key     []byte    `json:"key"`
	MaxCtr  uint64    `json:"max_ctr"`
	Created time.Time `json:"created"`
}

// Day holds a day's class totals for the weekly summary. Nothing in it names a student or a teacher.
type Day struct {
	Active      bool     `json:"active"`
	Shows       int      `json:"shows"`
	Lessons     []string `json:"lessons"`
	Locks       int      `json:"locks"`
	Quizzes     int      `json:"quizzes"`
	ScorePctSum float64  `json:"score_pct_sum"`
	ScoreN      int      `json:"score_n"`
}

type online struct {
	LastSeen      time.Time
	Addr          string
	Port          int
	Students      []string
	Locked        bool
	ShowApplied   string
	Exam          bool
	RosterVersion int
}

type pendingHello struct {
	hello proto.PairHello
	chal  proto.PairChallenge
	until time.Time
}

type claim struct {
	sid    string
	secret []byte
	until  time.Time
}

// Server is the running teacher service.
type Server struct {
	cfg  Config
	path string

	mu      sync.Mutex
	st      State
	priv    ed25519.PrivateKey
	pub     ed25519.PublicKey
	classID string
	seq     uint64
	online  map[string]*online
	// pairing
	pairOpen  bool
	pairCode  string
	pairUntil time.Time
	pairSalt  string
	pairFails int
	pending   map[string]pendingHello
	// phones
	claim  *claim
	recent map[string]map[uint64]bool
	// join rate limits
	joinFails map[string][]time.Time

	saveCh chan struct{}
	mdns   *mdns.Responder
	books  booksCache
	client *http.Client
	now    func() time.Time
}

// New loads (or creates) the class.
func New(cfg Config) (*Server, error) {
	s := &Server{cfg: cfg, path: filepath.Join(cfg.StateDir, "teacher.json"), online: map[string]*online{},
		pending: map[string]pendingHello{}, recent: map[string]map[uint64]bool{}, joinFails: map[string][]time.Time{},
		saveCh: make(chan struct{}, 1), client: &http.Client{Timeout: 3 * time.Second}, now: time.Now}
	if err := store.Load(s.path, &s.st); err != nil {
		// A state file that can't be read is kept for repair, and the class starts again.
		log.Printf("state unreadable (%v); keeping it as teacher.json.bad and starting a new class", err)
		os.Rename(s.path, s.path+".bad")
		s.st = State{}
	}
	if len(s.st.Seed) != ed25519.SeedSize {
		_, priv, err := ed25519.GenerateKey(nil)
		if err != nil {
			return nil, err
		}
		s.st.Seed = priv.Seed()
	}
	s.priv = ed25519.NewKeyFromSeed(s.st.Seed)
	s.pub = s.priv.Public().(ed25519.PublicKey)
	s.classID = proto.ClassID(s.pub)
	if s.st.ClassName == "" {
		s.st.ClassName = cfg.ClassName
		if s.st.ClassName == "" {
			s.st.ClassName = "Computer lab"
		}
	}
	for _, m := range []*map[string]*Agent{&s.st.Agents} {
		if *m == nil {
			*m = map[string]*Agent{}
		}
	}
	if s.st.Desired == nil {
		s.st.Desired = map[string]*proto.DeviceState{}
	}
	if s.st.Register == nil {
		s.st.Register = map[string]map[string]string{}
	}
	if s.st.Seen == nil {
		s.st.Seen = map[string]map[string]bool{}
	}
	if s.st.Days == nil {
		s.st.Days = map[string]*Day{}
	}
	if s.st.Phones == nil {
		s.st.Phones = map[string]*Phone{}
	}
	// Every sequence number used before a restart is below the saved floor.
	s.seq = s.st.SeqFloor
	if len(s.st.Agents) == 0 {
		s.openPairingLocked() // a new class starts ready to add computers
	}
	if err := store.Save(s.path, s.st); err != nil {
		return nil, err
	}
	return s, nil
}

// ClassID is the class's public name.
func (s *Server) ClassID() string { return s.classID }

func (s *Server) nextSeqLocked() uint64 {
	s.seq++
	if s.seq >= s.st.SeqFloor {
		s.st.SeqFloor = s.seq + 1000
		if err := store.Save(s.path, s.st); err != nil {
			log.Printf("save: %v", err)
		}
	}
	return s.seq
}

// dirty asks the saver to write the state soon.
func (s *Server) dirty() {
	select {
	case s.saveCh <- struct{}{}:
	default:
	}
}

func (s *Server) saver(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			s.mu.Lock()
			store.Save(s.path, s.st)
			s.mu.Unlock()
			return
		case <-s.saveCh:
			time.Sleep(200 * time.Millisecond)
			s.mu.Lock()
			b, _ := json.Marshal(s.st)
			s.mu.Unlock()
			var cp State
			json.Unmarshal(b, &cp)
			if err := store.Save(s.path, cp); err != nil {
				log.Printf("save: %v", err)
			}
		}
	}
}

func (s *Server) today() string { return s.now().Format("2006-01-02") }

func (s *Server) dayLocked(d string) *Day {
	if s.st.Days[d] == nil {
		s.st.Days[d] = &Day{}
	}
	return s.st.Days[d]
}

func (s *Server) advertiseIP() string {
	if s.cfg.AdvertiseIP != "" {
		return s.cfg.AdvertiseIP
	}
	return lanAddr()
}

func (s *Server) lanPort() string {
	_, p, ok := strings.Cut(s.cfg.LANAddr, ":")
	if !ok || p == "" {
		return "8744"
	}
	return p
}

// BaseURL is the address phones open.
func (s *Server) BaseURL() string {
	if s.cfg.PublicURL != "" {
		return strings.TrimRight(s.cfg.PublicURL, "/")
	}
	return "http://" + s.advertiseIP() + ":" + s.lanPort()
}

func (s *Server) instance() mdns.Instance {
	host := s.cfg.Host
	if host == "" {
		host, _ = os.Hostname()
	}
	host = strings.ToLower(strings.ReplaceAll(host, ".", "-"))
	var port int
	fmt.Sscan(s.lanPort(), &port)
	return mdns.Instance{Name: s.st.ClassName + " (" + host + ")", Host: host, IP: parseIP(s.advertiseIP()), Port: port,
		TXT: map[string]string{"v": "1", "id": s.classID, "name": s.st.ClassName}}
}

// Run serves until ctx ends.
func (s *Server) Run(ctx context.Context) error {
	go s.saver(ctx)
	if !s.cfg.NoMDNS {
		s.mu.Lock()
		in := s.instance()
		s.mu.Unlock()
		if r, err := mdns.NewResponder(in); err != nil {
			log.Printf("mdns: %v (lab PCs can still be pointed at %s)", err, s.BaseURL())
		} else {
			s.mdns = r
			go r.Run(ctx)
		}
	}
	lan := &http.Server{Addr: s.cfg.LANAddr, Handler: s.LANHandler(), ReadHeaderTimeout: 10 * time.Second}
	disp := &http.Server{Addr: s.cfg.DisplayAddr, Handler: s.DisplayHandler(), ReadHeaderTimeout: 10 * time.Second}
	errc := make(chan error, 2)
	go func() { errc <- lan.ListenAndServe() }()
	go func() { errc <- disp.ListenAndServe() }()
	log.Printf("khoj-classroom-teacher: class %s, phones and PCs at %s, display at %s", s.classID, s.BaseURL(), s.cfg.DisplayAddr)
	select {
	case <-ctx.Done():
		sctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		lan.Shutdown(sctx)
		disp.Shutdown(sctx)
		return nil
	case err := <-errc:
		return err
	}
}

// ---- desired state and pushes ----

func (s *Server) rosterName(id string) string {
	for _, st := range s.st.Roster {
		if st.ID == id {
			return st.Name
		}
	}
	return ""
}

// stateForLocked is the whole state one PC should be in.
func (s *Server) stateForLocked(id string) proto.DeviceState {
	var ds proto.DeviceState
	if d := s.st.Desired[id]; d != nil {
		ds.Lock, ds.Show = d.Lock, d.Show
	}
	if a := s.st.Active; a != nil {
		qr := &proto.QuizRun{ID: a.RunID, Title: a.Quiz.Title, Open: true}
		for _, q := range a.Quiz.Questions {
			qr.Questions = append(qr.Questions, q.QuizQuestion)
		}
		ds.Quiz = qr
	} else if r := s.st.LastRun; r != nil && s.now().Sub(r.Ended) < 30*time.Minute {
		qr := &proto.QuizRun{ID: r.ID, Title: r.Title, Open: false, Total: r.Questions, Answers: r.Key}
		for _, q := range r.PerQuestion {
			qr.Questions = append(qr.Questions, proto.QuizQuestion{ID: q.ID, Kind: q.Kind, Text: q.Text, TextHi: q.TextHi, Options: q.Options})
		}
		if sc, ok := r.Seats[id]; ok {
			v := sc
			qr.Score = &v
		}
		ds.Quiz = qr
	}
	return ds
}

func (s *Server) syncForLocked(id string) (proto.Envelope, error) {
	sy := proto.Sync{Type: "sync", Class: s.classID, Seq: s.nextSeqLocked(), To: id, ClassName: s.st.ClassName,
		State: s.stateForLocked(id), RosterVersion: s.st.RosterVersion}
	if o := s.online[id]; o == nil || o.RosterVersion != s.st.RosterVersion {
		sy.Roster = s.st.Roster
		if sy.Roster == nil {
			sy.Roster = []proto.Student{}
		}
	}
	return proto.SignSync(s.priv, sy)
}

type push struct {
	url string
	env proto.Envelope
}

// pushesLocked prepares signed syncs for the given PCs (all paired PCs when ids is empty) that are online.
func (s *Server) pushesLocked(ids []string) []push {
	if len(ids) == 0 {
		for id := range s.st.Agents {
			ids = append(ids, id)
		}
	}
	var out []push
	for _, id := range ids {
		o := s.online[id]
		if o == nil || o.Addr == "" || o.Port == 0 || s.now().Sub(o.LastSeen) > time.Minute {
			continue // it gets the state with its next report
		}
		env, err := s.syncForLocked(id)
		if err != nil {
			continue
		}
		out = append(out, push{url: fmt.Sprintf("http://%s/v1/command", joinHostPort(o.Addr, o.Port)), env: env})
	}
	return out
}

// send delivers pushes concurrently, without holding the lock.
func (s *Server) send(ps []push) {
	var wg sync.WaitGroup
	for _, p := range ps {
		wg.Add(1)
		go func(p push) {
			defer wg.Done()
			b, _ := json.Marshal(p.env)
			resp, err := s.client.Post(p.url, "application/json", bytes.NewReader(b))
			if err != nil {
				return
			}
			resp.Body.Close()
		}(p)
	}
	wg.Wait()
}

// targetsLocked keeps only paired PCs; empty means every paired PC.
func (s *Server) targetsLocked(ids []string) []string {
	if len(ids) == 0 {
		var all []string
		for id := range s.st.Agents {
			all = append(all, id)
		}
		sort.Strings(all)
		return all
	}
	var out []string
	for _, id := range ids {
		if s.st.Agents[id] != nil {
			out = append(out, id)
		}
	}
	return out
}

func (s *Server) desiredLocked(id string) *proto.DeviceState {
	if s.st.Desired[id] == nil {
		s.st.Desired[id] = &proto.DeviceState{}
	}
	return s.st.Desired[id]
}
