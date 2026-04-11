package repository

import (
	"context"

	"gorm.io/gorm"

	"github.com/conteman/trace-hub/internal/model"
)

// SourceRepository provides CRUD operations for Source records.
type SourceRepository struct {
	db *gorm.DB
}

// NewSourceRepository creates a SourceRepository.
func NewSourceRepository(db *gorm.DB) *SourceRepository {
	return &SourceRepository{db: db}
}

// List returns all sources ordered by name.
func (r *SourceRepository) List(ctx context.Context) ([]model.Source, error) {
	var sources []model.Source
	result := r.db.WithContext(ctx).Order("name").Find(&sources)
	return sources, result.Error
}

// GetByID returns a single source by primary key.
func (r *SourceRepository) GetByID(ctx context.Context, id uint) (*model.Source, error) {
	var src model.Source
	result := r.db.WithContext(ctx).First(&src, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &src, nil
}

// GetByType returns the first source with the given type, or nil if not found.
func (r *SourceRepository) GetByType(ctx context.Context, sourceType string) (*model.Source, error) {
	var src model.Source
	result := r.db.WithContext(ctx).Where("type = ?", sourceType).First(&src)
	if result.Error != nil {
		return nil, result.Error
	}
	return &src, nil
}

// Create inserts a new source.
func (r *SourceRepository) Create(ctx context.Context, src *model.Source) error {
	return r.db.WithContext(ctx).Create(src).Error
}

// Update saves changes to an existing source.
func (r *SourceRepository) Update(ctx context.Context, src *model.Source) error {
	return r.db.WithContext(ctx).Save(src).Error
}

// UpdateFields applies a partial update to an existing source.
func (r *SourceRepository) UpdateFields(ctx context.Context, id uint, updates map[string]any) error {
	if len(updates) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).
		Model(&model.Source{}).
		Where("id = ?", id).
		Updates(updates).Error
}

// ListBySourceType returns all sources with the given type.
func (r *SourceRepository) ListBySourceType(ctx context.Context, sourceType string) ([]model.Source, error) {
	var sources []model.Source
	result := r.db.WithContext(ctx).Where("type = ?", sourceType).Find(&sources)
	return sources, result.Error
}

// Delete soft-deletes a source by ID.
func (r *SourceRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.Source{}, id).Error
}
