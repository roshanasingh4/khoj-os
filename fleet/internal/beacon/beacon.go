// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package beacon lets lab computers find the school's collector with no
// setup: the collector broadcasts a short UDP announcement on the LAN every
// 30 seconds, and agents send their records to whoever announced. The
// address is taken from the packet's source, which must be a private or
// link-local IPv4 address, so an announcement can't point at the internet.
package beacon

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
)

// Port is the UDP port for announcements (and the collector's TCP port).
const Port = 8762

const magic = "KHOJ-FLEET-COLLECTOR 1 "

// Message is the announcement for a collector listening on tcpPort.
func Message(tcpPort int) []byte { return []byte(magic + strconv.Itoa(tcpPort)) }

// Parse turns an announcement and its source into the collector's URL.
func Parse(msg []byte, src net.IP) (string, bool) {
	s := string(msg)
	if !strings.HasPrefix(s, magic) {
		return "", false
	}
	port, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(s, magic)))
	if err != nil || port < 1 || port > 65535 {
		return "", false
	}
	ip4 := src.To4()
	if ip4 == nil || !(ip4.IsPrivate() || ip4.IsLinkLocalUnicast() || ip4.IsLoopback()) {
		return "", false
	}
	return fmt.Sprintf("http://%s:%d", ip4, port), true
}

// Announce broadcasts until ctx ends.
func Announce(ctx context.Context, tcpPort int, every time.Duration) error {
	conn, err := net.ListenPacket("udp4", ":0")
	if err != nil {
		return err
	}
	defer conn.Close()
	if uc, ok := conn.(*net.UDPConn); ok {
		setBroadcast(uc)
	}
	dst := &net.UDPAddr{IP: net.IPv4bcast, Port: Port}
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		_, _ = conn.WriteTo(Message(tcpPort), dst)
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}

// Listen calls found with each collector URL heard, until ctx ends.
func Listen(ctx context.Context, found func(url string)) error {
	conn, err := net.ListenPacket("udp4", fmt.Sprintf(":%d", Port))
	if err != nil {
		return err
	}
	go func() { <-ctx.Done(); conn.Close() }()
	buf := make([]byte, 128)
	for {
		n, addr, err := conn.ReadFrom(buf)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			continue
		}
		if ua, ok := addr.(*net.UDPAddr); ok {
			if url, ok := Parse(buf[:n], ua.IP); ok {
				found(url)
			}
		}
	}
}
