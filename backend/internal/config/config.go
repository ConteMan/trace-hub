package config

import (
	"os"
	"strings"
)

// Config is the root configuration structure.
type Config struct {
	Server    ServerConfig    `mapstructure:"server" yaml:"server"`
	Database  DatabaseConfig  `mapstructure:"database" yaml:"database"`
	App       AppConfig       `mapstructure:"app" yaml:"app"`
	Scheduler SchedulerConfig `mapstructure:"scheduler" yaml:"scheduler"`
	Sources   SourcesConfig   `mapstructure:"sources" yaml:"sources"`
}

// ServerConfig holds HTTP server settings.
type ServerConfig struct {
	Host string `mapstructure:"host" yaml:"host"`
	Port int    `mapstructure:"port" yaml:"port"`
}

// DatabaseConfig holds SQLite path.
type DatabaseConfig struct {
	Path string `mapstructure:"path" yaml:"path"`
}

// AppConfig controls application-level settings.
type AppConfig struct {
	LogLevel string `mapstructure:"log_level" yaml:"log_level"`
}

// SchedulerConfig controls the background scheduler.
type SchedulerConfig struct {
	Enabled             bool `mapstructure:"enabled" yaml:"enabled"`
	PollIntervalSeconds int  `mapstructure:"poll_interval_seconds" yaml:"poll_interval_seconds"`
}

// SourcesConfig aggregates per-source settings.
type SourcesConfig struct {
	GitHub         GitHubSourceConfig         `mapstructure:"github" yaml:"github"`
	BrowserHistory BrowserHistorySourceConfig `mapstructure:"browser_history" yaml:"browser_history"`
	Downloads      DownloadsSourceConfig      `mapstructure:"downloads" yaml:"downloads"`
	GitActivity    GitActivitySourceConfig    `mapstructure:"git_activity" yaml:"git_activity"`
}

// GitHubSourceConfig holds GitHub-specific settings.
type GitHubSourceConfig struct {
	Enabled         bool   `mapstructure:"enabled" yaml:"enabled"`
	Username        string `mapstructure:"username" yaml:"username"`
	Token           string `mapstructure:"token" yaml:"token"`
	PerPage         int    `mapstructure:"per_page" yaml:"per_page"`
	IntervalMinutes int    `mapstructure:"interval_minutes" yaml:"interval_minutes"`
}

// BrowserHistorySourceConfig holds browser history settings.
type BrowserHistorySourceConfig struct {
	Enabled         bool   `mapstructure:"enabled" yaml:"enabled"`
	Browser         string `mapstructure:"browser" yaml:"browser"`
	Profile         string `mapstructure:"profile" yaml:"profile"`
	DBPath          string `mapstructure:"db_path" yaml:"db_path"`
	Limit           int    `mapstructure:"limit" yaml:"limit"`
	IntervalMinutes int    `mapstructure:"interval_minutes" yaml:"interval_minutes"`
}

// DownloadsSourceConfig holds downloads folder settings.
type DownloadsSourceConfig struct {
	Enabled         bool   `mapstructure:"enabled" yaml:"enabled"`
	Path            string `mapstructure:"path" yaml:"path"`
	Days            int    `mapstructure:"days" yaml:"days"`
	Limit           int    `mapstructure:"limit" yaml:"limit"`
	IntervalMinutes int    `mapstructure:"interval_minutes" yaml:"interval_minutes"`
}

// GitActivitySourceConfig holds git repos scan settings.
type GitActivitySourceConfig struct {
	Enabled           bool     `mapstructure:"enabled" yaml:"enabled"`
	Roots             []string `mapstructure:"roots" yaml:"roots"`
	MaxRepos          int      `mapstructure:"max_repos" yaml:"max_repos"`
	MaxCommitsPerRepo int      `mapstructure:"max_commits_per_repo" yaml:"max_commits_per_repo"`
	IntervalMinutes   int      `mapstructure:"interval_minutes" yaml:"interval_minutes"`
}

// ResolveEnvVars replaces "env:VAR_NAME" placeholders with actual env values.
func (c *Config) ResolveEnvVars() {
	c.Sources.GitHub.Token = resolveEnv(c.Sources.GitHub.Token)
}

// ComputeIntervals sets default interval values where missing.
func (c *Config) ComputeIntervals() {
	if c.Scheduler.PollIntervalSeconds <= 0 {
		c.Scheduler.PollIntervalSeconds = 60
	}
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
