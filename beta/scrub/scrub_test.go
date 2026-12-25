package scrub

import (
	"strings"
	"testing"
)

func TestText(t *testing.T) {
	sc := New([]Known{{"Asha's laptop", "computer"}, {"Asha", "name"}, {"Sharma Family 5G", "wifi"},
		{"4f1c2d3e4a5b6c7d8e9f0a1b2c3d4e5f", "id"}, {"student", "name"}, {"ab", "name"}})
	cases := []struct {
		in, want string
	}{
		{"Asha's laptop is slow", "<computer> is slow"},
		{"asha opened books", "<name> opened books"},
		{"connection 'Sharma Family 5G' failed", "connection '<wifi>' failed"},
		{"ssid=\"Other Net\" failed", "ssid=\"<wifi>\" failed"},
		{"ssid HomeNet-24 rejected", "ssid <wifi> rejected"},
		{"mail priya@mail.example now", "mail <email> now"},
		{"GET https://site.example/a?b=c failed", "GET <url> failed"},
		{"GET http://127.0.0.1:8730/books/?q=secret failed", "GET http://127.0.0.1:8730/books/ failed"},
		{"bssid=a4:2b:b0:11:22:33 lost", "bssid=<mac> lost"},
		{"from 192.0.2.44 and 127.0.0.1 and 10.42.0.1", "from <ip> and 127.0.0.1 and 10.42.0.1"},
		{"version 2026.12.24.3 ok", "version 2026.12.24.3 ok"},
		{"at 10:42:07 ok", "at 10:42:07 ok"},
		{"to 2001:db8:85a3::8a2e:370:7334 now", "to <ip> now"},
		{"to fe80::1c2b:3cff:fe4d:5e6f%wlp2s0", "to <ip>%wlp2s0"},
		{"uuid 3f2504e0-4f89-11d3-9a0c-0305e82c3301", "uuid <uuid>"},
		{"machine 4f1c2d3e4a5b6c7d8e9f0a1b2c3d4e5f", "machine <id>"},
		{"boot 0123456789abcdef0123456789abcdef", "boot <id>"},
		{"password=Secret#2026 rejected", "password=<secret> rejected"},
		{"PIN wrong, 2 tries left", "PIN wrong, 2 tries left"},
		{"Authorization: Bearer eyJhbGciOiJIUzI1NiJ9.e30.c2ln", "Authorization: Bearer <secret>"},
		{"useradd kp-asha failed", "useradd kp-<profile> failed"},
		{"Failed to start session of user rahul: error", "Failed to start session of user <user>: error"},
		{"Started User Manager for UID 1001.", "Started User Manager for UID 1001."},
		{"session of user student started", "session of user student started"},
		{"read /var/home/student/Documents/My Documents/Riya.pdf: denied", "read /var/home/<user>/<path>: denied"},
		{"mount /run/media/student/RIYA PENDRIVE: wrong fs", "mount /run/media/<user>/<drive>: wrong fs"},
		{"call 98765 43210 or +91-91234-56789", "call <phone> or <phone>"},
		{"Aadhaar 2345 6789 0123 ok", "Aadhaar <id-number> ok"},
		{"PAN ABCDE1234F ok", "PAN <id-number> ok"},
		{"key AbCdEfGh0123456789ijklMNOPqrstuvWX99", "key <secret>"},
		{"commit 3b5f1e0c9a8d7c6b5a4f3e2d1c0b9a8f7e6d5c4b3a2f1e0d9c8b7a6f5e4d3c2b1 ok",
			"commit 3b5f1e0c9a8d7c6b5a4f3e2d1c0b9a8f7e6d5c4b3a2f1e0d9c8b7a6f5e4d3c2b1 ok"},
		{"iwlwifi 0000:02:00.0: Microcode error", "iwlwifi 0000:02:00.0: Microcode error"},
		{"status 139 from llama-server", "status 139 from llama-server"},
		{"student logged in", "student logged in"},
	}
	for _, c := range cases {
		got, _ := sc.Text(c.in)
		if got != c.want {
			t.Errorf("Text(%q)\n got %q\nwant %q", c.in, got, c.want)
		}
	}
}

func TestUserText(t *testing.T) {
	sc := New(nil)
	cases := []struct{ in, want string }{
		{"my pin 4821 does not work", "my pin <secret> does not work"},
		{"मेरा पिन 4821 है", "मेरा पिन <secret> है"},
		{"account 1234 5678 9012 34", "account <number>"},
		{"roll number 2026/0001/2345", "roll number <number>"},
		{"class 7 book page 45", "class 7 book page 45"},
		{"the wifi password is hunter22", "the wifi password is <secret>"},
		{"I forgot the PIN", "I forgot the PIN"},
		{"किताब नहीं खुली", "किताब नहीं खुली"},
	}
	for _, c := range cases {
		got, _ := sc.UserText(c.in)
		if got != c.want {
			t.Errorf("UserText(%q)\n got %q\nwant %q", c.in, got, c.want)
		}
	}
}

func TestCountsAndControlCharacters(t *testing.T) {
	got, c := New(nil).Text("a@b.example\x1b[31m c@d.example 192.0.2.1")
	if strings.Contains(got, "\x1b") {
		t.Errorf("control character kept: %q", got)
	}
	if c["email"] != 2 || c["ip"] != 1 {
		t.Errorf("counts %v", c)
	}
}

func TestShortAndCommonKnownValuesIgnored(t *testing.T) {
	sc := New([]Known{{"Om", "name"}, {"Student", "name"}, {"Khoj OS computer", "computer"}})
	if got, _ := sc.Text("Om ran the Student app on Khoj OS computer"); got != "Om ran the Student app on Khoj OS computer" {
		t.Errorf("got %q", got)
	}
}

func FuzzText(f *testing.F) {
	f.Add("connection 'x' 192.0.2.1 a@b.example /home/u/f: kp-a 98765 43210")
	sc := New([]Known{{"secretname", "name"}})
	f.Fuzz(func(t *testing.T, s string) {
		out, _ := sc.UserText(s)
		if strings.Contains(strings.ToLower(out), "secretname") {
			t.Fatalf("known value kept: %q", out)
		}
	})
}
