package kidpin

import (
	"testing"
	"time"
)

func TestHashVerify(t *testing.T) {
	h, err := Hash("4821")
	if err != nil {
		t.Fatal(err)
	}
	if !Verify("4821", h) || Verify("4822", h) || Verify("4821", "junk") {
		t.Fatal("verify")
	}
}

func TestValid(t *testing.T) {
	for _, s := range []string{"0000", "4821"} {
		if !Valid(s) {
			t.Errorf("%q should be valid", s)
		}
	}
	for _, s := range []string{"", "123", "12345", "12a4", "١٢٣٤"} {
		if Valid(s) {
			t.Errorf("%q should be invalid", s)
		}
	}
}

func TestBackoff(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	var f Failures
	for i := 0; i < FreeTries-1; i++ {
		if left := f.Fail(now); left != FreeTries-1-i {
			t.Fatalf("try %d left %d", i, left)
		}
		if f.Wait(now) != 0 {
			t.Fatal("no wait yet")
		}
	}
	f.Fail(now)
	if f.Wait(now) != 30*time.Second {
		t.Fatalf("wait %v", f.Wait(now))
	}
	f.Fail(now)
	if f.Wait(now) != 60*time.Second {
		t.Fatalf("wait %v", f.Wait(now))
	}
	for i := 0; i < 20; i++ {
		f.Fail(now)
	}
	if f.Wait(now) != time.Hour {
		t.Fatalf("capped wait %v", f.Wait(now))
	}
}
