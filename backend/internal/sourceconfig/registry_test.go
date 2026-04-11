package sourceconfig

import "testing"

func TestRegistryValidateAppliesDefaults(t *testing.T) {
	registry := NewRegistry()

	result, err := registry.Validate("downloads", `{"path":"~/Downloads"}`)
	if err != nil {
		t.Fatalf("validate: %v", err)
	}

	if got := result.NormalizedConfig["days"]; got != 7 {
		t.Fatalf("days = %#v, want 7", got)
	}
	if got := result.NormalizedConfig["limit"]; got != 100 {
		t.Fatalf("limit = %#v, want 100", got)
	}
}

func TestRegistryValidateRequiresDeclaredFields(t *testing.T) {
	registry := NewRegistry()

	_, err := registry.Validate("github_stars", `{"username":"conteman","unknown":true}`)
	if err == nil {
		t.Fatal("expected validation error")
	}

	verr, ok := err.(*ValidationError)
	if !ok {
		t.Fatalf("error type = %T, want *ValidationError", err)
	}
	if len(verr.FieldErrors) != 1 || verr.FieldErrors[0].Field != "unknown" {
		t.Fatalf("field_errors = %#v, want unknown field error", verr.FieldErrors)
	}
}

func TestRegistryValidateGitRoots(t *testing.T) {
	registry := NewRegistry()

	_, err := registry.Validate("git_activity", `{"roots":[]}`)
	if err == nil {
		t.Fatal("expected validation error")
	}

	verr := err.(*ValidationError)
	if len(verr.FieldErrors) == 0 || verr.FieldErrors[0].Field != "roots" {
		t.Fatalf("field_errors = %#v, want roots error", verr.FieldErrors)
	}
}
