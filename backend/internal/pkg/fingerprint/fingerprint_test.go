package fingerprint

import (
	"testing"
)

func TestCompute_Deterministic(t *testing.T) {
	fp1 := Compute("github", "star", "repo/name", "2026-01-01T00:00:00Z")
	fp2 := Compute("github", "star", "repo/name", "2026-01-01T00:00:00Z")
	if fp1 != fp2 {
		t.Fatalf("expected deterministic output, got %q vs %q", fp1, fp2)
	}
}

func TestCompute_HexLength(t *testing.T) {
	fp := Compute("a", "b", "c")
	if len(fp) != 40 {
		t.Fatalf("expected 40-char hex, got %d: %q", len(fp), fp)
	}
}

func TestCompute_DifferentInputs(t *testing.T) {
	fp1 := Compute("github", "star", "repo-a", "2026-01-01T00:00:00Z")
	fp2 := Compute("github", "star", "repo-b", "2026-01-01T00:00:00Z")
	if fp1 == fp2 {
		t.Fatal("expected different fingerprints for different inputs")
	}
}
