package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/conteman/trace-hub/internal/model"
	"github.com/conteman/trace-hub/internal/repository"
	"github.com/conteman/trace-hub/internal/service"
	"github.com/conteman/trace-hub/internal/sourceconfig"
)

func setupSourceTestRouter(t *testing.T) (*gin.Engine, *gorm.DB) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := db.AutoMigrate(&model.Source{}, &model.Event{}, &model.RawRecord{}, &model.SyncRun{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	sourceRepo := repository.NewSourceRepository(db)
	registry := sourceconfig.NewRegistry()
	sourceSvc := service.NewSourceServiceWithRegistry(sourceRepo, registry)
	h := NewSourceHandler(sourceSvc, nil)

	r := gin.New()
	r.GET("/api/source-descriptors", h.ListDescriptors)
	r.POST("/api/source-descriptors/:type/validate", h.ValidateDescriptor)
	r.POST("/api/sources", h.Create)
	r.PATCH("/api/sources/:id", h.Update)

	return r, db
}

func TestSourceHandler_UpdatePartial(t *testing.T) {
	r, db := setupSourceTestRouter(t)

	src := model.Source{
		Type:       model.SourceTypeGitHubStars,
		Name:       "GitHub",
		Enabled:    true,
		ConfigJSON: `{"username":"conteman"}`,
	}
	if err := db.Create(&src).Error; err != nil {
		t.Fatalf("create source: %v", err)
	}

	body, _ := json.Marshal(map[string]any{"enabled": false})
	req, _ := http.NewRequest(http.MethodPatch, "/api/sources/1", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body=%s", w.Code, w.Body.String())
	}

	sourceRepo := repository.NewSourceRepository(db)
	updated, err := sourceRepo.GetByID(context.Background(), src.ID)
	if err != nil {
		t.Fatalf("get source: %v", err)
	}

	if updated.Enabled {
		t.Fatal("enabled should be false after patch")
	}
	if updated.Type != model.SourceTypeGitHubStars {
		t.Fatalf("type = %q, want %q", updated.Type, model.SourceTypeGitHubStars)
	}
	if updated.Name != "GitHub" {
		t.Fatalf("name = %q, want GitHub", updated.Name)
	}
	if updated.ConfigJSON != `{"username":"conteman"}` {
		t.Fatalf("config_json = %q, want preserved value", updated.ConfigJSON)
	}
}

func TestSourceHandler_ListDescriptors(t *testing.T) {
	r, _ := setupSourceTestRouter(t)

	req, _ := http.NewRequest(http.MethodGet, "/api/source-descriptors", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}

	var descriptors []map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &descriptors); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if len(descriptors) != 4 {
		t.Fatalf("descriptor count = %d, want 4", len(descriptors))
	}
}

func TestSourceHandler_CreateRejectsInvalidConfig(t *testing.T) {
	r, _ := setupSourceTestRouter(t)

	body, _ := json.Marshal(map[string]any{
		"type":        model.SourceTypeGitHubStars,
		"name":        "GitHub",
		"config_json": `{"per_page":100}`,
	})
	req, _ := http.NewRequest(http.MethodPost, "/api/sources", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400, body=%s", w.Code, w.Body.String())
	}

	var payload map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if payload["error"] == nil {
		t.Fatalf("payload = %#v, want error field", payload)
	}
}

func TestSourceHandler_ValidateDescriptor(t *testing.T) {
	r, _ := setupSourceTestRouter(t)

	body, _ := json.Marshal(map[string]any{
		"config_json": `{"browser":"arc"}`,
	})
	req, _ := http.NewRequest(http.MethodPost, "/api/source-descriptors/browser_history/validate", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400, body=%s", w.Code, w.Body.String())
	}
}
