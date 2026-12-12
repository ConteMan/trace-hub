package app

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/conteman/trace-hub/internal/config"
	"github.com/conteman/trace-hub/internal/db"
	"github.com/conteman/trace-hub/internal/pkg/fsutil"
	"github.com/conteman/trace-hub/internal/pkg/observability"
	"github.com/conteman/trace-hub/internal/server"
)

// Run is the application entry point: loads config, opens DB, wires DI, starts HTTP.
func Run() error {
	closeLogs, err := observability.ConfigureLogging()
	if err != nil {
		return fmt.Errorf("configure logging: %w", err)
	}
	defer func() {
		_ = closeLogs()
	}()

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	preferredAddr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	log.Printf("trace-hub starting on %s", preferredAddr)

	dbPath, err := fsutil.ExpandHome(cfg.Database.Path)
	if err != nil {
		return fmt.Errorf("expand db path: %w", err)
	}

	gormDB, err := db.Open(dbPath)
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}

	if err := db.Migrate(gormDB); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	container := Wire(gormDB, cfg)

	// Build router.
	distDir := resolveDistDir()
	r := server.NewRouter(
		container.SourceHandler,
		container.EventHandler,
		container.DashboardHandler,
		container.SyncHandler,
		container.SettingsHandler,
		distDir,
	)

	// Start scheduler.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	container.Scheduler.Start(ctx)

	listener, actualPort, err := listenWithPortFallback(cfg.Server.Host, cfg.Server.Port)
	if err != nil {
		return fmt.Errorf("listen with fallback: %w", err)
	}
	actualAddr := fmt.Sprintf("%s:%d", cfg.Server.Host, actualPort)
	if actualPort != cfg.Server.Port {
		log.Printf("preferred port %d is unavailable, falling back to %d", cfg.Server.Port, actualPort)
	}
	if err := writeBaseURLFile(os.Getenv("TRACE_HUB_BASE_URL_FILE"), cfg.Server.Host, actualPort); err != nil {
		return fmt.Errorf("write base url file: %w", err)
	}

	// Start HTTP server.
	srv := &http.Server{
		Handler: r,
	}

	go func() {
		if err := srv.Serve(listener); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server: %v", err)
		}
	}()

	log.Printf("listening on http://%s", actualAddr)

	// Graceful shutdown on SIGINT / SIGTERM.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down...")
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	return srv.Shutdown(shutdownCtx)
}

// resolveDistDir locates the frontend dist directory relative to the binary.
func resolveDistDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "build/frontend-dist"
	}
	return filepath.Join(filepath.Dir(exe), "build", "frontend-dist")
}
