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

	_, err := registry.Validate("github_stars", `{"username":"conteman","token":"ghp_test","unknown":true}`)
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
	if verr.FieldErrors[0].Code != "unknown_field" {
		t.Fatalf("field_error.code = %q, want unknown_field", verr.FieldErrors[0].Code)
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
	if verr.FieldErrors[0].Code != "min_items" {
		t.Fatalf("field_error.code = %q, want min_items", verr.FieldErrors[0].Code)
	}
}

func TestRegistryValidateRejectsEnvWhenNotAllowed(t *testing.T) {
	registry := NewRegistry()

	_, err := registry.Validate("downloads", `{"path":"env:DOWNLOADS_DIR"}`)
	if err == nil {
		t.Fatal("expected validation error")
	}

	verr := err.(*ValidationError)
	if len(verr.FieldErrors) == 0 || verr.FieldErrors[0].Code != "env_not_allowed" {
		t.Fatalf("field_errors = %#v, want env_not_allowed", verr.FieldErrors)
	}
}

func TestRegistryValidateTrimsStringValues(t *testing.T) {
	registry := NewRegistry()

	result, err := registry.Validate("browser_history", `{"browser":" chrome ","profile":" Default "}`)
	if err != nil {
		t.Fatalf("validate: %v", err)
	}

	if got := result.NormalizedConfig["browser"]; got != "chrome" {
		t.Fatalf("browser = %#v, want chrome", got)
	}
	if got := result.NormalizedConfig["profile"]; got != "Default" {
		t.Fatalf("profile = %#v, want Default", got)
	}
}

func TestRegistryValidateRejectsHugeIntegers(t *testing.T) {
	registry := NewRegistry()

	_, err := registry.Validate("downloads", `{"path":"~/Downloads","limit":100000000000000000000}`)
	if err == nil {
		t.Fatal("expected validation error")
	}

	verr := err.(*ValidationError)
	if len(verr.FieldErrors) == 0 || verr.FieldErrors[0].Code != "integer_expected" {
		t.Fatalf("field_errors = %#v, want integer_expected", verr.FieldErrors)
	}
}
