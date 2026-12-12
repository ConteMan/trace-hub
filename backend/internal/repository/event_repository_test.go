package repository

import (
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/conteman/trace-hub/internal/model"
)

func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := db.AutoMigrate(&model.Source{}, &model.Event{}, &model.RawRecord{}, &model.SyncRun{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func TestEventRepository_ListPagination(t *testing.T) {
	db := setupTestDB(t)
	repo := NewEventRepository(db)

	// Insert 25 events.
	for i := 0; i < 25; i++ {
		e := model.Event{
			SourceID:    1,
			EventType:   "star",
			ObjectType:  "repo",
			ObjectID:    "repo-" + time.Now().Format("150405.000"),
			Title:       "Test event",
			OccurredAt:  time.Now().UTC().Add(-time.Duration(i) * time.Hour),
			Fingerprint: "fp-" + time.Now().Format("150405.000") + "-" + string(rune('a'+i)),
		}
		if err := db.Create(&e).Error; err != nil {
			t.Fatalf("create event: %v", err)
		}
	}

	// Page 1.
	page, err := repo.List(EventFilter{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if page.Total != 25 {
		t.Fatalf("total = %d, want 25", page.Total)
	}
	if len(page.Items) != 10 {
		t.Fatalf("items = %d, want 10", len(page.Items))
	}

	// Page 3 (only 5 remaining).
	page, err = repo.List(EventFilter{Page: 3, PageSize: 10})
	if err != nil {
		t.Fatalf("list page 3: %v", err)
	}
	if len(page.Items) != 5 {
		t.Fatalf("items = %d, want 5", len(page.Items))
	}
}

func TestEventRepository_ListFilterByEventType(t *testing.T) {
	db := setupTestDB(t)
	repo := NewEventRepository(db)

	for _, et := range []string{"star", "star", "visit"} {
		db.Create(&model.Event{
			SourceID:    1,
			EventType:   et,
			ObjectType:  "test",
			OccurredAt:  time.Now().UTC(),
			Fingerprint: "fp-" + et + "-" + time.Now().Format("150405.000000000"),
		})
	}

	page, err := repo.List(EventFilter{EventType: "star"})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if page.Total != 2 {
		t.Fatalf("total = %d, want 2", page.Total)
	}
}

func TestEventRepository_ListSortsByWhitelistedFields(t *testing.T) {
	db := setupTestDB(t)
	repo := NewEventRepository(db)

	now := time.Date(2026, 5, 31, 12, 0, 0, 0, time.UTC)
	items := []model.Event{
		{SourceID: 1, EventType: "visit", ObjectType: "webpage", Title: "old occurred, new created", OccurredAt: now.Add(-2 * time.Hour), CreatedAt: now.Add(2 * time.Hour), Fingerprint: "fp-sort-1"},
		{SourceID: 1, EventType: "visit", ObjectType: "webpage", Title: "new occurred, old created", OccurredAt: now.Add(-1 * time.Hour), CreatedAt: now.Add(1 * time.Hour), Fingerprint: "fp-sort-2"},
	}
	for _, item := range items {
		if err := db.Create(&item).Error; err != nil {
			t.Fatalf("create event: %v", err)
		}
	}

	page, err := repo.List(EventFilter{Page: 1, PageSize: 10, SortBy: "created_at", SortDir: "asc"})
	if err != nil {
		t.Fatalf("list sort created_at asc: %v", err)
	}
	if got := page.Items[0].Title; got != "new occurred, old created" {
		t.Fatalf("first title = %q, want created_at asc item", got)
	}

	page, err = repo.List(EventFilter{Page: 1, PageSize: 10, SortBy: "not_allowed", SortDir: "sideways"})
	if err != nil {
		t.Fatalf("list sort defaults: %v", err)
	}
	if got := page.Items[0].Title; got != "new occurred, old created" {
		t.Fatalf("first title = %q, want occurred_at desc default", got)
	}
}

func TestEventRepository_CalendarFiltersAndGroupsByDay(t *testing.T) {
	db := setupTestDB(t)
	repo := NewEventRepository(db)

	chrome := model.Source{Type: "browser_history", Name: "Chrome", Enabled: true}
	github := model.Source{Type: "github_stars", Name: "GitHub", Enabled: true}
	if err := db.Create(&chrome).Error; err != nil {
		t.Fatalf("create chrome source: %v", err)
	}
	if err := db.Create(&github).Error; err != nil {
		t.Fatalf("create github source: %v", err)
	}

	base := time.Date(2026, 5, 31, 10, 0, 0, 0, time.UTC)
	events := []model.Event{
		{SourceID: chrome.ID, EventType: "visit", ObjectType: "webpage", Title: "Alpha page", Summary: "music", OccurredAt: base, Fingerprint: "fp-cal-1"},
		{SourceID: chrome.ID, EventType: "visit", ObjectType: "webpage", Title: "Beta page", Summary: "music", OccurredAt: base.Add(2 * time.Hour), Fingerprint: "fp-cal-2"},
		{SourceID: github.ID, EventType: "star", ObjectType: "repo", Title: "Alpha repo", OccurredAt: base.AddDate(0, 0, -1), Fingerprint: "fp-cal-3"},
		{SourceID: chrome.ID, EventType: "download", ObjectType: "file", Title: "Alpha file", OccurredAt: base.AddDate(0, 0, -2), Fingerprint: "fp-cal-4"},
	}
	for _, event := range events {
		if err := db.Create(&event).Error; err != nil {
			t.Fatalf("create event: %v", err)
		}
	}

	from := base.AddDate(0, 0, -1)
	to := base.Add(23 * time.Hour)
	days, err := repo.Calendar(EventCalendarFilter{
		SourceType: "browser_history",
		EventType:  "visit",
		Query:      "music",
		From:       &from,
		To:         &to,
	})
	if err != nil {
		t.Fatalf("calendar: %v", err)
	}
	if len(days) != 1 {
		t.Fatalf("len(days) = %d, want 1: %#v", len(days), days)
	}
	if days[0].Date != "2026-05-31" || days[0].Count != 2 {
		t.Fatalf("day = %#v, want 2026-05-31 count 2", days[0])
	}
}

func TestEventRepository_GetByID(t *testing.T) {
	db := setupTestDB(t)
	repo := NewEventRepository(db)

	e := model.Event{
		SourceID:    1,
		EventType:   "star",
		ObjectType:  "repo",
		OccurredAt:  time.Now().UTC(),
		Fingerprint: "fp-unique-1",
		Title:       "My Event",
	}
	db.Create(&e)

	got, err := repo.GetByID(e.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Title != "My Event" {
		t.Fatalf("title = %q, want %q", got.Title, "My Event")
	}
}

func TestEventRepository_FingerprintExists(t *testing.T) {
	db := setupTestDB(t)
	repo := NewEventRepository(db)

	db.Create(&model.Event{
		SourceID:    1,
		EventType:   "star",
		ObjectType:  "repo",
		OccurredAt:  time.Now().UTC(),
		Fingerprint: "fp-exists",
	})

	exists, err := repo.FingerprintExists("fp-exists")
	if err != nil || !exists {
		t.Fatalf("expected fingerprint to exist, got exists=%v err=%v", exists, err)
	}

	exists, err = repo.FingerprintExists("fp-nope")
	if err != nil || exists {
		t.Fatalf("expected fingerprint NOT to exist, got exists=%v err=%v", exists, err)
	}
}

func TestEventRepository_BulkUpsert(t *testing.T) {
	db := setupTestDB(t)
	repo := NewEventRepository(db)

	events := []model.Event{
		{SourceID: 1, EventType: "star", ObjectType: "repo", OccurredAt: time.Now().UTC(), Fingerprint: "fp-bulk-1"},
		{SourceID: 1, EventType: "star", ObjectType: "repo", OccurredAt: time.Now().UTC(), Fingerprint: "fp-bulk-2"},
	}

	written, err := repo.BulkUpsert(events)
	if err != nil {
		t.Fatalf("bulk upsert: %v", err)
	}
	if written != 2 {
		t.Fatalf("written = %d, want 2", written)
	}

	// Verify count.
	var count int64
	db.Model(&model.Event{}).Count(&count)
	if count != 2 {
		t.Fatalf("count = %d, want 2", count)
	}
}

func TestEventRepository_CountSince(t *testing.T) {
	db := setupTestDB(t)
	repo := NewEventRepository(db)

	now := time.Now().UTC()
	db.Create(&model.Event{SourceID: 1, EventType: "star", ObjectType: "repo", OccurredAt: now.Add(-1 * time.Hour), Fingerprint: "fp-cs-1"})
	db.Create(&model.Event{SourceID: 1, EventType: "star", ObjectType: "repo", OccurredAt: now.Add(-48 * time.Hour), Fingerprint: "fp-cs-2"})

	count, err := repo.CountSince(now.Add(-24 * time.Hour))
	if err != nil {
		t.Fatalf("count since: %v", err)
	}
	if count != 1 {
		t.Fatalf("count = %d, want 1", count)
	}
}

func TestEventRepository_RecentByType(t *testing.T) {
	db := setupTestDB(t)
	repo := NewEventRepository(db)

	now := time.Now().UTC()
	for i := 0; i < 10; i++ {
		db.Create(&model.Event{
			SourceID:    1,
			EventType:   "visit",
			ObjectType:  "webpage",
			OccurredAt:  now.Add(-time.Duration(i) * time.Hour),
			Fingerprint: "fp-recent-" + string(rune('a'+i)),
		})
	}
	db.Create(&model.Event{SourceID: 1, EventType: "star", ObjectType: "repo", OccurredAt: now, Fingerprint: "fp-star-only"})

	items, err := repo.RecentByType("visit", 5)
	if err != nil {
		t.Fatalf("recent: %v", err)
	}
	if len(items) != 5 {
		t.Fatalf("len = %d, want 5", len(items))
	}
	// Should be ordered DESC.
	if items[0].OccurredAt.Before(items[4].OccurredAt) {
		t.Fatal("expected descending order")
	}
}
