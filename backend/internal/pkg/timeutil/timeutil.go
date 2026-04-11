package timeutil

import "time"

// RFC3339 formats t as RFC3339 with UTC timezone.
func RFC3339(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

// StartOfDay returns midnight UTC of the given time.
func StartOfDay(t time.Time) time.Time {
	y, m, d := t.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
