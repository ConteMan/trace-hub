package selftest

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/conteman/trace-hub/internal/model"
	"github.com/conteman/trace-hub/internal/pkg/fingerprint"
)

type Expectations struct {
	TotalSources     int
	TotalEvents      int
	EventsToday      int
	Events7D         int
	RawRecordID      uint
	SyncRunCount     int
	FailedSyncRuns   int
	TopDomain        string
	VisitQuery       string
	VisitQueryResult int
}

type FixtureSet struct {
	Sources      []model.Source
	Events       []model.Event
	RawRecords   []model.RawRecord
	SyncRuns     []model.SyncRun
	Expectations Expectations
}

func BuildFixtureSet(now time.Time) FixtureSet {
	now = now.UTC()
	today1 := now.Add(-30 * time.Minute)
	today2 := now.Add(-2 * time.Hour)
	day2 := now.AddDate(0, 0, -2)
	day5 := now.AddDate(0, 0, -5)
	day10 := now.AddDate(0, 0, -10)

	raw1Payload := mustJSON(map[string]any{
		"full_name":   "conteman/trace-hub",
		"html_url":    "https://github.com/conteman/trace-hub",
		"description": "Local-first activity hub",
	})
	raw2Payload := mustJSON(map[string]any{
		"url":   "https://github.com/conteman/trace-hub/issues/7",
		"title": "Trace Hub 自测流程",
	})
	raw3Payload := mustJSON(map[string]any{
		"path": "/Users/demo/Downloads/trace-hub-spec.pdf",
		"size": 2411724,
	})

	raw1ID := uint(1001)
	raw2ID := uint(1002)
	raw3ID := uint(1003)

	sources := []model.Source{
		{
			ID:                  1,
			Type:                model.SourceTypeGitHubStars,
			Name:                "GitHub Stars",
			Enabled:             true,
			ConfigJSON:          `{"token":"env:GITHUB_TOKEN","username":"conteman","per_page":100}`,
			SyncIntervalMinutes: 60,
			LastSyncAt:          timePtr(today1),
			LastStatus:          "success",
			CreatedAt:           day5,
			UpdatedAt:           today1,
		},
		{
			ID:                  2,
			Type:                model.SourceTypeBrowserHistory,
			Name:                "Chrome History",
			Enabled:             true,
			ConfigJSON:          `{"browser":"chrome","profile":"Default","limit":200}`,
			SyncIntervalMinutes: 30,
			LastSyncAt:          timePtr(today2),
			LastStatus:          "failed",
			LastError:           "sample selftest error: history parsing fallback",
			CreatedAt:           day5,
			UpdatedAt:           today2,
		},
		{
			ID:                  3,
			Type:                model.SourceTypeDownloads,
			Name:                "Downloads Folder",
			Enabled:             true,
			ConfigJSON:          `{"path":"~/Downloads","days":7,"limit":100}`,
			SyncIntervalMinutes: 60,
			LastSyncAt:          timePtr(today2),
			LastStatus:          "success",
			CreatedAt:           day5,
			UpdatedAt:           today2,
		},
		{
			ID:                  4,
			Type:                model.SourceTypeGitActivity,
			Name:                "Workspace Git",
			Enabled:             true,
			ConfigJSON:          `{"roots":["~/Projects"],"max_repos":50,"max_commits_per_repo":20}`,
			SyncIntervalMinutes: 30,
			LastSyncAt:          timePtr(today1),
			LastStatus:          "success",
			CreatedAt:           day5,
			UpdatedAt:           today1,
		},
	}

	events := []model.Event{
		newEvent(1, 1, "star", "repo", "conteman/trace-hub", "conteman/trace-hub", "Local-first activity hub", "https://github.com/conteman/trace-hub", today1, raw1ID, map[string]any{"language": "Go"}),
		newEvent(2, 1, "star", "repo", "gin-gonic/gin", "gin-gonic/gin", "HTTP web framework written in Go", "https://github.com/gin-gonic/gin", day2, nil, nil),
		newEvent(3, 2, "visit", "webpage", "https://github.com/conteman/trace-hub/issues/7", "Trace Hub 自测流程", "github.com", "https://github.com/conteman/trace-hub/issues/7", today2, raw2ID, nil),
		newEvent(4, 2, "visit", "webpage", "https://github.com/conteman/trace-hub/pulls", "PR 工作流检查", "github.com", "https://github.com/conteman/trace-hub/pulls", day2, nil, nil),
		newEvent(5, 3, "download", "file", "/Users/demo/Downloads/trace-hub-spec.pdf", "trace-hub-spec.pdf", "PDF · 2.3 MB", "file:///Users/demo/Downloads/trace-hub-spec.pdf", today2, raw3ID, nil),
		newEvent(6, 4, "git_commit", "commit", "abc1234567890", "feat: add sync observability", "trace-hub · ConteMan", "", day5, nil, nil),
		newEvent(7, 4, "git_commit", "commit", "def9876543210", "docs: clarify selftest flow", "trace-hub · ConteMan", "", today1, nil, nil),
		newEvent(8, 2, "visit", "webpage", "https://sqlite.org/wal.html", "SQLite WAL 模式", "sqlite.org", "https://sqlite.org/wal.html", day10, nil, nil),
	}

	rawRecords := []model.RawRecord{
		{ID: raw1ID, SourceID: 1, SyncRunID: uintPtr(2001), ExternalID: "conteman/trace-hub", PayloadJSON: raw1Payload, FetchedAt: today1, CreatedAt: today1},
		{ID: raw2ID, SourceID: 2, SyncRunID: uintPtr(2002), ExternalID: "visit-issue-7", PayloadJSON: raw2Payload, FetchedAt: today2, CreatedAt: today2},
		{ID: raw3ID, SourceID: 3, SyncRunID: uintPtr(2003), ExternalID: "trace-hub-spec.pdf", PayloadJSON: raw3Payload, FetchedAt: today2, CreatedAt: today2},
	}

	syncRuns := []model.SyncRun{
		{ID: 2001, SourceID: 1, Status: "success", Trigger: "manual", RequestID: "selftest-github", StartedAt: today1.Add(-20 * time.Second), FinishedAt: timePtr(today1), ItemsFetched: 2, ItemsWritten: 2, CreatedAt: today1},
		{ID: 2002, SourceID: 2, Status: "failed", Trigger: "scheduler", RequestID: "selftest-browser", StartedAt: today2.Add(-30 * time.Second), FinishedAt: timePtr(today2), ItemsFetched: 3, ItemsWritten: 2, ErrorCode: "collect_failed", ErrorPhase: "collect", ErrorMessage: "sample selftest error: history parsing fallback", CreatedAt: today2},
		{ID: 2003, SourceID: 3, Status: "success", Trigger: "manual", RequestID: "selftest-downloads", StartedAt: today2.Add(-10 * time.Second), FinishedAt: timePtr(today2), ItemsFetched: 1, ItemsWritten: 1, CreatedAt: today2},
		{ID: 2004, SourceID: 4, Status: "success", Trigger: "scheduler", StartedAt: day5.Add(-10 * time.Second), FinishedAt: timePtr(day5), ItemsFetched: 1, ItemsWritten: 1, CreatedAt: day5},
		{ID: 2005, SourceID: 4, Status: "success", Trigger: "manual", RequestID: "selftest-git", StartedAt: today1.Add(-5 * time.Second), FinishedAt: timePtr(today1), ItemsFetched: 1, ItemsWritten: 1, CreatedAt: today1},
	}

	return FixtureSet{
		Sources:    sources,
		Events:     events,
		RawRecords: rawRecords,
		SyncRuns:   syncRuns,
		Expectations: Expectations{
			TotalSources:     len(sources),
			TotalEvents:      len(events),
			EventsToday:      4,
			Events7D:         7,
			RawRecordID:      raw1ID,
			SyncRunCount:     len(syncRuns),
			FailedSyncRuns:   1,
			TopDomain:        "github.com",
			VisitQuery:       "Trace",
			VisitQueryResult: 1,
		},
	}
}

func SeedDatabase(ctx context.Context, db *gorm.DB, now time.Time) (Expectations, error) {
	fixtures := BuildFixtureSet(now)

	if err := purgeSelftestData(ctx, db); err != nil {
		return Expectations{}, err
	}

	if err := db.WithContext(ctx).CreateInBatches(fixtures.Sources, 100).Error; err != nil {
		return Expectations{}, fmt.Errorf("seed sources: %w", err)
	}
	if err := db.WithContext(ctx).CreateInBatches(fixtures.RawRecords, 100).Error; err != nil {
		return Expectations{}, fmt.Errorf("seed raw records: %w", err)
	}
	if err := db.WithContext(ctx).CreateInBatches(fixtures.Events, 100).Error; err != nil {
		return Expectations{}, fmt.Errorf("seed events: %w", err)
	}
	if err := db.WithContext(ctx).CreateInBatches(fixtures.SyncRuns, 100).Error; err != nil {
		return Expectations{}, fmt.Errorf("seed sync runs: %w", err)
	}

	return fixtures.Expectations, nil
}

func purgeSelftestData(ctx context.Context, db *gorm.DB) error {
	session := db.WithContext(ctx).Session(&gorm.Session{AllowGlobalUpdate: true})
	for _, entity := range []any{&model.Event{}, &model.RawRecord{}, &model.SyncRun{}, &model.Source{}} {
		if err := session.Unscoped().Delete(entity).Error; err != nil {
			return err
		}
	}
	return nil
}

func newEvent(
	id uint,
	sourceID uint,
	eventType string,
	objectType string,
	objectID string,
	title string,
	summary string,
	url string,
	occurredAt time.Time,
	rawRefID any,
	metadata map[string]any,
) model.Event {
	fp := fingerprint.Compute(sourceTypeForEvent(sourceID), eventType, objectID, occurredAt.UTC().Format(time.RFC3339))
	event := model.Event{
		ID:          id,
		SourceID:    sourceID,
		EventType:   eventType,
		Actor:       "me",
		ObjectType:  objectType,
		ObjectID:    objectID,
		Title:       title,
		Summary:     summary,
		URL:         url,
		OccurredAt:  occurredAt.UTC(),
		Fingerprint: fp,
		CreatedAt:   occurredAt.UTC(),
		UpdatedAt:   occurredAt.UTC(),
	}
	if rawRefID != nil {
		idVal := rawRefID.(uint)
		event.RawRefID = &idVal
	}
	if metadata != nil {
		event.MetadataJSON = mustJSON(metadata)
	}
	return event
}

func sourceTypeForEvent(sourceID uint) string {
	switch sourceID {
	case 1:
		return model.SourceTypeGitHubStars
	case 2:
		return model.SourceTypeBrowserHistory
	case 3:
		return model.SourceTypeDownloads
	default:
		return model.SourceTypeGitActivity
	}
}

func mustJSON(v any) string {
	data, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(data)
}

func timePtr(v time.Time) *time.Time {
	t := v.UTC()
	return &t
}

func uintPtr(v uint) *uint {
	return &v
}
