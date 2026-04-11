package git_activity

import (
	"testing"
	"time"

	"github.com/conteman/trace-hub/internal/collector"
)

func TestNormalize_Basic(t *testing.T) {
	n := NewNormalizer()
	items := []collector.CollectedItem{
		{
			ExternalID:  "abc123",
			Title:       "fix: resolve segfault in parser",
			OccurredAt:  time.Date(2026, 3, 20, 12, 0, 0, 0, time.UTC),
			PayloadJSON: `{"hash":"abc123"}`,
			Metadata: map[string]any{
				"hash":        "abc123def456",
				"repo_name":   "trace-hub",
				"author_name": "conteman",
			},
		},
	}

	events, raws, err := n.Normalize(items, 7)
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}
	if len(events) != 1 || len(raws) != 1 {
		t.Fatalf("events=%d raws=%d, want 1,1", len(events), len(raws))
	}

	ev := events[0]
	if ev.EventType != "git_commit" {
		t.Errorf("event_type = %q, want git_commit", ev.EventType)
	}
	if ev.ObjectType != "commit" {
		t.Errorf("object_type = %q, want commit", ev.ObjectType)
	}
	if ev.ObjectID != "abc123def456" {
		t.Errorf("object_id = %q, want abc123def456", ev.ObjectID)
	}
	if ev.Summary != "trace-hub · conteman" {
		t.Errorf("summary = %q", ev.Summary)
	}
}

func TestNormalize_Deterministic(t *testing.T) {
	n := NewNormalizer()
	item := collector.CollectedItem{
		ExternalID: "x",
		Title:      "test commit",
		OccurredAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		Metadata:   map[string]any{"hash": "aaa", "repo_name": "r", "author_name": "a"},
	}

	ev1, _, _ := n.Normalize([]collector.CollectedItem{item}, 1)
	ev2, _, _ := n.Normalize([]collector.CollectedItem{item}, 1)
	if ev1[0].Fingerprint != ev2[0].Fingerprint {
		t.Fatalf("fingerprints differ")
	}
}

func TestNormalize_NoAuthor(t *testing.T) {
	n := NewNormalizer()
	items := []collector.CollectedItem{
		{
			ExternalID: "y",
			Title:      "init",
			OccurredAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			Metadata:   map[string]any{"hash": "bbb", "repo_name": "my-repo"},
		},
	}
	events, _, _ := n.Normalize(items, 1)
	if events[0].Summary != "my-repo" {
		t.Errorf("summary = %q, want my-repo", events[0].Summary)
	}
}
