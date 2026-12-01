package daily

import (
	"errors"
	"image"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func fakeScreen(name string) screen {
	return screen{name, func() image.Image { return image.NewGray(image.Rect(0, 0, 4, 4)) }}
}

func newTestBuilder(t *testing.T, screens []screen, prepareErr error) *Builder {
	t.Helper()
	builder := NewBuilder(t.TempDir(), slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	clock := time.Date(2026, 11, 30, 0, 5, 0, 0, time.UTC)
	builder.now = func() time.Time {
		clock = clock.Add(time.Second)
		return clock
	}
	builder.prepareSetup = func(time.Time) ([]screen, Manifest, error) {
		return screens, Manifest{Game: GameInfo{ID: "game1"}}, prepareErr
	}
	return builder
}

func daysEntries(t *testing.T, builder *Builder) []string {
	t.Helper()
	entries, err := os.ReadDir(builder.daysDir())
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func TestBuildMakesDayLive(t *testing.T) {
	builder := newTestBuilder(t, []screen{fakeScreen("problem.png"), fakeScreen("replay_00.png")}, nil)

	manifest, err := builder.Build(time.Date(2026, 11, 30, 0, 5, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if manifest.Date != "2026-11-30" || len(manifest.Files) != 2 || len(manifest.Files["problem.png"]) != 64 {
		t.Errorf("manifest = %+v", manifest)
	}

	live, err := ReadCurrentManifest(builder.dataDir)
	if err != nil {
		t.Fatalf("ReadCurrentManifest: %v", err)
	}
	if live.Date != "2026-11-30" || live.Game.ID != "game1" || live.Files["replay_00.png"] != manifest.Files["replay_00.png"] {
		t.Errorf("live manifest = %+v", live)
	}
	if _, err := os.Stat(filepath.Join(builder.daysDir(), CurrentLink, "replay_00.png")); err != nil {
		t.Errorf("screen not reachable through current: %v", err)
	}
	if got := daysEntries(t, builder); len(got) != 2 {
		t.Errorf("days/ = %v; want the day folder and current", got)
	}
}

func TestRebuildReplacesDayAndRemovesOld(t *testing.T) {
	builder := newTestBuilder(t, []screen{fakeScreen("problem.png")}, nil)
	date := time.Date(2026, 11, 30, 0, 5, 0, 0, time.UTC)

	first, err := builder.Build(date)
	if err != nil {
		t.Fatalf("first Build: %v", err)
	}
	second, err := builder.Build(date)
	if err != nil {
		t.Fatalf("second Build: %v", err)
	}
	if !second.BuiltAt.After(first.BuiltAt) {
		t.Errorf("rebuild BuiltAt %v not after %v", second.BuiltAt, first.BuiltAt)
	}

	live, _ := ReadCurrentManifest(builder.dataDir)
	if !live.BuiltAt.Equal(second.BuiltAt) {
		t.Errorf("live BuiltAt = %v; want the rebuild's %v", live.BuiltAt, second.BuiltAt)
	}
	if got := daysEntries(t, builder); len(got) != 2 {
		t.Errorf("days/ = %v; want only the new folder and current", got)
	}
}

func TestRebuildsInTheSameSecondGetSeparateFolders(t *testing.T) {
	builder := newTestBuilder(t, []screen{fakeScreen("problem.png")}, nil)
	builder.now = func() time.Time { return time.Date(2026, 11, 30, 0, 5, 0, 0, time.UTC) }
	date := time.Date(2026, 11, 30, 0, 5, 0, 0, time.UTC)

	for build := range 3 {
		if _, err := builder.Build(date); err != nil {
			t.Fatalf("build %d: %v", build+1, err)
		}
	}
	if got := daysEntries(t, builder); len(got) != 2 {
		t.Errorf("days/ = %v; want one day folder and current", got)
	}
	if _, err := ReadCurrentManifest(builder.dataDir); err != nil {
		t.Errorf("live day unreadable: %v", err)
	}
}

func TestFailedBuildKeepsPreviousDay(t *testing.T) {
	builder := newTestBuilder(t, []screen{fakeScreen("problem.png")}, nil)
	if _, err := builder.Build(time.Date(2026, 11, 29, 0, 5, 0, 0, time.UTC)); err != nil {
		t.Fatalf("Build: %v", err)
	}
	before := daysEntries(t, builder)

	panickingScreen := screen{"replay_00.png", func() image.Image { panic("column out of range") }}
	tests := []struct {
		name    string
		prepare func(time.Time) ([]screen, Manifest, error)
	}{
		{"prepare fails", func(time.Time) ([]screen, Manifest, error) {
			return nil, Manifest{}, errors.New("library missing")
		}},
		{"prepare panics", func(time.Time) ([]screen, Manifest, error) {
			panic("bad crop")
		}},
		{"a screen cannot be written", func(time.Time) ([]screen, Manifest, error) {
			return []screen{fakeScreen("problem.png"), fakeScreen("no/such/dir.png")}, Manifest{}, nil
		}},
		{"a screen panics while drawing", func(time.Time) ([]screen, Manifest, error) {
			return []screen{fakeScreen("problem.png"), panickingScreen}, Manifest{}, nil
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder.prepareSetup = tt.prepare
			if _, err := builder.Build(time.Date(2026, 11, 30, 0, 5, 0, 0, time.UTC)); err == nil {
				t.Fatal("Build succeeded; want error")
			}

			live, err := ReadCurrentManifest(builder.dataDir)
			if err != nil || live.Date != "2026-11-29" {
				t.Errorf("live day = %q, %v; want 2026-11-29", live.Date, err)
			}
			if got := daysEntries(t, builder); len(got) != len(before) {
				t.Errorf("days/ = %v; want %v (no partial folder left behind)", got, before)
			}
		})
	}
}

func TestDayFolderNamedInDisplayTimeZone(t *testing.T) {
	builder := newTestBuilder(t, []screen{fakeScreen("problem.png")}, nil)
	saigon := time.FixedZone("ICT", 7*60*60)

	manifest, err := builder.Build(time.Date(2026, 11, 30, 7, 5, 0, 0, saigon))
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if got, want := daysEntries(t, builder), []string{"2026-11-30_070501", CurrentLink}; !slices.Equal(got, want) {
		t.Errorf("days/ = %v; want %v", got, want)
	}
	if _, offsetSeconds := manifest.BuiltAt.Zone(); offsetSeconds != 7*60*60 {
		t.Errorf("BuiltAt = %v; want it in the display time zone", manifest.BuiltAt)
	}
}

func TestBuildWithLibraryData(t *testing.T) {
	if testing.Short() {
		t.Skip("renders a full day")
	}
	repoData, _ := filepath.Abs("../../data")
	if _, err := os.Stat(filepath.Join(repoData, "tsumego", "schedule.json")); err != nil {
		t.Skip("library data not present")
	}

	dataDir := t.TempDir()
	for _, library := range []string{"tsumego", "pro_games"} {
		if err := os.Symlink(filepath.Join(repoData, library), filepath.Join(dataDir, library)); err != nil {
			t.Fatal(err)
		}
	}
	builder := NewBuilder(dataDir, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)

	manifest, err := builder.Build(time.Date(2026, 11, 30, 0, 5, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if want := 2 + 66; len(manifest.Files) != want {
		t.Errorf("%d screens; want %d", len(manifest.Files), want)
	}
	for _, name := range []string{"problem.png", "solution.png", "replay_00.png", "replay_65.png"} {
		if manifest.Files[name] == "" {
			t.Errorf("missing %s", name)
		}
	}
}
