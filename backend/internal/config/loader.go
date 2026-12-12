package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

const defaultConfig = `server:
  host: 127.0.0.1
  port: 18423

database:
  path: ~/.trace-hub/data.db

app:
  log_level: info

scheduler:
  enabled: true
  poll_interval_seconds: 60

sources:
  github:
    enabled: false
    token: ""
    username: ""
    per_page: 100
    interval_minutes: 60

  browser_history:
    enabled: true
    browser: chrome
    profile: Default
    db_path: ""
    limit: 200
    interval_minutes: 30

  downloads:
    enabled: true
    path: ~/Downloads
    days: 7
    limit: 100
    interval_minutes: 60

  git_activity:
    enabled: true
    roots:
      - ~/code
    max_repos: 50
    max_commits_per_repo: 20
    interval_minutes: 30
`

// Load reads (and if needed creates) the config file, then unmarshals into Config.
func Load() (*Config, error) {
	cfgPath := FilePath()

	if err := ensureConfigFile(cfgPath); err != nil {
		return nil, fmt.Errorf("ensure config file: %w", err)
	}

	v := viper.New()
	v.SetConfigFile(cfgPath)
	v.SetConfigType("yaml")

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	cfg.ResolveEnvVars()
	cfg.ComputeIntervals()

	return &cfg, nil
}

// FilePath returns the active config.yaml path.
func FilePath() string {
	if env := os.Getenv("TRACE_HUB_CONFIG"); env != "" {
		return env
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".trace-hub", "config.yaml")
}

func ensureConfigFile(path string) error {
	if _, err := os.Stat(path); err == nil {
		return nil // already exists
	}

	if err := os.MkdirAll(filepath.Dir(path), 0750); err != nil {
		return err
	}

	// Also create sibling directories used at runtime.
	base := filepath.Dir(path)
	for _, sub := range []string{"logs", "cache"} {
		_ = os.MkdirAll(filepath.Join(base, sub), 0750)
	}

	return os.WriteFile(path, []byte(defaultConfig), 0640)
}
