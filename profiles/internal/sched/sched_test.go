package sched

import (
	"testing"
	"time"
)

var ist = time.FixedZone("IST", 5*3600+1800)

func at(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04", s, ist)
	if err != nil {
		panic(err)
	}
	return t
}

func TestWithin(t *testing.T) {
	week := []string{"mon", "tue", "wed", "thu", "fri"}
	rs := []Range{{Days: week, Start: "17:00", End: "19:00"}, {Days: []string{"fri"}, Start: "22:00", End: "01:00"}}
	cases := map[string]bool{
		"2026-12-21 16:59": false, // Monday
		"2026-12-21 17:00": true,
		"2026-12-21 18:59": true,
		"2026-12-21 19:00": false,
		"2026-12-25 23:30": true,  // Friday, past-midnight range
		"2026-12-26 00:30": true,  // Saturday, still Friday's range
		"2026-12-26 01:00": false, // ends
		"2026-12-26 17:30": false, // Saturday
	}
	for s, want := range cases {
		if got := Within(rs, at(s)); got != want {
			t.Errorf("Within(%s) = %v, want %v", s, got, want)
		}
	}
	if !Within(nil, at("2026-12-21 03:00")) {
		t.Error("empty list must allow any time")
	}
}

func TestNextChange(t *testing.T) {
	rs := []Range{{Days: DayKeys, Start: "06:00", End: "21:00"}}
	got, ok := NextChange(rs, at("2026-12-21 20:00"))
	if !ok || !got.Equal(at("2026-12-21 21:00")) {
		t.Fatalf("NextChange = %v %v", got, ok)
	}
	got, ok = NextChange(rs, at("2026-12-21 22:00"))
	if !ok || !got.Equal(at("2026-12-22 06:00")) {
		t.Fatalf("NextChange = %v %v", got, ok)
	}
	if _, ok := NextChange(nil, at("2026-12-21 22:00")); ok {
		t.Fatal("no ranges never changes")
	}
}

func TestCurrentNext(t *testing.T) {
	rs := []Range{{Days: DayKeys, Start: "17:00", End: "18:00"}, {Days: DayKeys, Start: "18:00", End: "19:00"}}
	i, end := Current(rs, at("2026-12-21 17:30"))
	if i != 0 || !end.Equal(at("2026-12-21 18:00")) {
		t.Fatalf("Current = %d %v", i, end)
	}
	i, start := Next(rs, at("2026-12-21 17:30"))
	if i != 1 || !start.Equal(at("2026-12-21 18:00")) {
		t.Fatalf("Next = %d %v", i, start)
	}
}

func TestValidate(t *testing.T) {
	bad := []Range{
		{Days: nil, Start: "06:00", End: "07:00"},
		{Days: []string{"xyz"}, Start: "06:00", End: "07:00"},
		{Days: []string{"mon", "mon"}, Start: "06:00", End: "07:00"},
		{Days: []string{"mon"}, Start: "24:00", End: "07:00"},
		{Days: []string{"mon"}, Start: "06:00", End: "7:00"},
		{Days: []string{"mon"}, Start: "06:60", End: "07:00"},
	}
	for _, r := range bad {
		if r.Validate() == nil {
			t.Errorf("%+v should be invalid", r)
		}
	}
	if err := (Range{Days: []string{"sun"}, Start: "00:00", End: "24:00"}).Validate(); err != nil {
		t.Error(err)
	}
}
