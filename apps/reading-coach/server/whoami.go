package main

import (
	"bufio"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
)

// peerUID finds the OS account that owns the browser's end of this loopback connection, the way identd does: the
// kernel lists every TCP socket with its owner in /proc/self/net/tcp (not /proc/net: the unit's ProcSubset=pid hides
// it). The client's socket has the client's port as its local port and our port as its remote port. This only works because the service shares the host's network and
// user namespaces (no PrivateNetwork, no PrivateUsers).
func peerUID(r *http.Request) (int, bool) {
	_, cport, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return 0, false
	}
	la, ok := r.Context().Value(http.LocalAddrContextKey).(net.Addr)
	if !ok {
		return 0, false
	}
	_, sport, err := net.SplitHostPort(la.String())
	if err != nil {
		return 0, false
	}
	cp, err1 := strconv.Atoi(cport)
	sp, err2 := strconv.Atoi(sport)
	if err1 != nil || err2 != nil {
		return 0, false
	}
	for _, f := range []string{"/proc/self/net/tcp", "/proc/self/net/tcp6"} {
		if uid, ok := findSocketUID(f, cp, sp); ok {
			return uid, true
		}
	}
	return 0, false
}

func hexPort(addr string) (int, bool) {
	i := strings.LastIndexByte(addr, ':')
	if i < 0 {
		return 0, false
	}
	n, err := strconv.ParseUint(addr[i+1:], 16, 16)
	return int(n), err == nil
}

// findSocketUID scans one /proc/net/tcp* table for an established socket local=client port, remote=server port.
func findSocketUID(file string, clientPort, serverPort int) (int, bool) {
	f, err := os.Open(file)
	if err != nil {
		return 0, false
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Scan() // header
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		// sl local rem st tx:rx tr:when retrnsmt uid ...
		if len(fields) < 8 || fields[3] != "01" {
			continue
		}
		lp, ok1 := hexPort(fields[1])
		rp, ok2 := hexPort(fields[2])
		if !ok1 || !ok2 || lp != clientPort || rp != serverPort {
			continue
		}
		uid, err := strconv.Atoi(fields[7])
		if err != nil {
			return 0, false
		}
		return uid, true
	}
	return 0, false
}

// userName looks the uid up in /etc/passwd (static build, no NSS). Accounts not listed there get "user<uid>".
func userName(uid int) string {
	if f, err := os.Open("/etc/passwd"); err == nil {
		defer f.Close()
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			p := strings.Split(sc.Text(), ":")
			if len(p) >= 3 && p[2] == strconv.Itoa(uid) && p[0] != "" {
				return p[0]
			}
		}
	}
	return "user" + strconv.Itoa(uid)
}

// profileFile is the active family profile, written by khoj-profiles (docs/contracts.md, "Family profiles").
var profileFile = "/run/khoj/profile.json"

// ProfileOf names the family profile a request comes from: the OS account that owns the browser's socket
// (kp-<id> is profile <id>, the image's student account is "student"), else the active profile, else "student".
func ProfileOf(r *http.Request) string {
	if uid, ok := peerUID(r); ok {
		if p := profileForUser(userName(uid)); p != "" {
			return p
		}
	}
	if b, err := os.ReadFile(profileFile); err == nil {
		var pf struct {
			Profile *string `json:"profile"`
		}
		if json.Unmarshal(b, &pf) == nil && pf.Profile != nil && profileRe.MatchString(*pf.Profile) {
			return *pf.Profile
		}
	}
	return "student"
}

func profileForUser(user string) string {
	if id, ok := strings.CutPrefix(user, "kp-"); ok && profileRe.MatchString(id) {
		return id
	}
	if profileRe.MatchString(user) && !strings.HasPrefix(user, "user") {
		return user
	}
	return ""
}
