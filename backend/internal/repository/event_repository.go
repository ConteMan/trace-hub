package repository

import (
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/conteman/trace-hub/internal/model"
)

// EventRepository handles persistence for Event entities.
type EventRepository struct {
	db *gorm.DB
}

func NewEventRepository(db *gorm.DB) *EventRepository {
	return &EventRepository{db: db}
}

// EventFilter holds optional query parameters for listing events.
type EventFilter struct {
	SourceType string
	EventType  string
	Query      string
	From       *time.Time
	To         *time.Time
	SortBy     string
	SortDir    string
	Page       int
	PageSize   int
}

type EventPage struct {
	Items    []model.Event
	Page     int
	PageSize int
	Total    int64
}

type EventCalendarFilter struct {
	SourceType string
	EventType  string
	Query      string
	From       *time.Time
	To         *time.Time
}

type EventCalendarDay struct {
	Date  string `gorm:"column:date" json:"date"`
	Count int64  `gorm:"column:count" json:"count"`
}

func (r *EventRepository) List(f EventFilter) (*EventPage, error) {
	if f.Page <= 0 {
		f.Page = 1
	}
	if f.PageSize <= 0 || f.PageSize > 100 {
		f.PageSize = 20
	}

	q := applyEventFilters(r.db.Model(&model.Event{}), EventCalendarFilter{
		SourceType: f.SourceType,
		EventType:  f.EventType,
		Query:      f.Query,
		From:       f.From,
		To:         f.To,
	})

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, err
	}

	var items []model.Event
	offset := (f.Page - 1) * f.PageSize
	if err := q.Order(eventOrderClause(f.SortBy, f.SortDir)).
		Limit(f.PageSize).Offset(offset).
		Find(&items).Error; err != nil {
		return nil, err
	}

	return &EventPage{
		Items:    items,
		Page:     f.Page,
		PageSize: f.PageSize,
		Total:    total,
	}, nil
}

func (r *EventRepository) Calendar(f EventCalendarFilter) ([]EventCalendarDay, error) {
	now := time.Now().UTC()
	if f.To == nil {
		f.To = &now
	}
	if f.From == nil {
		from := now.AddDate(0, 0, -364)
		f.From = &from
	}

	q := applyEventFilters(r.db.Model(&model.Event{}), f)

	var days []EventCalendarDay
	err := q.Select("date(events.occurred_at, 'localtime') as date, count(*) as count").
		Group("date(events.occurred_at, 'localtime')").
		Order("date ASC").
		Scan(&days).Error
	return days, err
}

func applyEventFilters(q *gorm.DB, f EventCalendarFilter) *gorm.DB {
	if f.SourceType != "" {
		q = q.Joins("JOIN sources ON sources.id = events.source_id AND sources.deleted_at IS NULL").
			Where("sources.type = ?", f.SourceType)
	}
	if f.EventType != "" {
		q = q.Where("events.event_type = ?", f.EventType)
	}
	if f.Query != "" {
		like := "%" + f.Query + "%"
		q = q.Where("events.title LIKE ? OR events.summary LIKE ?", like, like)
	}
	if f.From != nil {
		q = q.Where("events.occurred_at >= ?", f.From)
	}
	if f.To != nil {
		q = q.Where("events.occurred_at <= ?", f.To)
	}
	return q
}

func eventOrderClause(sortBy, sortDir string) string {
	column := "events.occurred_at"
	if sortBy == "created_at" {
		column = "events.created_at"
	}

	direction := "DESC"
	if sortDir == "asc" {
		direction = "ASC"
	}
	return column + " " + direction
}

func (r *EventRepository) GetByID(id uint) (*model.Event, error) {
	var e model.Event
	if err := r.db.First(&e, id).Error; err != nil {
		return nil, err
	}
	return &e, nil
}

// BulkUpsert inserts events, ignoring duplicates by fingerprint.
func (r *EventRepository) BulkUpsert(events []model.Event) (int, error) {
	if len(events) == 0 {
		return 0, nil
	}
	result := r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "fingerprint"}},
		DoNothing: true,
	}).CreateInBatches(events, 100)
	return int(result.RowsAffected), result.Error
}

// CountToday returns the number of events with occurred_at >= startOfToday.
func (r *EventRepository) CountSince(since time.Time) (int64, error) {
	var count int64
	err := r.db.Model(&model.Event{}).Where("occurred_at >= ?", since).Count(&count).Error
	return count, err
}

// TopSources returns the top N source_id + count pairs in the given window.
func (r *EventRepository) TopSources(since time.Time, limit int) ([]TypeCount, error) {
	var results []TypeCount
	err := r.db.Model(&model.Event{}).
		Select("source_id as id, count(*) as count").
		Where("occurred_at >= ?", since).
		Group("source_id").
		Order("count desc").
		Limit(limit).
		Scan(&results).Error
	return results, err
}

// TopEventTypes returns event_type + count in the given window.
func (r *EventRepository) TopEventTypes(since time.Time, limit int) ([]TypeCount, error) {
	var results []TypeCount
	err := r.db.Model(&model.Event{}).
		Select("event_type as type_name, count(*) as count").
		Where("occurred_at >= ?", since).
		Group("event_type").
		Order("count desc").
		Limit(limit).
		Scan(&results).Error
	return results, err
}

// TopDomains returns summary (domain) + count for visit events.
func (r *EventRepository) TopDomains(since time.Time, limit int) ([]TypeCount, error) {
	var results []TypeCount
	err := r.db.Model(&model.Event{}).
		Select("summary as type_name, count(*) as count").
		Where("event_type = ? AND occurred_at >= ?", "visit", since).
		Group("summary").
		Order("count desc").
		Limit(limit).
		Scan(&results).Error
	return results, err
}

// RecentByType returns the most recent N events of the given event_type.
func (r *EventRepository) RecentByType(eventType string, limit int) ([]model.Event, error) {
	var items []model.Event
	err := r.db.Where("event_type = ?", eventType).
		Order("occurred_at DESC").
		Limit(limit).
		Find(&items).Error
	return items, err
}

// TypeCount is a generic count-by-name result row.
type TypeCount struct {
	TypeName string `gorm:"column:type_name"`
	ID       uint   `gorm:"column:id"`
	Count    int64  `gorm:"column:count"`
}

// FingerprintExists returns true if a fingerprint is already stored.
func (r *EventRepository) FingerprintExists(fp string) (bool, error) {
	var count int64
	err := r.db.Model(&model.Event{}).
		Where("fingerprint = ?", fp).
		Count(&count).Error
	return count > 0, err
}
