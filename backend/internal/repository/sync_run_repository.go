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

func (r *SyncRunRepository) List(page, pageSize int) (*SyncRunPage, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	var total int64
	r.db.Model(&model.SyncRun{}).Count(&total)

	var items []model.SyncRun
	offset := (page - 1) * pageSize
	err := r.db.Order("started_at DESC").
		Limit(pageSize).Offset(offset).
		Find(&items).Error

	return &SyncRunPage{
		Items:    items,
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}, err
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
