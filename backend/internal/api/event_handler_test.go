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
	sourceRepo := repository.NewSourceRepository(db)
	rawRepo := repository.NewRawRecordRepository(db)
	h := NewEventHandler(eventRepo, sourceRepo, rawRepo)

	r := gin.New()
	r.GET("/api/events", h.List)
	r.GET("/api/events/calendar", h.Calendar)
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

func TestEventHandler_ListSortParams(t *testing.T) {
	r, db := setupTestRouter(t)

	now := time.Date(2026, 5, 31, 12, 0, 0, 0, time.UTC)
	db.Create(&model.Event{
		SourceID:    1,
		EventType:   "visit",
		ObjectType:  "webpage",
		OccurredAt:  now.Add(-1 * time.Hour),
		CreatedAt:   now.Add(2 * time.Hour),
		Fingerprint: "fp-handler-sort-a",
		Title:       "created newest",
	})
	db.Create(&model.Event{
		SourceID:    1,
		EventType:   "visit",
		ObjectType:  "webpage",
		OccurredAt:  now,
		CreatedAt:   now.Add(1 * time.Hour),
		Fingerprint: "fp-handler-sort-b",
		Title:       "created oldest",
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/events?page=1&page_size=10&sort_by=created_at&sort_dir=asc", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var payload struct {
		Items []model.Event `json:"items"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if len(payload.Items) != 2 || payload.Items[0].Title != "created oldest" {
		t.Fatalf("items = %#v, want created_at asc order", payload.Items)
	}
}

func TestEventHandler_Calendar(t *testing.T) {
	r, db := setupTestRouter(t)

	source := model.Source{Type: "browser_history", Name: "Chrome", Enabled: true}
	if err := db.Create(&source).Error; err != nil {
		t.Fatalf("create source: %v", err)
	}
	when := time.Date(2026, 5, 31, 9, 0, 0, 0, time.UTC)
	db.Create(&model.Event{
		SourceID:    source.ID,
		EventType:   "visit",
		ObjectType:  "webpage",
		OccurredAt:  when,
		Fingerprint: "fp-handler-cal-a",
		Title:       "Trace Hub",
	})
	db.Create(&model.Event{
		SourceID:    source.ID,
		EventType:   "visit",
		ObjectType:  "webpage",
		OccurredAt:  when.Add(1 * time.Hour),
		Fingerprint: "fp-handler-cal-b",
		Title:       "Trace Hub Docs",
	})

	from := "2026-05-31T00:00:00Z"
	to := "2026-05-31T23:59:59Z"
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/events/calendar?from="+from+"&to="+to+"&source_type=browser_history&event_type=visit&q=Trace", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var payload []repository.EventCalendarDay
	if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if len(payload) != 1 || payload[0].Date != "2026-05-31" || payload[0].Count != 2 {
		t.Fatalf("payload = %#v, want one day count 2", payload)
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
