package downloads

import (
	"testing"
	"time"

	"github.com/conteman/trace-hub/internal/collector"
)

func TestNormalize_Basic(t *testing.T) {
	n := NewNormalizer()
	items := []collector.CollectedItem{
		{
			ExternalID:  "file1",
			Title:       "report.pdf",
			URL:         "file:///Users/me/Downloads/report.pdf",
			OccurredAt:  time.Date(2026, 3, 15, 10, 0, 0, 0, time.UTC),
			PayloadJSON: `{"name":"report.pdf"}`,
			Metadata: map[string]any{
				"abs_path": "/Users/me/Downloads/report.pdf",
				"size":     int64(1024),
				"ext":      ".pdf",
			},
		},
	}

	events, raws, err := n.Normalize(items, 42)
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("events = %d, want 1", len(events))
	}
	if len(raws) != 1 {
		t.Fatalf("raws = %d, want 1", len(raws))
	}

	ev := events[0]
	if ev.SourceID != 42 {
		t.Errorf("source_id = %d, want 42", ev.SourceID)
	}
	if ev.EventType != "download" {
		t.Errorf("event_type = %q, want download", ev.EventType)
	}
	if ev.ObjectType != "file" {
		t.Errorf("object_type = %q, want file", ev.ObjectType)
	}
	if ev.Fingerprint == "" {
		t.Error("fingerprint should not be empty")
	}
}

func TestNormalize_Deterministic(t *testing.T) {
	n := NewNormalizer()
	item := collector.CollectedItem{
		ExternalID: "f1",
		Title:      "a.zip",
		OccurredAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		Metadata:   map[string]any{"abs_path": "/tmp/a.zip", "size": int64(0), "ext": ".zip"},
	}

	ev1, _, _ := n.Normalize([]collector.CollectedItem{item}, 1)
	ev2, _, _ := n.Normalize([]collector.CollectedItem{item}, 1)
	if ev1[0].Fingerprint != ev2[0].Fingerprint {
		t.Fatalf("fingerprints differ: %q vs %q", ev1[0].Fingerprint, ev2[0].Fingerprint)
	}
}
