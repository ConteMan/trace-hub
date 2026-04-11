package service

import (
	"time"

	"github.com/conteman/trace-hub/internal/model"
	"github.com/conteman/trace-hub/internal/pkg/timeutil"
	"github.com/conteman/trace-hub/internal/repository"
)

// DashboardSummary is returned by GET /api/dashboard/summary.
type DashboardSummary struct {
	EventsToday   int64            `json:"events_today"`
	Events7D      int64            `json:"events_7d"`
	TopSources    []SourceCount    `json:"top_sources"`
	TopEventTypes []EventTypeCount `json:"top_event_types"`
}

type SourceCount struct {
	SourceID uint  `json:"source_id"`
	Count    int64 `json:"count"`
}

type EventTypeCount struct {
	EventType string `json:"event_type"`
	Count     int64  `json:"count"`
}

// DomainCount is returned by GET /api/dashboard/domains.
type DomainCount struct {
	Domain string `json:"domain"`
	Count  int64  `json:"count"`
}

// DashboardService provides aggregated statistics for the dashboard.
type DashboardService struct {
	eventRepo *repository.EventRepository
}

func NewDashboardService(eventRepo *repository.EventRepository) *DashboardService {
	return &DashboardService{eventRepo: eventRepo}
}

func (s *DashboardService) Summary() (*DashboardSummary, error) {
	now := time.Now().UTC()
	today := timeutil.StartOfDay(now)
	sevenDaysAgo := now.AddDate(0, 0, -7)

	eventsToday, err := s.eventRepo.CountSince(today)
	if err != nil {
		return nil, err
	}
	events7D, err := s.eventRepo.CountSince(sevenDaysAgo)
	if err != nil {
		return nil, err
	}

	topSourcesRaw, err := s.eventRepo.TopSources(sevenDaysAgo, 5)
	if err != nil {
		return nil, err
	}
	topSources := make([]SourceCount, 0, len(topSourcesRaw))
	for _, r := range topSourcesRaw {
		topSources = append(topSources, SourceCount{SourceID: r.ID, Count: r.Count})
	}

	topTypesRaw, err := s.eventRepo.TopEventTypes(sevenDaysAgo, 5)
	if err != nil {
		return nil, err
	}
	topTypes := make([]EventTypeCount, 0, len(topTypesRaw))
	for _, r := range topTypesRaw {
		topTypes = append(topTypes, EventTypeCount{EventType: r.TypeName, Count: r.Count})
	}

	return &DashboardSummary{
		EventsToday:   eventsToday,
		Events7D:      events7D,
		TopSources:    topSources,
		TopEventTypes: topTypes,
	}, nil
}

func (s *DashboardService) TopDomains(limit int) ([]DomainCount, error) {
	since := time.Now().UTC().AddDate(0, 0, -30)
	raw, err := s.eventRepo.TopDomains(since, limit)
	if err != nil {
		return nil, err
	}
	result := make([]DomainCount, 0, len(raw))
	for _, r := range raw {
		result = append(result, DomainCount{Domain: r.TypeName, Count: r.Count})
	}
	return result, nil
}

// RecentGroup holds the most recent events for one event_type.
type RecentGroup struct {
	EventType string        `json:"event_type"`
	Items     []model.Event `json:"items"`
}

// Recent returns the most recent N events per event_type.
func (s *DashboardService) Recent(limit int) ([]RecentGroup, error) {
	eventTypes := []string{"star", "visit", "download", "git_commit"}
	groups := make([]RecentGroup, 0, len(eventTypes))
	for _, et := range eventTypes {
		items, err := s.eventRepo.RecentByType(et, limit)
		if err != nil {
			return nil, err
		}
		if len(items) > 0 {
			groups = append(groups, RecentGroup{EventType: et, Items: items})
		}
	}
	return groups, nil
}
