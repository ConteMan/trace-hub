package timeutil

import (
	"testing"
	"time"
)

func TestRFC3339(t *testing.T) {
	ts := time.Date(2026, 3, 15, 14, 30, 0, 0, time.UTC)
	got := RFC3339(ts)
	want := "2026-03-15T14:30:00Z"
	if got != want {
		t.Fatalf("RFC3339(%v) = %q, want %q", ts, got, want)
	}
}

func TestRFC3339_NonUTC(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	ts := time.Date(2026, 3, 15, 22, 30, 0, 0, loc)
	got := RFC3339(ts)
	want := "2026-03-15T14:30:00Z"
	if got != want {
		t.Fatalf("RFC3339(%v) = %q, want %q", ts, got, want)
	}
}

func TestStartOfDay(t *testing.T) {
	ts := time.Date(2026, 3, 15, 14, 30, 45, 123, time.UTC)
	got := StartOfDay(ts)
	want := time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("StartOfDay(%v) = %v, want %v", ts, got, want)
	}
}
