package scheduler

import (
	"testing"
	"time"

	"github.com/conteman/trace-hub/internal/config"
	"github.com/conteman/trace-hub/internal/model"
)

func TestSourceIntervals_UsesCanonicalSourceTypes(t *testing.T) {
	cfg := &config.Config{}
	cfg.Sources.GitHub.IntervalMinutes = 60
	cfg.Sources.BrowserHistory.IntervalMinutes = 30
	cfg.Sources.Downloads.IntervalMinutes = 15
	cfg.Sources.GitActivity.IntervalMinutes = 45

	s := &Scheduler{cfg: cfg}
	intervals := s.sourceIntervals()

	if _, ok := intervals[model.SourceTypeGitHubStars]; !ok {
		t.Fatalf("missing %q interval", model.SourceTypeGitHubStars)
	}
	if intervals[model.SourceTypeDownloads] != 15*time.Minute {
		t.Fatalf("downloads interval = %v, want %v", intervals[model.SourceTypeDownloads], 15*time.Minute)
	}
}
