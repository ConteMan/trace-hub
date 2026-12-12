package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/conteman/trace-hub/internal/collector"
	"github.com/conteman/trace-hub/internal/model"
	"github.com/conteman/trace-hub/internal/repository"
	"github.com/conteman/trace-hub/internal/sourceconfig"
)

// SyncService orchestrates the full synchronisation pipeline for a source.
type SyncService struct {
	sourceRepo  *repository.SourceRepository
	eventRepo   *repository.EventRepository
	rawRepo     *repository.RawRecordRepository
	syncRunRepo *repository.SyncRunRepository
	collectors  map[string]collector.Collector
	normalizers map[string]collector.Normalizer
	registry    *sourceconfig.Registry
}

// SyncError carries diagnostics for a failed sync phase.
type SyncError struct {
	Phase string
	Code  string
	Err   error
}

func (e *SyncError) Error() string {
	if e == nil || e.Err == nil {
		return ""
	}
	return e.Err.Error()
}

func (e *SyncError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

func NewSyncService(
	sourceRepo *repository.SourceRepository,
	eventRepo *repository.EventRepository,
	rawRepo *repository.RawRecordRepository,
	syncRunRepo *repository.SyncRunRepository,
) *SyncService {
	return NewSyncServiceWithRegistry(sourceRepo, eventRepo, rawRepo, syncRunRepo, sourceconfig.NewRegistry())
}

func NewSyncServiceWithRegistry(
	sourceRepo *repository.SourceRepository,
	eventRepo *repository.EventRepository,
	rawRepo *repository.RawRecordRepository,
	syncRunRepo *repository.SyncRunRepository,
	registry *sourceconfig.Registry,
) *SyncService {
	return &SyncService{
		sourceRepo:  sourceRepo,
		eventRepo:   eventRepo,
		rawRepo:     rawRepo,
		syncRunRepo: syncRunRepo,
		collectors:  make(map[string]collector.Collector),
		normalizers: make(map[string]collector.Normalizer),
		registry:    registry,
	}
}

// Register adds a collector+normalizer pair for a given source type.
func (s *SyncService) Register(c collector.Collector, n collector.Normalizer) {
	s.collectors[c.SourceType()] = c
	s.normalizers[c.SourceType()] = n
}

// SyncSource executes the sync pipeline for source with the given ID.
func (s *SyncService) SyncSource(ctx context.Context, sourceID uint) error {
	return s.SyncSourceWithTrigger(ctx, sourceID, "manual", "")
}

// SyncSourceWithTrigger records the trigger and request id for diagnostics.
func (s *SyncService) SyncSourceWithTrigger(ctx context.Context, sourceID uint, trigger, requestID string) error {
	src, err := s.sourceRepo.GetByID(ctx, sourceID)
	if err != nil {
		return fmt.Errorf("sync: source %d not found: %w", sourceID, err)
	}

	c, ok := s.collectors[src.Type]
	if !ok {
		return fmt.Errorf("sync: no collector registered for source type %q", src.Type)
	}

	n, ok := s.normalizers[src.Type]
	if !ok {
		return fmt.Errorf("sync: no normalizer registered for source type %q", src.Type)
	}

	// Step 1: create SyncRun (status=running).
	now := time.Now().UTC()
	run := &model.SyncRun{
		SourceID:  sourceID,
		Status:    "running",
		Trigger:   trigger,
		RequestID: requestID,
		StartedAt: now,
	}
	if err := s.syncRunRepo.Create(run); err != nil {
		return fmt.Errorf("sync: create run: %w", err)
	}

	syncErr := s.runPipeline(ctx, src, c, n, run)

	// Step 8: finalise SyncRun.
	fin := time.Now().UTC()
	run.FinishedAt = &fin
	if syncErr != nil {
		run.Status = "failed"
		run.ErrorMessage = syncErr.Error()
		if diag, ok := syncErr.(*SyncError); ok {
			run.ErrorPhase = diag.Phase
			run.ErrorCode = diag.Code
		}
	} else {
		run.Status = "success"
	}
	_ = s.syncRunRepo.Update(run)

	// Step 9: update source status.
	src.LastSyncAt = &fin
	if syncErr != nil {
		src.LastStatus = "failed"
		src.LastError = syncErr.Error()
	} else {
		src.LastStatus = "success"
		src.LastError = ""
	}
	_ = s.sourceRepo.Update(ctx, src)

	return syncErr
}

func (s *SyncService) runPipeline(
	ctx context.Context,
	src *model.Source,
	c collector.Collector,
	n collector.Normalizer,
	run *model.SyncRun,
) error {
	validation, err := s.registry.Validate(src.Type, src.ConfigJSON)
	if err != nil {
		return &SyncError{Phase: "validate_config", Code: "validation_failed", Err: fmt.Errorf("validate config: %w", err)}
	}

	cfg := collector.SourceConfig{
		SourceID:   src.ID,
		SourceType: src.Type,
		RawJSON:    resolveEnvInJSON(validation.NormalizedJSON),
	}

	// Step 2: collect.
	items, err := c.Collect(ctx, cfg)
	if err != nil {
		return &SyncError{Phase: "collect", Code: "collect_failed", Err: fmt.Errorf("collect: %w", err)}
	}

	run.ItemsFetched = len(items)
	log.Printf("[sync] source=%d type=%s fetched=%d", src.ID, src.Type, len(items))

	// Step 3: normalise.
	eventInputs, rawInputs, err := n.Normalize(items, src.ID)
	if err != nil {
		return &SyncError{Phase: "normalize", Code: "normalize_failed", Err: fmt.Errorf("normalize: %w", err)}
	}

	// Step 4: persist raw records.
	rawRecords := make([]model.RawRecord, 0, len(rawInputs))
	for _, ri := range rawInputs {
		rawRecords = append(rawRecords, model.RawRecord{
			SourceID:    ri.SourceID,
			SyncRunID:   &run.ID,
			ExternalID:  ri.ExternalID,
			PayloadJSON: ri.PayloadJSON,
			FetchedAt:   ri.FetchedAt,
		})
	}
	if err := s.rawRepo.BulkCreate(rawRecords); err != nil {
		log.Printf("[sync] warning: bulk create raw records: %v", err)
	}

	// Step 5–7: deduplicate via fingerprint and bulk insert events.
	var newEvents []model.Event
	for _, ei := range eventInputs {
		exists, err := s.eventRepo.FingerprintExists(ei.Fingerprint)
		if err != nil {
			return &SyncError{Phase: "deduplicate", Code: "deduplicate_failed", Err: fmt.Errorf("check fingerprint: %w", err)}
		}
		if exists {
			continue
		}

		newEvents = append(newEvents, model.Event{
			SourceID:     ei.SourceID,
			EventType:    ei.EventType,
			Actor:        "me",
			ObjectType:   ei.ObjectType,
			ObjectID:     ei.ObjectID,
			Title:        ei.Title,
			Summary:      ei.Summary,
			URL:          ei.URL,
			OccurredAt:   ei.OccurredAt,
			Fingerprint:  ei.Fingerprint,
			MetadataJSON: ei.MetadataJSON,
		})
	}

	written, err := s.eventRepo.BulkUpsert(newEvents)
	if err != nil {
		return &SyncError{Phase: "persist_events", Code: "persist_events_failed", Err: fmt.Errorf("bulk upsert events: %w", err)}
	}

	run.ItemsWritten = written
	log.Printf("[sync] source=%d type=%s written=%d", src.ID, src.Type, written)

	return nil
}

// SyncAllEnabled runs SyncSource for every enabled source.
func (s *SyncService) SyncAllEnabled(ctx context.Context) error {
	sources, err := s.sourceRepo.List(ctx)
	if err != nil {
		return err
	}

	for _, src := range sources {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !src.Enabled {
			continue
		}
		if _, ok := s.collectors[src.Type]; !ok {
			continue
		}
		if err := s.SyncSourceWithTrigger(ctx, src.ID, "manual", ""); err != nil {
			log.Printf("[sync] source %d (%s) error: %v", src.ID, src.Type, err)
		}
	}

	return nil
}

// SyncByType runs SyncSource for every enabled source of the given type.
func (s *SyncService) SyncByType(ctx context.Context, sourceType string) error {
	sources, err := s.sourceRepo.ListBySourceType(ctx, sourceType)
	if err != nil {
		return err
	}
	for _, src := range sources {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !src.Enabled {
			continue
		}
		if err := s.SyncSourceWithTrigger(ctx, src.ID, "scheduler", ""); err != nil {
			log.Printf("[sync] source %d (%s) error: %v", src.ID, src.Type, err)
		}
	}
	return nil
}

// SyncDueEnabled runs enabled sources whose per-source interval has elapsed.
func (s *SyncService) SyncDueEnabled(ctx context.Context, now time.Time) error {
	sources, err := s.sourceRepo.List(ctx)
	if err != nil {
		return err
	}
	for _, src := range sources {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !src.Enabled || !s.sourceDue(src, now) {
			continue
		}
		if _, ok := s.collectors[src.Type]; !ok {
			continue
		}
		if err := s.SyncSourceWithTrigger(ctx, src.ID, "scheduler", ""); err != nil {
			log.Printf("[sync] source %d (%s) error: %v", src.ID, src.Type, err)
		}
	}
	return nil
}

func (s *SyncService) sourceDue(src model.Source, now time.Time) bool {
	interval := src.SyncIntervalMinutes
	if interval <= 0 {
		interval = s.registry.DefaultSyncIntervalMinutes(src.Type)
	}
	if src.LastSyncAt == nil {
		return true
	}
	return now.UTC().Sub(src.LastSyncAt.UTC()) >= time.Duration(interval)*time.Minute
}

// resolveEnvInJSON replaces "env:VAR_NAME" string values in JSON with actual
// environment variable values. This ensures tokens stored as "env:GITHUB_TOKEN"
// in the DB are resolved at sync time.
func resolveEnvInJSON(raw string) string {
	var m map[string]any
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return raw
	}
	changed := false
	for k, v := range m {
		if s, ok := v.(string); ok && strings.HasPrefix(s, "env:") {
			m[k] = os.Getenv(strings.TrimPrefix(s, "env:"))
			changed = true
		}
	}
	if !changed {
		return raw
	}
	out, err := json.Marshal(m)
	if err != nil {
		return raw
	}
	return string(out)
}
