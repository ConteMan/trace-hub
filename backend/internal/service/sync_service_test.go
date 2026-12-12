package service

import (
	"testing"
	"time"

	"github.com/conteman/trace-hub/internal/model"
	"github.com/conteman/trace-hub/internal/sourceconfig"
)

func TestSyncServiceSourceDueUsesPerSourceInterval(t *testing.T) {
	now := time.Now().UTC()
	lastSync := now.Add(-45 * time.Minute)
	svc := &SyncService{registry: sourceconfig.NewRegistry()}

	if !svc.sourceDue(model.Source{Type: model.SourceTypeBrowserHistory, SyncIntervalMinutes: 30, LastSyncAt: &lastSync}, now) {
		t.Fatal("expected source to be due after configured interval")
	}
	if svc.sourceDue(model.Source{Type: model.SourceTypeBrowserHistory, SyncIntervalMinutes: 60, LastSyncAt: &lastSync}, now) {
		t.Fatal("expected source to wait for longer configured interval")
	}
}
