package service

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/conteman/trace-hub/internal/config"
)

func TestSettingsServicePatchWritesConfigAndUpdatesRuntime(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	t.Setenv("TRACE_HUB_CONFIG", cfgPath)

	initial := []byte(`server:
  host: 127.0.0.1
  port: 18423
database:
  path: ~/.trace-hub/data.db
app:
  log_level: info
scheduler:
  enabled: true
  poll_interval_seconds: 60
sources: {}
`)
	if err := os.WriteFile(cfgPath, initial, 0o640); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg := &config.Config{}
	cfg.Server.Host = "127.0.0.1"
	cfg.Server.Port = 18423
	cfg.Database.Path = "~/.trace-hub/data.db"
	cfg.App.LogLevel = "info"
	cfg.Scheduler.Enabled = true
	cfg.Scheduler.PollIntervalSeconds = 60

	svc := NewSettingsService(cfg)
	enabled := false
	logLevel := "debug"
	port := 18424
	pollInterval := 30
	res, err := svc.Patch(context.Background(), SettingsPatch{
		SchedulerEnabled:             &enabled,
		SchedulerPollIntervalSeconds: &pollInterval,
		LogLevel:                     &logLevel,
		ServerPort:                   &port,
	})
	if err != nil {
		t.Fatalf("patch: %v", err)
	}
	if res.Settings.SchedulerEnabled || res.Settings.SchedulerPollIntervalSeconds != 30 || res.Settings.LogLevel != "debug" || res.Settings.ServerPort != 18424 {
		t.Fatalf("settings response = %#v", res.Settings)
	}
	if cfg.Scheduler.Enabled || cfg.Scheduler.PollIntervalSeconds != 30 || cfg.App.LogLevel != "debug" || cfg.Server.Port != 18424 {
		t.Fatalf("runtime config = %#v", cfg)
	}

	data, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("read config: %v", err)
	}
	content := string(data)
	if !contains(content, "enabled: false") || !contains(content, "poll_interval_seconds: 30") || !contains(content, "log_level: debug") || !contains(content, "port: 18424") {
		t.Fatalf("config content missing patch values:\n%s", content)
	}
}

func contains(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
