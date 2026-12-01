package daily

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNextBuildTime(t *testing.T) {
	saigon := time.FixedZone("ICT", 7*60*60)
	tests := []struct {
		name string
		now  time.Time
		want time.Time
	}{
		{"evening", time.Date(2026, 11, 30, 21, 0, 0, 0, saigon), time.Date(2026, 12, 1, 0, 5, 0, 0, saigon)},
		{"just after midnight", time.Date(2026, 12, 1, 0, 1, 0, 0, saigon), time.Date(2026, 12, 1, 0, 5, 0, 0, saigon)},
		{"exactly 00:05", time.Date(2026, 12, 1, 0, 5, 0, 0, saigon), time.Date(2026, 12, 2, 0, 5, 0, 0, saigon)},
		{"now given in UTC", time.Date(2026, 11, 30, 17, 4, 0, 0, time.UTC), time.Date(2026, 12, 1, 0, 5, 0, 0, saigon)},
	}

	for _, tt := range tests {
		if got := nextBuildTime(tt.now, saigon); !got.Equal(tt.want) {
			t.Errorf("%s: nextBuildTime = %v; want %v", tt.name, got, tt.want)
		}
	}
}

func TestIsStale(t *testing.T) {
	builder := newTestBuilder(t, []screen{fakeScreen("problem.png")}, nil)
	builder.now = func() time.Time { return time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC) }

	if !builder.isStale(time.UTC) {
		t.Error("no day built yet: want stale")
	}
	if _, err := builder.Build(time.Date(2026, 11, 29, 0, 5, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	if !builder.isStale(time.UTC) {
		t.Error("yesterday live: want stale")
	}
	if _, err := builder.Build(time.Date(2026, 11, 30, 0, 5, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	if builder.isStale(time.UTC) {
		t.Error("today live: want fresh")
	}

	if err := os.Remove(filepath.Join(builder.daysDir(), CurrentLink, "problem.png")); err != nil {
		t.Fatal(err)
	}
	if !builder.isStale(time.UTC) {
		t.Error("today live but a screen deleted: want stale")
	}
}

func TestRunBuildsStaleDayAtStartup(t *testing.T) {
	builder := newTestBuilder(t, []screen{fakeScreen("problem.png")}, nil)
	builder.now = func() time.Time { return time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC) }

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		builder.Run(ctx, time.UTC)
		close(done)
	}()

	deadline := time.Now().Add(5 * time.Second)
	for builder.isStale(time.UTC) && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	<-done

	live, err := ReadCurrentManifest(builder.dataDir)
	if err != nil || live.Date != "2026-11-30" {
		t.Errorf("live day = %q, %v; want 2026-11-30 built at start-up", live.Date, err)
	}
}

func TestIsBeforeBuildTime(t *testing.T) {
	saigon := time.FixedZone("ICT", 7*60*60)
	tests := []struct {
		now  time.Time
		want bool
	}{
		{time.Date(2026, 11, 30, 0, 0, 0, 0, saigon), true},
		{time.Date(2026, 11, 30, 0, 4, 59, 0, saigon), true},
		{time.Date(2026, 11, 30, 0, 5, 0, 0, saigon), false},
		{time.Date(2026, 11, 30, 8, 0, 0, 0, saigon), false},
		{time.Date(2026, 11, 29, 17, 2, 0, 0, time.UTC), true},
	}
	for _, tt := range tests {
		if got := isBeforeBuildTime(tt.now, saigon); got != tt.want {
			t.Errorf("isBeforeBuildTime(%v) = %v; want %v", tt.now, got, tt.want)
		}
	}
}
