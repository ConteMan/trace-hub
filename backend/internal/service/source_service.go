package service

import (
	"context"
	"strings"

	"github.com/conteman/trace-hub/internal/model"
	"github.com/conteman/trace-hub/internal/repository"
	"github.com/conteman/trace-hub/internal/sourceconfig"
)

// SourceService handles source CRUD operations.
type SourceService struct {
	repo     *repository.SourceRepository
	registry *sourceconfig.Registry
}

type SourcePatch struct {
	Type       *string
	Name       *string
	Enabled    *bool
	ConfigJSON *string
}

func NewSourceService(repo *repository.SourceRepository) *SourceService {
	return NewSourceServiceWithRegistry(repo, sourceconfig.NewRegistry())
}

func NewSourceServiceWithRegistry(repo *repository.SourceRepository, registry *sourceconfig.Registry) *SourceService {
	return &SourceService{repo: repo, registry: registry}
}

func (s *SourceService) List(ctx context.Context) ([]model.Source, error) {
	return s.repo.List(ctx)
}

func (s *SourceService) GetByID(ctx context.Context, id uint) (*model.Source, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *SourceService) Create(ctx context.Context, src *model.Source) error {
	if err := s.prepareSource(src); err != nil {
		return err
	}
	return s.repo.Create(ctx, src)
}

func (s *SourceService) Update(ctx context.Context, src *model.Source) error {
	if err := s.prepareSource(src); err != nil {
		return err
	}
	return s.repo.Update(ctx, src)
}

func (s *SourceService) Patch(ctx context.Context, id uint, patch SourcePatch) (*model.Source, error) {
	current, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	candidate := *current
	if patch.Type != nil {
		candidate.Type = *patch.Type
	}
	if patch.Name != nil {
		candidate.Name = *patch.Name
	}
	if patch.Enabled != nil {
		candidate.Enabled = *patch.Enabled
	}
	if patch.ConfigJSON != nil {
		candidate.ConfigJSON = *patch.ConfigJSON
	}

	if patch.Type != nil || patch.Name != nil || patch.ConfigJSON != nil {
		if err := s.prepareSource(&candidate); err != nil {
			return nil, err
		}
	}

	updates := make(map[string]any)
	if patch.Type != nil {
		updates["type"] = candidate.Type
	}
	if patch.Name != nil {
		updates["name"] = candidate.Name
	}
	if patch.Enabled != nil {
		updates["enabled"] = candidate.Enabled
	}
	if patch.ConfigJSON != nil || patch.Type != nil {
		updates["config_json"] = candidate.ConfigJSON
	}

	if len(updates) == 0 {
		return current, nil
	}
	if err := s.repo.UpdateFields(ctx, id, updates); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, id)
}

func (s *SourceService) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}

func (s *SourceService) ListDescriptors() []sourceconfig.Descriptor {
	return s.registry.List()
}

func (s *SourceService) GetDescriptor(sourceType string) (sourceconfig.Descriptor, bool) {
	return s.registry.Get(sourceType)
}

func (s *SourceService) ValidateConfig(sourceType, rawJSON string) (*sourceconfig.ValidationResult, error) {
	return s.registry.Validate(sourceType, rawJSON)
}

func (s *SourceService) prepareSource(src *model.Source) error {
	src.Type = strings.TrimSpace(src.Type)
	src.Name = strings.TrimSpace(src.Name)

	var fieldErrors []sourceconfig.FieldError
	if src.Type == "" {
		fieldErrors = append(fieldErrors, sourceconfig.FieldError{Field: "type", Message: "source type 不能为空"})
	}
	if src.Name == "" {
		fieldErrors = append(fieldErrors, sourceconfig.FieldError{Field: "name", Message: "名称不能为空"})
	}
	if len(fieldErrors) > 0 {
		return &sourceconfig.ValidationError{
			Message:     "source 基础字段校验失败",
			FieldErrors: fieldErrors,
		}
	}

	result, err := s.registry.Validate(src.Type, src.ConfigJSON)
	if err != nil {
		return err
	}
	src.ConfigJSON = result.NormalizedJSON
	return nil
}
