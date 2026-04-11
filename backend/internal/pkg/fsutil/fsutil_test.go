package fsutil

import (
	"os"
	"strings"
	"testing"
)

func TestExpandHome_WithTilde(t *testing.T) {
	got, err := ExpandHome("~/Downloads")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	home, _ := os.UserHomeDir()
	want := home + "/Downloads"
	if got != want {
		t.Fatalf("ExpandHome(~/Downloads) = %q, want %q", got, want)
	}
}

func TestExpandHome_WithoutTilde(t *testing.T) {
	got, err := ExpandHome("/absolute/path")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "/absolute/path" {
		t.Fatalf("expected path unchanged, got %q", got)
	}
}

func TestExpandHome_NoDoubleSlash(t *testing.T) {
	got, err := ExpandHome("~/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(got, "//") {
		t.Fatalf("double slash in result: %q", got)
	}
}
