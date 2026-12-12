package service

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"

	"github.com/conteman/trace-hub/internal/config"
)

// SettingField describes whether a setting is applied immediately.
type SettingField struct {
	Key             string `json:"key"`
	Label           string `json:"label"`
	RequiresRestart bool   `json:"requires_restart"`
}

// Settings is the GUI-facing subset of config.yaml.
type Settings struct {
	ServerHost                   string `json:"server_host"`
	ServerPort                   int    `json:"server_port"`
	DatabasePath                 string `json:"database_path"`
	LogLevel                     string `json:"log_level"`
	SchedulerEnabled             bool   `json:"scheduler_enabled"`
	SchedulerPollIntervalSeconds int    `json:"scheduler_poll_interval_seconds"`
}

// SettingsResponse is returned by settings API calls.
type SettingsResponse struct {
	Settings Settings       `json:"settings"`
	Fields   []SettingField `json:"fields"`
}

// SettingsPatch captures partial GUI settings updates.
type SettingsPatch struct {
	ServerHost                   *string `json:"server_host"`
	ServerPort                   *int    `json:"server_port"`
	DatabasePath                 *string `json:"database_path"`
	LogLevel                     *string `json:"log_level"`
	SchedulerEnabled             *bool   `json:"scheduler_enabled"`
	SchedulerPollIntervalSeconds *int    `json:"scheduler_poll_interval_seconds"`
}

// SettingsService reads and writes the small runtime-editable config surface.
type SettingsService struct {
	cfg        *config.Config
	configPath string
}

func NewSettingsService(cfg *config.Config) *SettingsService {
	return &SettingsService{cfg: cfg, configPath: config.FilePath()}
}

func (s *SettingsService) Get(_ context.Context) SettingsResponse {
	return SettingsResponse{
		Settings: Settings{
			ServerHost:                   s.cfg.Server.Host,
			ServerPort:                   s.cfg.Server.Port,
			DatabasePath:                 s.cfg.Database.Path,
			LogLevel:                     s.cfg.App.LogLevel,
			SchedulerEnabled:             s.cfg.Scheduler.Enabled,
			SchedulerPollIntervalSeconds: s.cfg.Scheduler.PollIntervalSeconds,
		},
		Fields: settingsFields(),
	}
}

func (s *SettingsService) Patch(ctx context.Context, patch SettingsPatch) (SettingsResponse, error) {
	doc, err := readConfigDoc(s.configPath)
	if err != nil {
		return SettingsResponse{}, err
	}

	if patch.ServerHost != nil {
		if *patch.ServerHost == "" {
			return SettingsResponse{}, fmt.Errorf("server_host is required")
		}
		s.cfg.Server.Host = *patch.ServerHost
		setNested(doc, "server", "host", *patch.ServerHost)
	}
	if patch.ServerPort != nil {
		if *patch.ServerPort <= 0 || *patch.ServerPort > 65535 {
			return SettingsResponse{}, fmt.Errorf("server_port must be between 1 and 65535")
		}
		s.cfg.Server.Port = *patch.ServerPort
		setNested(doc, "server", "port", *patch.ServerPort)
	}
	if patch.DatabasePath != nil {
		if *patch.DatabasePath == "" {
			return SettingsResponse{}, fmt.Errorf("database_path is required")
		}
		s.cfg.Database.Path = *patch.DatabasePath
		setNested(doc, "database", "path", *patch.DatabasePath)
	}
	if patch.LogLevel != nil {
		if !validLogLevel(*patch.LogLevel) {
			return SettingsResponse{}, fmt.Errorf("log_level must be debug, info, warn, or error")
		}
		s.cfg.App.LogLevel = *patch.LogLevel
		setNested(doc, "app", "log_level", *patch.LogLevel)
	}
	if patch.SchedulerEnabled != nil {
		s.cfg.Scheduler.Enabled = *patch.SchedulerEnabled
		setNested(doc, "scheduler", "enabled", *patch.SchedulerEnabled)
	}
	if patch.SchedulerPollIntervalSeconds != nil {
		if *patch.SchedulerPollIntervalSeconds < 5 || *patch.SchedulerPollIntervalSeconds > 3600 {
			return SettingsResponse{}, fmt.Errorf("scheduler_poll_interval_seconds must be between 5 and 3600")
		}
		s.cfg.Scheduler.PollIntervalSeconds = *patch.SchedulerPollIntervalSeconds
		setNested(doc, "scheduler", "poll_interval_seconds", *patch.SchedulerPollIntervalSeconds)
	}

	if err := writeConfigDoc(s.configPath, doc); err != nil {
		return SettingsResponse{}, err
	}
	return s.Get(ctx), nil
}

func settingsFields() []SettingField {
	return []SettingField{
		{Key: "scheduler_enabled", Label: "后台自动同步", RequiresRestart: false},
		{Key: "scheduler_poll_interval_seconds", Label: "调度扫描间隔", RequiresRestart: false},
		{Key: "log_level", Label: "日志级别", RequiresRestart: false},
		{Key: "server_host", Label: "监听地址", RequiresRestart: true},
		{Key: "server_port", Label: "监听端口", RequiresRestart: true},
		{Key: "database_path", Label: "数据库路径", RequiresRestart: true},
	}
}

func validLogLevel(level string) bool {
	switch level {
	case "debug", "info", "warn", "error":
		return true
	default:
		return false
	}
}

func readConfigDoc(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	doc := map[string]any{}
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	return doc, nil
}

func writeConfigDoc(path string, doc map[string]any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}
	data, err := yaml.Marshal(doc)
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	return os.WriteFile(path, data, 0o640)
}

func setNested(doc map[string]any, section, key string, value any) {
	child, _ := doc[section].(map[string]any)
	if child == nil {
		child = map[string]any{}
		doc[section] = child
	}
	child[key] = value
}
