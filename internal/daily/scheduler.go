package daily

import (
	"context"
	"os"
	"path/filepath"
	"time"
)

const (
	buildHour          = 0
	buildMinute        = 5
	retryInterval      = 15 * time.Minute
	staleCheckInterval = 5 * time.Minute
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
// at 00:05 in loc. It also rechecks every few minutes, because the Pi has
// no clock battery: after a cold boot the clock can jump forward when NTP
// syncs, and a timer armed from the old time would fire hours late. A
// failed build is retried every 15 minutes; meanwhile the previous day
// stays live. Run returns when ctx is done.
func (b *Builder) Run(ctx context.Context, loc *time.Location) {
	var retryNotBefore time.Time
	for {
		now := b.now()
		if !now.Before(retryNotBefore) && !isBeforeBuildTime(now, loc) && b.isStale(loc) {
			if _, err := b.Build(now.In(loc)); err != nil {
				b.log.Error("daily build failed; previous day stays live", "err", err, "retry_in", retryInterval)
				retryNotBefore = b.now().Add(retryInterval)
			} else {
				retryNotBefore = time.Time{}
			}
		}

		wait := min(staleCheckInterval, nextBuildTime(b.now(), loc).Sub(b.now()))
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

// isBeforeBuildTime reports whether now falls between midnight and 00:05,
// when yesterday's day is still meant to be live.
func isBeforeBuildTime(now time.Time, loc *time.Location) bool {
	local := now.In(loc)
	return local.Hour() == buildHour && local.Minute() < buildMinute
}
