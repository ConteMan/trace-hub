package scheduler

import (
	"context"
	"log"
	"time"

	"github.com/conteman/trace-hub/internal/config"
	"github.com/conteman/trace-hub/internal/model"
	"github.com/conteman/trace-hub/internal/service"
)

// Scheduler runs collectors on periodic intervals.
type Scheduler struct {
	syncSvc *service.SyncService
	cfg     *config.Config
	stop    chan struct{}
}

// New creates a Scheduler backed by the given SyncService.
func New(svc *service.SyncService, cfg *config.Config) *Scheduler {
	return &Scheduler{syncSvc: svc, cfg: cfg, stop: make(chan struct{})}
}

// Start launches background goroutines for each source type.
func (s *Scheduler) Start(ctx context.Context) {
	if !s.cfg.Scheduler.Enabled {
		log.Println("[scheduler] disabled by config")
		return
	}

	for sourceType, interval := range s.sourceIntervals() {
		go s.loop(ctx, sourceType, interval)
	}
}

func (s *Scheduler) sourceIntervals() map[string]time.Duration {
	return map[string]time.Duration{
		model.SourceTypeGitHubStars:    time.Duration(s.cfg.Sources.GitHub.IntervalMinutes) * time.Minute,
		model.SourceTypeBrowserHistory: time.Duration(s.cfg.Sources.BrowserHistory.IntervalMinutes) * time.Minute,
		model.SourceTypeDownloads:      time.Duration(s.cfg.Sources.Downloads.IntervalMinutes) * time.Minute,
		model.SourceTypeGitActivity:    time.Duration(s.cfg.Sources.GitActivity.IntervalMinutes) * time.Minute,
	}
}

func (s *Scheduler) loop(ctx context.Context, sourceType string, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			if err := s.syncSvc.SyncByType(ctx, sourceType); err != nil {
				log.Printf("[scheduler] sync %s: %v", sourceType, err)
			}
		case <-s.stop:
			return
		case <-ctx.Done():
			return
		}
	}
}

// Stop signals all goroutines to exit.
func (s *Scheduler) Stop() { close(s.stop) }
