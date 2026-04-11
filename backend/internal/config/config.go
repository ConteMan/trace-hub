package config

import (
	"os"
	"strings"
)

// Config is the root configuration structure.
type Config struct {
	Server    ServerConfig    `mapstructure:"server"`
	Database  DatabaseConfig  `mapstructure:"database"`
	App       AppConfig       `mapstructure:"app"`
	Scheduler SchedulerConfig `mapstructure:"scheduler"`
	Sources   SourcesConfig   `mapstructure:"sources"`
}

// ServerConfig holds HTTP server settings.
type ServerConfig struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
}

// DatabaseConfig holds SQLite path.
type DatabaseConfig struct {
	Path string `mapstructure:"path"`
}

// AppConfig controls application-level settings.
type AppConfig struct {
	LogLevel string `mapstructure:"log_level"`
}

// SchedulerConfig controls the background scheduler.
type SchedulerConfig struct {
	Enabled bool `mapstructure:"enabled"`
}

// SourcesConfig aggregates per-source settings.
type SourcesConfig struct {
	GitHub         GitHubSourceConfig         `mapstructure:"github"`
	BrowserHistory BrowserHistorySourceConfig `mapstructure:"browser_history"`
	Downloads      DownloadsSourceConfig      `mapstructure:"downloads"`
	GitActivity    GitActivitySourceConfig    `mapstructure:"git_activity"`
}

// GitHubSourceConfig holds GitHub-specific settings.
type GitHubSourceConfig struct {
	Enabled         bool   `mapstructure:"enabled"`
	Username        string `mapstructure:"username"`
	Token           string `mapstructure:"token"`
	PerPage         int    `mapstructure:"per_page"`
	IntervalMinutes int    `mapstructure:"interval_minutes"`
}

// BrowserHistorySourceConfig holds browser history settings.
type BrowserHistorySourceConfig struct {
	Enabled         bool   `mapstructure:"enabled"`
	Browser         string `mapstructure:"browser"`
	Profile         string `mapstructure:"profile"`
	DBPath          string `mapstructure:"db_path"`
	Limit           int    `mapstructure:"limit"`
	IntervalMinutes int    `mapstructure:"interval_minutes"`
}

// DownloadsSourceConfig holds downloads folder settings.
type DownloadsSourceConfig struct {
	Enabled         bool   `mapstructure:"enabled"`
	Path            string `mapstructure:"path"`
	Days            int    `mapstructure:"days"`
	Limit           int    `mapstructure:"limit"`
	IntervalMinutes int    `mapstructure:"interval_minutes"`
}

// GitActivitySourceConfig holds git repos scan settings.
type GitActivitySourceConfig struct {
	Enabled           bool     `mapstructure:"enabled"`
	Roots             []string `mapstructure:"roots"`
	MaxRepos          int      `mapstructure:"max_repos"`
	MaxCommitsPerRepo int      `mapstructure:"max_commits_per_repo"`
	IntervalMinutes   int      `mapstructure:"interval_minutes"`
}

// ResolveEnvVars replaces "env:VAR_NAME" placeholders with actual env values.
func (c *Config) ResolveEnvVars() {
	c.Sources.GitHub.Token = resolveEnv(c.Sources.GitHub.Token)
}

// ComputeIntervals sets default interval values where missing.
func (c *Config) ComputeIntervals() {
	if c.Sources.GitHub.IntervalMinutes <= 0 {
		c.Sources.GitHub.IntervalMinutes = 60
	}
	if c.Sources.BrowserHistory.IntervalMinutes <= 0 {
		c.Sources.BrowserHistory.IntervalMinutes = 30
	}
	if c.Sources.Downloads.IntervalMinutes <= 0 {
		c.Sources.Downloads.IntervalMinutes = 60
	}
	if c.Sources.GitActivity.IntervalMinutes <= 0 {
		c.Sources.GitActivity.IntervalMinutes = 30
	}
}

func resolveEnv(val string) string {
	if strings.HasPrefix(val, "env:") {
		return os.Getenv(strings.TrimPrefix(val, "env:"))
	}
	return val
}
