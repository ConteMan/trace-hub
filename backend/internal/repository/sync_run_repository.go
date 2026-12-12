package repository

import (
	"gorm.io/gorm"

	"github.com/conteman/trace-hub/internal/model"
)

// SyncRunRepository handles persistence for SyncRun entities.
type SyncRunRepository struct {
	db *gorm.DB
}

func NewSyncRunRepository(db *gorm.DB) *SyncRunRepository {
	return &SyncRunRepository{db: db}
}

func (r *SyncRunRepository) Create(run *model.SyncRun) error {
	return r.db.Create(run).Error
}

func (r *SyncRunRepository) Update(run *model.SyncRun) error {
	return r.db.Save(run).Error
}

type SyncRunPage struct {
	Items    []model.SyncRun
	Page     int
	PageSize int
	Total    int64
}

type SyncRunFilter struct {
	SourceID uint
	Status   string
	Page     int
	PageSize int
}

func (r *SyncRunRepository) List(page, pageSize int) (*SyncRunPage, error) {
	return r.ListFiltered(SyncRunFilter{Page: page, PageSize: pageSize})
}

func (r *SyncRunRepository) ListFiltered(filter SyncRunFilter) (*SyncRunPage, error) {
	page := filter.Page
	pageSize := filter.PageSize
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	q := r.db.Model(&model.SyncRun{})
	if filter.SourceID > 0 {
		q = q.Where("source_id = ?", filter.SourceID)
	}
	if filter.Status != "" {
		q = q.Where("status = ?", filter.Status)
	}

	var total int64
	q.Count(&total)

	var items []model.SyncRun
	offset := (page - 1) * pageSize
	err := q.Order("started_at DESC").
		Limit(pageSize).Offset(offset).
		Find(&items).Error

	return &SyncRunPage{
		Items:    items,
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}, err
}

func (r *SyncRunRepository) GetByID(id uint) (*model.SyncRun, error) {
	var run model.SyncRun
	if err := r.db.First(&run, id).Error; err != nil {
		return nil, err
	}
	return &run, nil
}

func (r *SyncRunRepository) ListBySource(sourceID uint, page, pageSize int) (*SyncRunPage, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	var total int64
	r.db.Model(&model.SyncRun{}).Where("source_id = ?", sourceID).Count(&total)

	var items []model.SyncRun
	offset := (page - 1) * pageSize
	err := r.db.Where("source_id = ?", sourceID).
		Order("started_at DESC").
		Limit(pageSize).Offset(offset).
		Find(&items).Error

	return &SyncRunPage{
		Items:    items,
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}, err
}
