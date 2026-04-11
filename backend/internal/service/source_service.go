package service

import (
	"context"

	"github.com/conteman/trace-hub/internal/model"
	"github.com/conteman/trace-hub/internal/repository"
)

// SourceService handles source CRUD operations.
type SourceService struct {
	repo *repository.SourceRepository
}

type SourcePatch struct {
	Type       *string
	Name       *string
	Enabled    *bool
	ConfigJSON *string
}

func NewSourceService(repo *repository.SourceRepository) *SourceService {
	return &SourceService{repo: repo}
}

func (s *SourceService) List(ctx context.Context) ([]model.Source, error) {
	return s.repo.List(ctx)
}

func (s *SourceService) GetByID(ctx context.Context, id uint) (*model.Source, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *SourceService) Create(ctx context.Context, src *model.Source) error {
	return s.repo.Create(ctx, src)
}

func (s *SourceService) Update(ctx context.Context, src *model.Source) error {
	return s.repo.Update(ctx, src)
}

func (s *SourceService) Patch(ctx context.Context, id uint, patch SourcePatch) (*model.Source, error) {
	updates := make(map[string]any)
	if patch.Type != nil {
		updates["type"] = *patch.Type
	}
	if patch.Name != nil {
		updates["name"] = *patch.Name
	}
	if patch.Enabled != nil {
		updates["enabled"] = *patch.Enabled
	}
	if patch.ConfigJSON != nil {
		updates["config_json"] = *patch.ConfigJSON
	}
	if len(updates) == 0 {
		return s.repo.GetByID(ctx, id)
	}
	if err := s.repo.UpdateFields(ctx, id, updates); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, id)
}

func (s *SourceService) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}
