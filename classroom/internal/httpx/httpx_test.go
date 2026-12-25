package httpx

import (
	"net/http/httptest"
	"testing"
)

func TestClientIP(t *testing.T) {
	for _, c := range []struct{ remote, header, want string }{
		{"127.0.0.1:5000", "10.42.0.23", "10.42.0.23"}, // the hub proxy, on this computer
		{"127.0.0.1:5000", "", "127.0.0.1"},
		{"127.0.0.1:5000", "not an address", "127.0.0.1"},
		{"192.168.1.20:5000", "10.42.0.23", "192.168.1.20"}, // a LAN client can't pick its own address
	} {
		r := httptest.NewRequest("GET", "/classroom/api/join/1234", nil)
		r.RemoteAddr = c.remote
		if c.header != "" {
			r.Header.Set(HubClientHeader, c.header)
		}
		if got := ClientIP(r); got != c.want {
			t.Errorf("ClientIP(%s, %q) = %s, want %s", c.remote, c.header, got, c.want)
		}
	}
}
