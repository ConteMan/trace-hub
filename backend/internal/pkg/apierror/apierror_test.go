package apierror

import "testing"

func TestLocalizedFieldErrorNormalizesAcceptLanguageHeader(t *testing.T) {
	fieldError := LocalizedFieldError("zh-CN,zh;q=0.9", "name", "required", nil)
	if fieldError.Message != "必填字段不能为空。" {
		t.Fatalf("expected localized zh-CN field error, got %q", fieldError.Message)
	}
}

func TestNormalizeLocaleFallsBackToEnglish(t *testing.T) {
	if got := normalizeLocale("en-US,en;q=0.8"); got != "en" {
		t.Fatalf("expected en locale, got %q", got)
	}
}
