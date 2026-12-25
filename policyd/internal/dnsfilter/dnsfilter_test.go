// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dnsfilter

import (
	"context"
	"encoding/binary"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// query builds a DNS query for name (type A, RD set, an EDNS OPT record).
func query(id uint16, name string) []byte {
	q := make([]byte, headerLen)
	binary.BigEndian.PutUint16(q, id)
	binary.BigEndian.PutUint16(q[2:], flagRD)
	binary.BigEndian.PutUint16(q[4:], 1)
	binary.BigEndian.PutUint16(q[10:], 1)
	for _, l := range strings.Split(strings.TrimSuffix(name, "."), ".") {
		q = append(q, byte(len(l)))
		q = append(q, l...)
	}
	q = append(q, 0, 0, 1, 0, 1)
	// OPT: root name, type 41, size 1232, no flags, no data.
	return append(q, 0, 0, 41, 0x04, 0xd0, 0, 0, 0, 0, 0, 0)
}

// upstream is a fake family resolver: it answers every query with
// rcode 0 and one A record 192.0.2.1, and counts what it got.
type upstream struct {
	addr  string
	count atomic.Int32
}

func answer(q []byte) []byte {
	_, end, ok := question(q)
	if !ok {
		end = len(q)
	}
	out := append([]byte(nil), q[:end]...)
	binary.BigEndian.PutUint16(out[2:], flagQR|flagRD|flagRA)
	binary.BigEndian.PutUint16(out[6:], 1)
	binary.BigEndian.PutUint16(out[10:], 0)
	return append(out, 0xc0, 12, 0, 1, 0, 1, 0, 0, 0, 60, 0, 4, 192, 0, 2, 1)
}

func newUpstream(t *testing.T) *upstream {
	t.Helper()
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	l, err := net.Listen("tcp", pc.LocalAddr().String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pc.Close(); l.Close() })
	u := &upstream{addr: pc.LocalAddr().String()}
	go func() {
		buf := make([]byte, 4096)
		for {
			n, from, err := pc.ReadFrom(buf)
			if err != nil {
				return
			}
			u.count.Add(1)
			_, _ = pc.WriteTo(answer(buf[:n]), from)
		}
	}()
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				q, err := readTCP(c)
				if err != nil {
					return
				}
				u.count.Add(1)
				out := answer(q)
				msg := append([]byte{byte(len(out) >> 8), byte(len(out))}, out...)
				_, _ = c.Write(msg)
			}()
		}
	}()
	return u
}

func blocked(name string) bool {
	return name == "casino.example" || strings.HasSuffix(name, ".casino.example")
}

func rcode(b []byte) int { return int(binary.BigEndian.Uint16(b[2:]) & 0xf) }

func TestBlockedNamesGetNXDOMAIN(t *testing.T) {
	u := newUpstream(t)
	f := &Filter{Blocked: blocked, Upstreams: []string{u.addr}}
	ctx := context.Background()
	for _, name := range []string{"casino.example", "WWW.Casino.Example.", "a.b.casino.example"} {
		q := query(0x1234, name)
		out := f.Answer(ctx, q, false)
		if out == nil || rcode(out) != rcodeNX || out[0] != 0x12 || out[1] != 0x34 {
			t.Fatalf("%s: %x", name, out)
		}
		flags := binary.BigEndian.Uint16(out[2:])
		if flags&flagQR == 0 || flags&flagRD == 0 || flags&flagRA == 0 {
			t.Errorf("%s: flags %#x", name, flags)
		}
		if binary.BigEndian.Uint16(out[4:]) != 1 || binary.BigEndian.Uint16(out[6:]) != 0 || binary.BigEndian.Uint16(out[10:]) != 0 {
			t.Errorf("%s: counts %x", name, out[4:12])
		}
		if got, _, ok := question(append(append([]byte(nil), out[:2]...), append([]byte{0, 0}, out[4:]...)...)); !ok || got != strings.ToLower(strings.TrimSuffix(name, ".")) {
			t.Errorf("%s: question %q", name, got)
		}
	}
	if u.count.Load() != 0 {
		t.Errorf("a listed name went upstream %d times", u.count.Load())
	}
}

func TestOtherNamesAreForwarded(t *testing.T) {
	u := newUpstream(t)
	f := &Filter{Blocked: blocked, Upstreams: []string{u.addr}}
	ctx := context.Background()
	for _, tcp := range []bool{false, true} {
		q := query(0xbeef, "ncert.nic.in")
		out := f.Answer(ctx, q, tcp)
		if out == nil || rcode(out) != 0 || binary.BigEndian.Uint16(out[6:]) != 1 || out[0] != 0xbe {
			t.Fatalf("tcp %v: %x", tcp, out)
		}
	}
	if u.count.Load() != 2 {
		t.Errorf("upstream asked %d times", u.count.Load())
	}
	// notcasino.example is not under casino.example.
	if out := f.Answer(ctx, query(1, "notcasino.example"), false); rcode(out) != 0 {
		t.Errorf("rcode %d", rcode(out))
	}
}

func TestUpstreamDownGivesSERVFAILAndTriesTheNext(t *testing.T) {
	dead, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	deadAddr := dead.LocalAddr().String()
	dead.Close()
	f := &Filter{Blocked: blocked, Upstreams: []string{deadAddr}, Timeout: 200 * time.Millisecond}
	out := f.Answer(context.Background(), query(7, "example.org"), false)
	if out == nil || rcode(out) != rcodeServ {
		t.Fatalf("got %x", out)
	}
	u := newUpstream(t)
	f.Upstreams = []string{deadAddr, u.addr}
	if out := f.Answer(context.Background(), query(8, "example.org"), false); rcode(out) != 0 {
		t.Fatalf("second upstream not used: %x", out)
	}
}

func TestOddMessages(t *testing.T) {
	u := newUpstream(t)
	f := &Filter{Blocked: blocked, Upstreams: []string{u.addr}}
	ctx := context.Background()
	if f.Answer(ctx, []byte{1, 2, 3}, false) != nil {
		t.Error("answered a short message")
	}
	resp := answer(query(9, "example.org"))
	if f.Answer(ctx, resp, false) != nil {
		t.Error("answered a reply")
	}
	// A query with a compression pointer in the question cannot carry a
	// listed name upstream.
	q := query(10, "casino.example")
	q[4], q[5] = 0, 2 // two questions: not read by question()
	if f.Answer(ctx, q, false) != nil {
		t.Error("an unreadable query with a listed name was forwarded")
	}
	q = query(11, "example.org")
	q[4], q[5] = 0, 2
	if out := f.Answer(ctx, q, false); out == nil {
		t.Error("an unreadable query without a listed name was not forwarded")
	}
}

func TestServeUDPAndTCP(t *testing.T) {
	u := newUpstream(t)
	f := &Filter{Blocked: blocked, Upstreams: []string{u.addr}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// Find a free port for both protocols.
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := pc.LocalAddr().String()
	pc.Close()
	if err := f.Listen(ctx, addr); err != nil {
		t.Skipf("port taken: %v", err)
	}
	c, err := net.Dial("udp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(5 * time.Second))
	_, _ = c.Write(query(21, "www.casino.example"))
	buf := make([]byte, 4096)
	n, err := c.Read(buf)
	if err != nil || rcode(buf[:n]) != rcodeNX {
		t.Fatalf("udp: %v %x", err, buf[:n])
	}
	tc, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer tc.Close()
	_ = tc.SetDeadline(time.Now().Add(5 * time.Second))
	for _, name := range []string{"example.org", "casino.example"} {
		q := query(22, name)
		_, _ = tc.Write(append([]byte{byte(len(q) >> 8), byte(len(q))}, q...))
		out, err := readTCP(tc)
		if err != nil {
			t.Fatal(err)
		}
		want := 0
		if name == "casino.example" {
			want = rcodeNX
		}
		if rcode(out) != want {
			t.Errorf("tcp %s: rcode %d", name, rcode(out))
		}
	}
}
