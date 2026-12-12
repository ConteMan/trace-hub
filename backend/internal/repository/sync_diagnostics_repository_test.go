package repository

import (
	"testing"
	"time"

	"github.com/conteman/trace-hub/internal/model"
)

func TestSyncRunRepository_ListFiltered(t *testing.T) {
	db := setupTestDB(t)
	repo := NewSyncRunRepository(db)
	now := time.Now().UTC()

	db.Create(&model.SyncRun{SourceID: 1, Status: "success", StartedAt: now})
	db.Create(&model.SyncRun{SourceID: 2, Status: "failed", ErrorCode: "collect_failed", ErrorPhase: "collect", StartedAt: now})
	db.Create(&model.SyncRun{SourceID: 2, Status: "success", StartedAt: now})

	page, err := repo.ListFiltered(SyncRunFilter{SourceID: 2, Status: "failed", Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("list filtered: %v", err)
	}
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].Status != "failed" {
		t.Fatalf("page = %#v", page)
	}
	if page.Items[0].ErrorCode != "collect_failed" || page.Items[0].ErrorPhase != "collect" {
		t.Fatalf("diagnostics not preserved: %#v", page.Items[0])
	}
}

func TestRawRecordRepository_ListBySyncRun(t *testing.T) {
	db := setupTestDB(t)
	repo := NewRawRecordRepository(db)
	now := time.Now().UTC()
	runID := uint(42)

	db.Create(&model.RawRecord{SourceID: 1, SyncRunID: &runID, ExternalID: "a", PayloadJSON: `{}`, FetchedAt: now})
	db.Create(&model.RawRecord{SourceID: 1, ExternalID: "b", PayloadJSON: `{}`, FetchedAt: now})

	page, err := repo.ListBySyncRun(runID, 1, 20)
	if err != nil {
		t.Fatalf("list by sync run: %v", err)
	}
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].ExternalID != "a" {
		t.Fatalf("page = %#v", page)
	}
}
