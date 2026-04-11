package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/conteman/trace-hub/internal/config"
	"github.com/conteman/trace-hub/internal/db"
	"github.com/conteman/trace-hub/internal/pkg/fsutil"
	"github.com/conteman/trace-hub/internal/pkg/observability"
	"github.com/conteman/trace-hub/internal/selftest"
	"gorm.io/gorm"
)

func main() {
	closeLogs, err := observability.ConfigureLogging()
	if err != nil {
		log.Fatalf("selftest logging: %v", err)
	}
	defer func() { _ = closeLogs() }()

	if len(os.Args) < 2 {
		log.Fatalf("usage: selftest <seed|smoke>")
	}

	switch os.Args[1] {
	case "seed":
		if err := runSeed(); err != nil {
			log.Fatalf("selftest seed: %v", err)
		}
	case "smoke":
		if err := runSmoke(); err != nil {
			log.Fatalf("selftest smoke: %v", err)
		}
	default:
		log.Fatalf("unknown selftest command %q", os.Args[1])
	}
}

func runSeed() error {
	cfg, gormDB, err := openDBFromConfig()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	expect, err := selftest.SeedDatabase(ctx, gormDB, time.Now().UTC())
	if err != nil {
		return err
	}
	log.Printf("[selftest] seeded db=%s sources=%d events=%d sync_runs=%d raw_record_id=%d",
		cfg.Database.Path, expect.TotalSources, expect.TotalEvents, expect.SyncRunCount, expect.RawRecordID,
	)
	return nil
}

func runSmoke() error {
	fs := flag.NewFlagSet("smoke", flag.ExitOnError)
	baseURL := fs.String("base-url", "http://127.0.0.1:18423", "base URL for the running trace-hub server")
	reportPath := fs.String("report", "", "path to write the smoke report JSON")
	logFile := fs.String("log-file", "", "backend log file associated with this selftest run")
	screenshotDir := fs.String("screenshot-dir", "", "screenshot output directory associated with this selftest run")
	checklistFile := fs.String("checklist-file", "", "manual screenshot checklist path")
	if err := fs.Parse(os.Args[2:]); err != nil {
		return err
	}

	return selftest.RunSmoke(selftest.SmokeOptions{
		BaseURL:       *baseURL,
		ReportPath:    *reportPath,
		LogFile:       *logFile,
		ScreenshotDir: *screenshotDir,
		ChecklistFile: *checklistFile,
	}, time.Now().UTC())
}

func openDBFromConfig() (*config.Config, *gorm.DB, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, nil, fmt.Errorf("load config: %w", err)
	}

	dbPath, err := fsutil.ExpandHome(cfg.Database.Path)
	if err != nil {
		return nil, nil, fmt.Errorf("expand db path: %w", err)
	}

	gormDB, err := db.Open(dbPath)
	if err != nil {
		return nil, nil, fmt.Errorf("open db: %w", err)
	}

	if err := db.Migrate(gormDB); err != nil {
		return nil, nil, fmt.Errorf("migrate db: %w", err)
	}

	return cfg, gormDB, nil
}
