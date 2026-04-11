package selftest

import (
	"testing"
	"time"
)

func TestBuildFixtureSet(t *testing.T) {
	now := time.Date(2026, 4, 11, 12, 0, 0, 0, time.UTC)
	fixtures := BuildFixtureSet(now)

	if got, want := len(fixtures.Sources), 4; got != want {
		t.Fatalf("sources len = %d, want %d", got, want)
	}
	if got, want := len(fixtures.Events), 8; got != want {
		t.Fatalf("events len = %d, want %d", got, want)
	}
	if got, want := fixtures.Expectations.EventsToday, 4; got != want {
		t.Fatalf("events today = %d, want %d", got, want)
	}
	if got, want := fixtures.Expectations.Events7D, 7; got != want {
		t.Fatalf("events 7d = %d, want %d", got, want)
	}
	if got, want := fixtures.Expectations.RawRecordID, uint(1001); got != want {
		t.Fatalf("raw record id = %d, want %d", got, want)
	}
	if got, want := fixtures.Expectations.TopDomain, "github.com"; got != want {
		t.Fatalf("top domain = %q, want %q", got, want)
	}
}
