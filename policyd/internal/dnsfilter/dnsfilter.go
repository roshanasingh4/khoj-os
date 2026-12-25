// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package dnsfilter is khoj-policyd's DNS filter: a small forwarder on a
// loopback address that systemd-resolved uses as its only server while the
// family filter is on. It answers NXDOMAIN for every name on the safety
// blocklists and forwards everything else, unchanged, to the family
// resolvers (docs/contracts.md, "Child online safety"). It keeps no log of
// names.
package dnsfilter

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"log/slog"
	"net"
	"strings"
	"sync"
	"time"
)

// DefaultAddr is where the filter listens. It is not 127.0.0.53/54
// (systemd-resolved's own stubs).
const DefaultAddr = "127.0.0.153:53"

// Limits.
const (
	maxUDPInFlight = 64
	maxTCPConns    = 16
	tcpIdle        = 10 * time.Second
	headerLen      = 12
)

// DNS header bits.
const (
	flagQR     = 0x8000
	opcodeMask = 0x7800
	flagRD     = 0x0100
	flagRA     = 0x0080
	flagCD     = 0x0010
	rcodeServ  = 2
	rcodeNX    = 3
)

// Filter answers DNS queries.
type Filter struct {
	// Blocked reports whether a name (lower case, no trailing dot) is on a
	// list.
	Blocked func(name string) bool
	// Upstreams are the resolvers to forward to, "host:port", tried in
	// order.
	Upstreams []string
	// Timeout is how long one upstream may take (default 2 s).
	Timeout time.Duration
	Log     *slog.Logger
	// Dial is the dialer for upstream connections (default net.Dialer).
	Dial func(ctx context.Context, network, addr string) (net.Conn, error)
}

func (f *Filter) timeout() time.Duration {
	if f.Timeout > 0 {
		return f.Timeout
	}
	return 2 * time.Second
}

func (f *Filter) log() *slog.Logger {
	if f.Log != nil {
		return f.Log
	}
	return slog.Default()
}

func (f *Filter) dial(ctx context.Context, network, addr string) (net.Conn, error) {
	if f.Dial != nil {
		return f.Dial(ctx, network, addr)
	}
	var d net.Dialer
	return d.DialContext(ctx, network, addr)
}

// question reads the one question of a query: its name (lower case, no
// trailing dot) and where the question ends. ok is false for anything that
// is not a plain query with one question, or a name with a compression
// pointer.
func question(q []byte) (name string, end int, ok bool) {
	if len(q) < headerLen {
		return "", 0, false
	}
	flags := binary.BigEndian.Uint16(q[2:])
	if flags&flagQR != 0 || flags&opcodeMask != 0 || binary.BigEndian.Uint16(q[4:]) != 1 {
		return "", 0, false
	}
	var b strings.Builder
	i := headerLen
	for {
		if i >= len(q) {
			return "", 0, false
		}
		n := int(q[i])
		i++
		if n == 0 {
			break
		}
		if n > 63 || i+n > len(q) || b.Len()+n+1 > 255 {
			return "", 0, false
		}
		if b.Len() > 0 {
			b.WriteByte('.')
		}
		for _, c := range q[i : i+n] {
			if c >= 'A' && c <= 'Z' {
				c += 'a' - 'A'
			}
			b.WriteByte(c)
		}
		i += n
	}
	if i+4 > len(q) {
		return "", 0, false
	}
	return b.String(), i + 4, true
}

// reply makes an answer with rcode and the query's question, and nothing
// else.
func reply(q []byte, end int, rcode uint16) []byte {
	out := make([]byte, end)
	copy(out, q[:end])
	flags := binary.BigEndian.Uint16(q[2:])
	binary.BigEndian.PutUint16(out[2:], flagQR|flags&(opcodeMask|flagRD|flagCD)|flagRA|rcode)
	binary.BigEndian.PutUint16(out[4:], 1)
	binary.BigEndian.PutUint16(out[6:], 0)
	binary.BigEndian.PutUint16(out[8:], 0)
	binary.BigEndian.PutUint16(out[10:], 0)
	return out
}

// Answer answers one query: NXDOMAIN for a listed name, else the
// upstream's answer. It returns nil for a message it will not answer.
func (f *Filter) Answer(ctx context.Context, q []byte, tcp bool) []byte {
	name, end, ok := question(q)
	if !ok {
		if len(q) < headerLen || binary.BigEndian.Uint16(q[2:])&flagQR != 0 {
			return nil // not a query: no answer
		}
		// Other opcodes and odd queries go upstream as they are, so nothing
		// breaks, but they cannot carry a listed name past the filter.
		if hasListedName(q, f.Blocked) {
			return nil
		}
		return f.forward(ctx, q, tcp)
	}
	if name != "" && f.Blocked != nil && f.Blocked(name) {
		return reply(q, end, rcodeNX)
	}
	if out := f.forward(ctx, q, tcp); out != nil {
		return out
	}
	return reply(q, end, rcodeServ)
}

// hasListedName is a conservative check for queries question cannot read:
// any run of labels in the message that spells a listed name.
func hasListedName(q []byte, blocked func(string) bool) bool {
	if blocked == nil {
		return false
	}
	for start := headerLen; start < len(q); start++ {
		var labels []string
		for i := start; i < len(q); {
			n := int(q[i])
			if n == 0 || n > 63 || i+1+n > len(q) {
				break
			}
			labels = append(labels, strings.ToLower(string(q[i+1:i+1+n])))
			i += 1 + n
		}
		if len(labels) >= 2 && blocked(strings.Join(labels, ".")) {
			return true
		}
	}
	return false
}

func (f *Filter) forward(ctx context.Context, q []byte, tcp bool) []byte {
	for _, up := range f.Upstreams {
		var out []byte
		var err error
		if tcp {
			out, err = f.exchangeTCP(ctx, up, q)
		} else {
			out, err = f.exchangeUDP(ctx, up, q)
		}
		if err == nil {
			return out
		}
		if ctx.Err() != nil {
			return nil
		}
	}
	return nil
}

var errMismatch = errors.New("dnsfilter: reply does not match the query")

func (f *Filter) exchangeUDP(ctx context.Context, up string, q []byte) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, f.timeout())
	defer cancel()
	c, err := f.dial(ctx, "udp", up)
	if err != nil {
		return nil, err
	}
	defer c.Close()
	if dl, ok := ctx.Deadline(); ok {
		_ = c.SetDeadline(dl)
	}
	if _, err := c.Write(q); err != nil {
		return nil, err
	}
	buf := make([]byte, 65535)
	for {
		n, err := c.Read(buf)
		if err != nil {
			return nil, err
		}
		// A connected UDP socket only takes replies from the upstream; skip
		// any that are not for this query.
		if n >= headerLen && buf[0] == q[0] && buf[1] == q[1] && buf[2]&0x80 != 0 {
			return append([]byte(nil), buf[:n]...), nil
		}
	}
}

func (f *Filter) exchangeTCP(ctx context.Context, up string, q []byte) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, f.timeout())
	defer cancel()
	c, err := f.dial(ctx, "tcp", up)
	if err != nil {
		return nil, err
	}
	defer c.Close()
	if dl, ok := ctx.Deadline(); ok {
		_ = c.SetDeadline(dl)
	}
	msg := make([]byte, 2+len(q))
	binary.BigEndian.PutUint16(msg, uint16(len(q)))
	copy(msg[2:], q)
	if _, err := c.Write(msg); err != nil {
		return nil, err
	}
	out, err := readTCP(c)
	if err != nil {
		return nil, err
	}
	if len(out) < headerLen || out[0] != q[0] || out[1] != q[1] {
		return nil, errMismatch
	}
	return out, nil
}

func readTCP(r io.Reader) ([]byte, error) {
	var l [2]byte
	if _, err := io.ReadFull(r, l[:]); err != nil {
		return nil, err
	}
	b := make([]byte, binary.BigEndian.Uint16(l[:]))
	if _, err := io.ReadFull(r, b); err != nil {
		return nil, err
	}
	return b, nil
}

// ServeUDP answers queries on pc until it is closed.
func (f *Filter) ServeUDP(ctx context.Context, pc net.PacketConn) error {
	sem := make(chan struct{}, maxUDPInFlight)
	buf := make([]byte, 4096)
	for {
		n, from, err := pc.ReadFrom(buf)
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				return nil
			}
			var ne net.Error
			if errors.As(err, &ne) && ne.Timeout() {
				continue
			}
			return err
		}
		select {
		case sem <- struct{}{}:
		default:
			continue // too busy: the client will ask again
		}
		q := append([]byte(nil), buf[:n]...)
		go func() {
			defer func() { <-sem }()
			if out := f.Answer(ctx, q, false); out != nil {
				_, _ = pc.WriteTo(out, from)
			}
		}()
	}
}

// ServeTCP answers queries on l until it is closed.
func (f *Filter) ServeTCP(ctx context.Context, l net.Listener) error {
	sem := make(chan struct{}, maxTCPConns)
	var wg sync.WaitGroup
	defer wg.Wait()
	for {
		c, err := l.Accept()
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				return nil
			}
			var ne net.Error
			if errors.As(err, &ne) && ne.Timeout() {
				continue
			}
			return err
		}
		select {
		case sem <- struct{}{}:
		default:
			c.Close()
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			defer c.Close()
			for {
				_ = c.SetDeadline(time.Now().Add(tcpIdle))
				q, err := readTCP(c)
				if err != nil {
					return
				}
				out := f.Answer(ctx, q, true)
				if out == nil {
					return
				}
				msg := make([]byte, 2+len(out))
				binary.BigEndian.PutUint16(msg, uint16(len(out)))
				copy(msg[2:], out)
				if _, err := c.Write(msg); err != nil {
					return
				}
			}
		}()
	}
}

// Listen opens the filter's UDP and TCP sockets on addr and serves them
// until ctx ends. It returns once both are listening, or the error.
func (f *Filter) Listen(ctx context.Context, addr string) error {
	pc, err := net.ListenPacket("udp", addr)
	if err != nil {
		return err
	}
	l, err := net.Listen("tcp", addr)
	if err != nil {
		pc.Close()
		return err
	}
	go func() {
		<-ctx.Done()
		pc.Close()
		l.Close()
	}()
	go func() {
		if err := f.ServeUDP(ctx, pc); err != nil {
			f.log().Error("dns filter (udp) stopped", "err", err)
		}
	}()
	go func() {
		if err := f.ServeTCP(ctx, l); err != nil {
			f.log().Error("dns filter (tcp) stopped", "err", err)
		}
	}()
	return nil
}
