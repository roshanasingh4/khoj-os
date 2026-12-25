// Package mdns is a small multicast DNS (RFC 6762) and DNS-SD (RFC 6763) implementation for one service type:
// the school hub advertises _khoj-school._tcp.local. and computers browse for it to pair over the LAN. Only the
// standard library is used.
//
// Copied from classroom/internal/mdns with only the service name and comments changed: keep the two in step.
//
// Agents query from an ephemeral port ("legacy unicast", RFC 6762 section 6.7), so they never need port 5353,
// which avahi may hold. The responder answers queries from port 5353 by multicast and the rest by unicast.
package mdns

import (
	"context"
	"encoding/binary"
	"errors"
	"net"
	"strings"
	"sync"
	"time"
)

const (
	Service = "_khoj-school._tcp.local."

	typeA   = 1
	typePTR = 12
	typeTXT = 16
	typeSRV = 33
	typeANY = 255
	classIN = 1
	// The cache-flush bit on unique records (SRV, TXT, A).
	cacheFlush = 0x8000
)

var group = &net.UDPAddr{IP: net.IPv4(224, 0, 0, 251), Port: 5353}

// Instance is one advertised school dashboard.
type Instance struct {
	Name string            // instance label, e.g. "Khoj school (khoj-hub)"
	Host string            // host label, without .local.
	IP   net.IP            // IPv4
	Port int               //
	TXT  map[string]string // v=1, name=<school name>, path=/, pairing=1 while open
}

// ---- message encoding ----

type question struct {
	name  string
	qtype uint16
}

type record struct {
	name  string
	rtype uint16
	class uint16
	ttl   uint32
	data  []byte // raw RDATA (names inside are uncompressed when we write them)
	// decoded forms
	target string
	port   uint16
	txt    []string
	ip     net.IP
}

func encodeName(b []byte, name string) []byte {
	name = strings.TrimSuffix(name, ".")
	if name != "" {
		for _, l := range strings.Split(name, ".") {
			if len(l) > 63 {
				l = l[:63]
			}
			b = append(b, byte(len(l)))
			b = append(b, l...)
		}
	}
	return append(b, 0)
}

func readName(msg []byte, off int) (string, int, error) {
	var labels []string
	end := -1
	for hops := 0; hops < 64; hops++ {
		if off >= len(msg) {
			return "", 0, errors.New("short name")
		}
		l := int(msg[off])
		switch {
		case l == 0:
			if end < 0 {
				end = off + 1
			}
			return strings.Join(labels, ".") + ".", end, nil
		case l&0xC0 == 0xC0:
			if off+1 >= len(msg) {
				return "", 0, errors.New("short pointer")
			}
			if end < 0 {
				end = off + 2
			}
			off = int(binary.BigEndian.Uint16(msg[off:]) & 0x3FFF)
		default:
			if off+1+l > len(msg) {
				return "", 0, errors.New("short label")
			}
			labels = append(labels, string(msg[off+1:off+1+l]))
			off += 1 + l
		}
	}
	return "", 0, errors.New("name loop")
}

func buildMessage(id uint16, response bool, qs []question, ans []record) []byte {
	b := make([]byte, 12, 512)
	binary.BigEndian.PutUint16(b[0:], id)
	if response {
		binary.BigEndian.PutUint16(b[2:], 0x8400) // QR, AA
	}
	binary.BigEndian.PutUint16(b[4:], uint16(len(qs)))
	binary.BigEndian.PutUint16(b[6:], uint16(len(ans)))
	for _, q := range qs {
		b = encodeName(b, q.name)
		b = binary.BigEndian.AppendUint16(b, q.qtype)
		b = binary.BigEndian.AppendUint16(b, classIN)
	}
	for _, r := range ans {
		b = encodeName(b, r.name)
		b = binary.BigEndian.AppendUint16(b, r.rtype)
		b = binary.BigEndian.AppendUint16(b, r.class)
		b = binary.BigEndian.AppendUint32(b, r.ttl)
		b = binary.BigEndian.AppendUint16(b, uint16(len(r.data)))
		b = append(b, r.data...)
	}
	return b
}

type message struct {
	id       uint16
	response bool
	qs       []question
	rrs      []record
}

func parseMessage(msg []byte) (message, error) {
	var m message
	if len(msg) < 12 {
		return m, errors.New("short message")
	}
	m.id = binary.BigEndian.Uint16(msg)
	m.response = msg[2]&0x80 != 0
	qd := int(binary.BigEndian.Uint16(msg[4:]))
	n := int(binary.BigEndian.Uint16(msg[6:])) + int(binary.BigEndian.Uint16(msg[8:])) + int(binary.BigEndian.Uint16(msg[10:]))
	off := 12
	for i := 0; i < qd; i++ {
		name, next, err := readName(msg, off)
		if err != nil || next+4 > len(msg) {
			return m, errors.New("bad question")
		}
		m.qs = append(m.qs, question{name: strings.ToLower(name), qtype: binary.BigEndian.Uint16(msg[next:])})
		off = next + 4
	}
	for i := 0; i < n && i < 64; i++ {
		name, next, err := readName(msg, off)
		if err != nil || next+10 > len(msg) {
			return m, errors.New("bad record")
		}
		r := record{name: name, rtype: binary.BigEndian.Uint16(msg[next:]), class: binary.BigEndian.Uint16(msg[next+2:]),
			ttl: binary.BigEndian.Uint32(msg[next+4:])}
		dl := int(binary.BigEndian.Uint16(msg[next+8:]))
		ds := next + 10
		if ds+dl > len(msg) {
			return m, errors.New("bad rdata")
		}
		r.data = msg[ds : ds+dl]
		switch r.rtype {
		case typePTR:
			r.target, _, _ = readName(msg, ds)
		case typeSRV:
			if dl >= 7 {
				r.port = binary.BigEndian.Uint16(msg[ds+4:])
				r.target, _, _ = readName(msg, ds+6)
			}
		case typeTXT:
			for p := ds; p < ds+dl; {
				l := int(msg[p])
				if p+1+l > ds+dl {
					break
				}
				r.txt = append(r.txt, string(msg[p+1:p+1+l]))
				p += 1 + l
			}
		case typeA:
			if dl == 4 {
				r.ip = net.IPv4(msg[ds], msg[ds+1], msg[ds+2], msg[ds+3])
			}
		}
		m.rrs = append(m.rrs, r)
		off = ds + dl
	}
	return m, nil
}

func instanceRecords(in Instance, ttl uint32) []record {
	full := escapeLabel(in.Name) + "." + Service
	host := in.Host + ".local."
	var srv []byte
	srv = binary.BigEndian.AppendUint16(srv, 0)
	srv = binary.BigEndian.AppendUint16(srv, 0)
	srv = binary.BigEndian.AppendUint16(srv, uint16(in.Port))
	srv = encodeName(srv, host)
	var txt []byte
	for _, k := range []string{"v", "id", "name"} {
		if v, ok := in.TXT[k]; ok {
			kv := k + "=" + v
			if len(kv) > 255 {
				kv = kv[:255]
			}
			txt = append(txt, byte(len(kv)))
			txt = append(txt, kv...)
		}
	}
	ptr := encodeName(nil, full)
	recs := []record{
		{name: Service, rtype: typePTR, class: classIN, ttl: ttl, data: ptr},
		{name: full, rtype: typeSRV, class: classIN | cacheFlush, ttl: ttl, data: srv},
		{name: full, rtype: typeTXT, class: classIN | cacheFlush, ttl: ttl, data: txt},
	}
	if v4 := in.IP.To4(); v4 != nil {
		recs = append(recs, record{name: host, rtype: typeA, class: classIN | cacheFlush, ttl: ttl, data: []byte(v4)})
	}
	return recs
}

// escapeLabel keeps a label to one DNS label: dots would split it.
func escapeLabel(s string) string {
	s = strings.ReplaceAll(s, ".", " ")
	if len(s) > 63 {
		s = s[:63]
	}
	if s == "" {
		s = "school"
	}
	return s
}

// ---- responder ----

// Responder answers queries for one instance. Update changes what it advertises.
type Responder struct {
	mu   sync.Mutex
	in   Instance
	conn *net.UDPConn
}

// NewResponder joins the mDNS group on every multicast interface.
func NewResponder(in Instance) (*Responder, error) {
	c, err := net.ListenMulticastUDP("udp4", nil, group)
	if err != nil {
		return nil, err
	}
	r := &Responder{in: in, conn: c}
	if ifs, err := net.Interfaces(); err == nil {
		for i := range ifs {
			if ifs[i].Flags&net.FlagMulticast != 0 && ifs[i].Flags&net.FlagUp != 0 && ifs[i].Flags&net.FlagLoopback == 0 {
				// Join on each interface (ListenMulticastUDP with nil joins only the default one).
				if c2, err := net.ListenMulticastUDP("udp4", &ifs[i], group); err == nil {
					go r.serve(c2)
				}
			}
		}
	}
	return r, nil
}

// Update replaces the advertised instance and announces it.
func (r *Responder) Update(in Instance) {
	r.mu.Lock()
	r.in = in
	r.mu.Unlock()
	r.Announce()
}

// Announce sends the records unsolicited (at start and when they change).
func (r *Responder) Announce() {
	r.mu.Lock()
	in := r.in
	r.mu.Unlock()
	msg := buildMessage(0, true, nil, instanceRecords(in, 120))
	r.conn.WriteToUDP(msg, group)
}

// Run answers queries until ctx ends, re-announcing every minute.
func (r *Responder) Run(ctx context.Context) {
	go func() {
		<-ctx.Done()
		r.conn.Close()
	}()
	go func() {
		t := time.NewTicker(time.Minute)
		defer t.Stop()
		r.Announce()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				r.Announce()
			}
		}
	}()
	r.serve(r.conn)
}

func (r *Responder) serve(c *net.UDPConn) {
	buf := make([]byte, 9000)
	for {
		n, src, err := c.ReadFromUDP(buf)
		if err != nil {
			return
		}
		m, err := parseMessage(buf[:n])
		if err != nil || m.response {
			continue
		}
		r.mu.Lock()
		in := r.in
		r.mu.Unlock()
		full := strings.ToLower(escapeLabel(in.Name) + "." + Service)
		host := strings.ToLower(in.Host + ".local.")
		match := false
		for _, q := range m.qs {
			if (q.name == Service && (q.qtype == typePTR || q.qtype == typeANY)) || q.name == full || q.name == host {
				match = true
			}
		}
		if !match {
			continue
		}
		recs := instanceRecords(in, 120)
		if src.Port != 5353 {
			// Legacy unicast: echo the id and question, no cache-flush bits, short TTL.
			for i := range recs {
				recs[i].class = classIN
				recs[i].ttl = 10
			}
			c.WriteToUDP(buildMessage(m.id, true, m.qs, recs), src)
		} else {
			r.conn.WriteToUDP(buildMessage(0, true, nil, recs), group)
		}
	}
}

// ---- browser ----

// Browse asks for every advertised school and collects answers for the given time. It queries from every
// multicast interface (and the default route), and merges what comes back.
func Browse(ctx context.Context, wait time.Duration) ([]Instance, error) {
	id := uint16(time.Now().UnixNano())
	q := buildMessage(id, false, []question{{name: Service, qtype: typePTR}}, nil)
	var conns []*net.UDPConn
	if ifs, err := net.Interfaces(); err == nil {
		for _, ifc := range ifs {
			if ifc.Flags&net.FlagMulticast == 0 || ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
				continue
			}
			addrs, _ := ifc.Addrs()
			for _, a := range addrs {
				if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && !n.IP.IsLinkLocalUnicast() {
					if c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: n.IP}); err == nil {
						conns = append(conns, c)
					}
				}
			}
		}
	}
	if c, err := net.ListenUDP("udp4", &net.UDPAddr{}); err == nil {
		conns = append(conns, c)
	}
	var (
		wg  sync.WaitGroup
		mu  sync.Mutex
		all []Instance
	)
	sent := 0
	for _, c := range conns {
		defer c.Close()
		if _, err := c.WriteToUDP(q, group); err != nil {
			continue
		}
		sent++
		wg.Add(1)
		go func(c *net.UDPConn) {
			defer wg.Done()
			found := collect(ctx, c, wait)
			mu.Lock()
			all = append(all, found...)
			mu.Unlock()
		}(c)
	}
	if sent == 0 {
		return nil, errors.New("mdns: could not send a query")
	}
	wg.Wait()
	seen := map[string]bool{}
	var out []Instance
	for _, in := range all {
		k := in.TXT["id"] + "|" + in.IP.String() + "|" + in.Name
		if !seen[k] {
			seen[k] = true
			out = append(out, in)
		}
	}
	return out, nil
}

func collect(ctx context.Context, c *net.UDPConn, wait time.Duration) []Instance {
	deadline := time.Now().Add(wait)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	c.SetReadDeadline(deadline)
	buf := make([]byte, 9000)
	var rrs []record
	for {
		n, _, err := c.ReadFromUDP(buf)
		if err != nil {
			break
		}
		m, err := parseMessage(buf[:n])
		if err != nil || !m.response {
			continue
		}
		rrs = append(rrs, m.rrs...)
	}
	return assemble(rrs)
}

func assemble(rrs []record) []Instance {
	srv := map[string]record{}
	txt := map[string][]string{}
	ips := map[string]net.IP{}
	var names []string
	seen := map[string]bool{}
	for _, r := range rrs {
		ln := strings.ToLower(r.name)
		switch r.rtype {
		case typePTR:
			if ln == Service && !seen[strings.ToLower(r.target)] {
				seen[strings.ToLower(r.target)] = true
				names = append(names, r.target)
			}
		case typeSRV:
			srv[ln] = r
			if !seen[ln] && strings.HasSuffix(ln, "."+Service) {
				seen[ln] = true
				names = append(names, r.name)
			}
		case typeTXT:
			txt[ln] = r.txt
		case typeA:
			ips[ln] = r.ip
		}
	}
	var out []Instance
	for _, n := range names {
		ln := strings.ToLower(n)
		s, ok := srv[ln]
		if !ok {
			continue
		}
		in := Instance{Name: strings.TrimSuffix(n, "."+Service), Port: int(s.port), TXT: map[string]string{}}
		in.Host = strings.TrimSuffix(s.target, ".local.")
		in.IP = ips[strings.ToLower(s.target)]
		for _, kv := range txt[ln] {
			if k, v, ok := strings.Cut(kv, "="); ok {
				in.TXT[k] = v
			}
		}
		if in.IP == nil {
			continue
		}
		out = append(out, in)
	}
	return out
}
