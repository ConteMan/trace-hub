package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/conteman/trace-hub/internal/model"
	"github.com/conteman/trace-hub/internal/repository"
)

func setupTestRouter(t *testing.T) (*gin.Engine, *gorm.DB) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := db.AutoMigrate(&model.Source{}, &model.Event{}, &model.RawRecord{}, &model.SyncRun{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	eventRepo := repository.NewEventRepository(db)
	h := NewEventHandler(eventRepo)

	r := gin.New()
	r.GET("/api/events", h.List)
	r.GET("/api/events/:id", h.GetByID)

	return r, db
}

func TestEventHandler_List(t *testing.T) {
	r, db := setupTestRouter(t)

	// Insert test data.
	for i := 0; i < 3; i++ {
		db.Create(&model.Event{
			SourceID:    1,
			EventType:   "star",
			ObjectType:  "repo",
			OccurredAt:  time.Now().UTC(),
			Fingerprint: "fp-handler-" + string(rune('a'+i)),
			Title:       "test",
		})
	}

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/events?page=1&page_size=10", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	body := w.Body.String()
	if !containsStr(body, `"total":3`) {
		t.Fatalf("expected total:3 in body, got: %s", body)
	}
}

func TestEventHandler_GetByID(t *testing.T) {
	r, db := setupTestRouter(t)

	db.Create(&model.Event{
		SourceID:    1,
		EventType:   "visit",
		ObjectType:  "webpage",
		OccurredAt:  time.Now().UTC(),
		Fingerprint: "fp-get-1",
		Title:       "My Page",
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/events/1", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if !containsStr(w.Body.String(), `"title":"My Page"`) {
		t.Fatalf("body missing title: %s", w.Body.String())
	}
}

func TestEventHandler_GetByID_NotFound(t *testing.T) {
	r, _ := setupTestRouter(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/events/99999", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
}

func TestEventHandler_GetByID_InvalidID(t *testing.T) {
	r, _ := setupTestRouter(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/events/abc", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}

	var payload map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if payload["error_code"] != "invalid_id" {
		t.Fatalf("payload = %#v, want invalid_id", payload)
	}
}

func TestEventHandler_GetByID_NotFound_Localized(t *testing.T) {
	r, _ := setupTestRouter(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/events/99999", nil)
	req.Header.Set("Accept-Language", "zh-CN")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}

	var payload struct {
		ErrorCode string `json:"error_code"`
		Message   string `json:"message"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if payload.ErrorCode != "event_not_found" || payload.Message != "未找到对应事件。" {
		t.Fatalf("payload = %#v, want localized event_not_found", payload)
	}
}

func containsStr(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(s) > 0 && containsSubstr(s, sub))
}

func containsSubstr(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
