package repository

import (
	"gorm.io/gorm"

	"github.com/conteman/trace-hub/internal/model"
)

// RawRecordRepository handles persistence for RawRecord entities.
type RawRecordRepository struct {
	db *gorm.DB
}

func NewRawRecordRepository(db *gorm.DB) *RawRecordRepository {
	return &RawRecordRepository{db: db}
}

func (r *RawRecordRepository) BulkCreate(records []model.RawRecord) error {
	if len(records) == 0 {
		return nil
	}
	return r.db.CreateInBatches(records, 100).Error
}

func (r *RawRecordRepository) GetByID(id uint) (*model.RawRecord, error) {
	var rec model.RawRecord
	if err := r.db.First(&rec, id).Error; err != nil {
		return nil, err
	}
	return &rec, nil
}

type RawRecordPage struct {
	Items    []model.RawRecord
	Page     int
	PageSize int
	Total    int64
}

func (r *RawRecordRepository) ListBySource(sourceID uint, page, pageSize int) (*RawRecordPage, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	var total int64
	r.db.Model(&model.RawRecord{}).Where("source_id = ?", sourceID).Count(&total)

	var items []model.RawRecord
	offset := (page - 1) * pageSize
	err := r.db.Where("source_id = ?", sourceID).
		Order("fetched_at DESC").
		Limit(pageSize).Offset(offset).
		Find(&items).Error

	return &RawRecordPage{
		Items:    items,
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}, err
}

func (r *RawRecordRepository) ListBySyncRun(syncRunID uint, page, pageSize int) (*RawRecordPage, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	var total int64
	r.db.Model(&model.RawRecord{}).Where("sync_run_id = ?", syncRunID).Count(&total)

	var items []model.RawRecord
	offset := (page - 1) * pageSize
	err := r.db.Where("sync_run_id = ?", syncRunID).
		Order("fetched_at DESC").
		Limit(pageSize).Offset(offset).
		Find(&items).Error

	return &RawRecordPage{
		Items:    items,
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}, err
}
