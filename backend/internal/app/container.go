package app

import (
	"gorm.io/gorm"

	"github.com/conteman/trace-hub/internal/api"
	browserhistory "github.com/conteman/trace-hub/internal/collector/browser_history"
	"github.com/conteman/trace-hub/internal/collector/downloads"
	gitactivity "github.com/conteman/trace-hub/internal/collector/git_activity"
	"github.com/conteman/trace-hub/internal/collector/github"
	"github.com/conteman/trace-hub/internal/config"
	"github.com/conteman/trace-hub/internal/repository"
	"github.com/conteman/trace-hub/internal/scheduler"
	"github.com/conteman/trace-hub/internal/service"
	"github.com/conteman/trace-hub/internal/sourceconfig"
)

// Container holds all application-level singletons.
type Container struct {
	SourceHandler    *api.SourceHandler
	EventHandler     *api.EventHandler
	DashboardHandler *api.DashboardHandler
	SyncHandler      *api.SyncHandler
	SettingsHandler  *api.SettingsHandler
	Scheduler        *scheduler.Scheduler
}

// Wire builds the dependency graph.
func Wire(db *gorm.DB, cfg *config.Config) *Container {
	// Repositories
	sourceRepo := repository.NewSourceRepository(db)
	eventRepo := repository.NewEventRepository(db)
	rawRepo := repository.NewRawRecordRepository(db)
	syncRunRepo := repository.NewSyncRunRepository(db)
	registry := sourceconfig.NewRegistry()

	// Services
	syncSvc := service.NewSyncServiceWithRegistry(sourceRepo, eventRepo, rawRepo, syncRunRepo, registry)
	dashSvc := service.NewDashboardService(eventRepo)
	sourceSvc := service.NewSourceServiceWithRegistry(sourceRepo, registry)
	settingsSvc := service.NewSettingsService(cfg)

	// Register collectors + normalizers
	syncSvc.Register(github.New(), github.NewNormalizer())
	syncSvc.Register(browserhistory.New(), browserhistory.NewNormalizer())
	syncSvc.Register(downloads.New(), downloads.NewNormalizer())
	syncSvc.Register(gitactivity.New(), gitactivity.NewNormalizer())

	// Handlers
	sourceH := api.NewSourceHandler(sourceSvc, syncSvc)
	eventH := api.NewEventHandler(eventRepo, sourceRepo, rawRepo)
	dashH := api.NewDashboardHandler(dashSvc)
	syncH := api.NewSyncHandler(syncRunRepo, rawRepo)
	settingsH := api.NewSettingsHandler(settingsSvc)

	// Scheduler
	sched := scheduler.New(syncSvc, cfg)

	return &Container{
		SourceHandler:    sourceH,
		EventHandler:     eventH,
		DashboardHandler: dashH,
		SyncHandler:      syncH,
		SettingsHandler:  settingsH,
		Scheduler:        sched,
	}
}
