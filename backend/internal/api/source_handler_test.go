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
	sourceSvc := service.NewSourceService(sourceRepo)
	h := NewSourceHandler(sourceSvc, nil)

	r := gin.New()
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
