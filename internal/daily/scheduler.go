package daily

import (
	"context"
	"os"
	"path/filepath"
	"time"
)

const (
	buildHour     = 0
	buildMinute   = 5
	retryInterval = 15 * time.Minute
)

// nextBuildTime returns the first 00:05 in loc strictly after now.
func nextBuildTime(now time.Time, loc *time.Location) time.Time {
	local := now.In(loc)
	next := time.Date(local.Year(), local.Month(), local.Day(), buildHour, buildMinute, 0, 0, loc)
	if !next.After(local) {
		next = next.AddDate(0, 0, 1)
	}
	return next
}

// isStale reports whether the live day is missing, older than today in
// loc, or missing any of the screens its manifest lists.
func (b *Builder) isStale(loc *time.Location) bool {
	manifest, err := ReadCurrentManifest(b.dataDir)
	if err != nil || manifest.Date != b.now().In(loc).Format(time.DateOnly) {
		return true
	}
	for name := range manifest.Files {
		if _, err := os.Stat(filepath.Join(b.daysDir(), CurrentLink, name)); err != nil {
			b.log.Warn("live day is missing a screen", "name", name)
			return true
		}
	}
	return false
}

// Run builds today at start-up when the live day is stale, then every day
// at 00:05 in loc. A failed build is retried every 15 minutes until it
// succeeds; meanwhile the previous day stays live. Run returns when ctx is
// done.
func (b *Builder) Run(ctx context.Context, loc *time.Location) {
	wait := time.Duration(0)
	if !b.isStale(loc) {
		wait = nextBuildTime(b.now(), loc).Sub(b.now())
	}

	for {
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}

		today := b.now().In(loc)
		if _, err := b.Build(today); err != nil {
			b.log.Error("daily build failed; previous day stays live", "err", err, "retry_in", retryInterval)
			wait = retryInterval
			if next := nextBuildTime(b.now(), loc).Sub(b.now()); next < wait {
				wait = next
			}
			continue
		}
		wait = nextBuildTime(b.now(), loc).Sub(b.now())
	}
}
