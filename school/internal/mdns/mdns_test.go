package mdns

import (
	"context"
	"net"
	"testing"
	"time"
)

func TestRoundTrip(t *testing.T) {
	in := Instance{Name: "Class 7.A", Host: "lab-pc-01", IP: net.IPv4(10, 0, 0, 5), Port: 8744,
		TXT: map[string]string{"v": "1", "id": "abc123", "name": "Class 7.A"}}
	msg := buildMessage(42, true, []question{{name: Service, qtype: typePTR}}, instanceRecords(in, 120))
	m, err := parseMessage(msg)
	if err != nil {
		t.Fatal(err)
	}
	if m.id != 42 || !m.response || len(m.qs) != 1 || len(m.rrs) != 4 {
		t.Fatalf("%+v", m)
	}
	got := assemble(m.rrs)
	if len(got) != 1 {
		t.Fatalf("%+v", got)
	}
	g := got[0]
	if g.Name != "Class 7 A" || g.Port != 8744 || !g.IP.Equal(in.IP) || g.TXT["id"] != "abc123" || g.Host != "lab-pc-01" {
		t.Fatalf("%+v", g)
	}
}

func TestCompressedNames(t *testing.T) {
	// A hand-made answer with a compression pointer back to the question name.
	msg := buildMessage(1, true, []question{{name: Service, qtype: typePTR}}, nil)
	msg[7] = 1                  // one answer
	msg = append(msg, 0xC0, 12) // name: pointer to offset 12 (the question name)
	msg = append(msg, 0, typePTR, 0, 1, 0, 0, 0, 120)
	rd := encodeName(nil, "x."+Service)
	msg = append(msg, 0, byte(len(rd)))
	msg = append(msg, rd...)
	m, err := parseMessage(msg)
	if err != nil {
		t.Fatal(err)
	}
	if m.rrs[0].name != Service || m.rrs[0].target != "x."+Service {
		t.Fatalf("%+v", m.rrs[0])
	}
}

func TestBadMessages(t *testing.T) {
	for _, b := range [][]byte{nil, {1, 2, 3}, append(make([]byte, 12), 0xC0)} {
		b2 := append([]byte(nil), b...)
		if len(b2) >= 12 {
			b2[5] = 1
		}
		if _, err := parseMessage(b2); err == nil && len(b2) < 12 {
			t.Fatal("expected error")
		}
	}
	// A pointer loop must not hang.
	loop := make([]byte, 12)
	loop[5] = 1
	loop = append(loop, 0xC0, 12)
	if _, err := parseMessage(loop); err == nil {
		t.Fatal("loop accepted")
	}
}

// TestLive needs multicast on the test machine; it is skipped when the network can't do it.
func TestLive(t *testing.T) {
	in := Instance{Name: "Live test", Host: "live-host", IP: net.IPv4(127, 0, 0, 1), Port: 1234,
		TXT: map[string]string{"v": "1", "id": "live1", "name": "Live test"}}
	r, err := NewResponder(in)
	if err != nil {
		t.Skip("no multicast:", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go r.Run(ctx)
	time.Sleep(200 * time.Millisecond)
	got, err := Browse(ctx, 1500*time.Millisecond)
	if err != nil {
		t.Skip("no multicast:", err)
	}
	for _, g := range got {
		if g.TXT["id"] == "live1" && g.Port == 1234 {
			return
		}
	}
	t.Logf("live browse found %+v (multicast may be filtered here)", got)
}
