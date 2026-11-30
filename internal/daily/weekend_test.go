package daily

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"hjkl.vn/kindlego/internal/kifu"
	"hjkl.vn/kindlego/internal/schedule"
)

var (
	saturday = time.Date(2026, 12, 5, 0, 5, 0, 0, time.UTC)
	sunday   = time.Date(2026, 12, 6, 0, 5, 0, 0, time.UTC)
	monday   = time.Date(2026, 12, 7, 0, 5, 0, 0, time.UTC)
)

// gameSGF returns a capture-free game: Black fills rows a, c, e and White
// rows k, m, o, so no group ever loses its last liberty.
func gameSGF(moveCount int, blackName string) string {
	var moves strings.Builder
	for moveIndex := range moveCount {
		column := string(rune('a' + moveIndex/2%19))
		if moveIndex%2 == 0 {
			moves.WriteString(";B[" + column + string("ace"[moveIndex/38]) + "]")
		} else {
			moves.WriteString(";W[" + column + string("kmo"[moveIndex/38]) + "]")
		}
	}
	return fmt.Sprintf("(;SZ[19]PB[%s]PW[White]RE[B+R]%s)", blackName, moves.String())
}

type fakeOGS struct {
	pickedID  int64
	pickErr   error
	loadErr   error
	picks     []map[int64]bool
	loadedIDs []int64
}

func (f *fakeOGS) game(gameID int64) *kifu.Game {
	game, _ := kifu.ParseSGF(gameSGF(100, fmt.Sprintf("ogs-player-%d", gameID)))
	return game
}

func (f *fakeOGS) PickGame(ctx context.Context, shown map[int64]bool) (*kifu.Game, int64, error) {
	f.picks = append(f.picks, shown)
	if f.pickErr != nil {
		return nil, 0, f.pickErr
	}
	gameID := f.pickedID
	for shown[gameID] {
		gameID++
	}
	return f.game(gameID), gameID, nil
}

func (f *fakeOGS) LoadGame(ctx context.Context, gameID int64) (*kifu.Game, error) {
	f.loadedIDs = append(f.loadedIDs, gameID)
	if f.loadErr != nil {
		return nil, f.loadErr
	}
	return f.game(gameID), nil
}

// newWeekendBuilder sets up a pro library of three games and a builder
// whose prepare step only picks the replay game.
func newWeekendBuilder(t *testing.T, weekendGames WeekendGames) *Builder {
	t.Helper()
	dataDir := t.TempDir()
	gamesDir := filepath.Join(dataDir, "pro_games", "games")
	if err := os.MkdirAll(gamesDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"pro0", "pro1", "pro2"} {
		if err := os.WriteFile(filepath.Join(gamesDir, id+".sgf"), []byte(gameSGF(90, id)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	scheduleJSON := `{"games": ["pro0", "pro1", "pro2"]}`
	if err := os.WriteFile(filepath.Join(dataDir, "pro_games", "schedule.json"), []byte(scheduleJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	builder := NewBuilder(dataDir, slog.New(slog.NewTextHandler(io.Discard, nil)), weekendGames)
	builder.prepareSetup = func(date time.Time) ([]screen, Manifest, error) {
		_, info, err := builder.replayGame(date)
		return []screen{fakeScreen("problem.png")}, Manifest{Game: info}, err
	}
	return builder
}

func TestGameSGFHasNoCaptures(t *testing.T) {
	game, err := kifu.ParseSGF(gameSGF(100, "x"))
	if err != nil {
		t.Fatal(err)
	}
	if black, white := game.Prisoners(len(game.Moves)); black+white != 0 || len(game.Moves) < schedule.ReplayFrameCount {
		t.Errorf("fixture: %d moves, captures %d/%d", len(game.Moves), black, white)
	}
}

func TestWeekendUsesOGSAndRecordsIt(t *testing.T) {
	ogsGames := &fakeOGS{pickedID: 500}
	builder := newWeekendBuilder(t, ogsGames)

	manifest, err := builder.Build(saturday)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if manifest.Game.Source != "ogs" || manifest.Game.OGSID != 500 || manifest.Game.Black != "ogs-player-500" {
		t.Errorf("game = %+v; want OGS game 500", manifest.Game)
	}

	shown, err := builder.readShownGames()
	if err != nil {
		t.Fatal(err)
	}
	if want := []ShownGame{{500, "2026-12-05"}}; len(shown) != 1 || shown[0] != want[0] {
		t.Errorf("shown = %+v; want %+v", shown, want)
	}
}

func TestWeekendRebuildReusesRecordedGame(t *testing.T) {
	ogsGames := &fakeOGS{pickedID: 500}
	builder := newWeekendBuilder(t, ogsGames)
	if _, err := builder.Build(saturday); err != nil {
		t.Fatal(err)
	}

	ogsGames.pickedID = 900
	manifest, err := builder.Build(saturday)
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Game.OGSID != 500 || len(ogsGames.loadedIDs) != 1 || ogsGames.loadedIDs[0] != 500 {
		t.Errorf("rebuild showed %d (loaded %v); want Saturday's game 500 again", manifest.Game.OGSID, ogsGames.loadedIDs)
	}
	if len(ogsGames.picks) != 1 {
		t.Errorf("PickGame called %d times; want only for the first build", len(ogsGames.picks))
	}
	if shown, _ := builder.readShownGames(); len(shown) != 1 {
		t.Errorf("shown = %+v; want one entry", shown)
	}
}

func TestSundaySkipsSaturdaysGame(t *testing.T) {
	ogsGames := &fakeOGS{pickedID: 500}
	builder := newWeekendBuilder(t, ogsGames)
	if _, err := builder.Build(saturday); err != nil {
		t.Fatal(err)
	}

	manifest, err := builder.Build(sunday)
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Game.OGSID != 501 {
		t.Errorf("Sunday showed %d; want 501, the next unshown game", manifest.Game.OGSID)
	}
	if lastPick := ogsGames.picks[len(ogsGames.picks)-1]; !lastPick[500] {
		t.Errorf("Sunday's pick skipped %v; want Saturday's 500 skipped", lastPick)
	}
}

func TestWeekendFallsBackToProLibrary(t *testing.T) {
	tests := []struct {
		name    string
		ogs     *fakeOGS
		builder func(*fakeOGS) WeekendGames
	}{
		{"OGS unreachable", &fakeOGS{pickErr: errors.New("connection refused")}, func(f *fakeOGS) WeekendGames { return f }},
		{"no unshown game", &fakeOGS{pickErr: errors.New("no unshown game qualifies")}, func(f *fakeOGS) WeekendGames { return f }},
		{"OGS disabled", nil, func(*fakeOGS) WeekendGames { return nil }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := newWeekendBuilder(t, tt.builder(tt.ogs))
			manifest, err := builder.Build(saturday)
			if err != nil {
				t.Fatalf("Build: %v", err)
			}
			if manifest.Game.Source != "pro-weekend-fallback" || manifest.Game.OGSID != 0 {
				t.Errorf("game = %+v; want the pro fallback", manifest.Game)
			}
			if shown, _ := builder.readShownGames(); len(shown) != 0 {
				t.Errorf("shown = %+v; want nothing recorded for a fallback", shown)
			}
		})
	}
}

func TestWeekdayNeverAsksOGS(t *testing.T) {
	ogsGames := &fakeOGS{pickedID: 500}
	builder := newWeekendBuilder(t, ogsGames)

	manifest, err := builder.Build(monday)
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Game.Source != "pro" || len(ogsGames.picks)+len(ogsGames.loadedIDs) != 0 {
		t.Errorf("Monday: game %+v, OGS calls %d", manifest.Game, len(ogsGames.picks)+len(ogsGames.loadedIDs))
	}
}

func TestFailedWeekendBuildRecordsNothing(t *testing.T) {
	ogsGames := &fakeOGS{pickedID: 500}
	builder := newWeekendBuilder(t, ogsGames)
	builder.prepareSetup = func(date time.Time) ([]screen, Manifest, error) {
		_, info, err := builder.replayGame(date)
		return []screen{fakeScreen("no/such/dir.png")}, Manifest{Game: info}, err
	}

	if _, err := builder.Build(saturday); err == nil {
		t.Fatal("Build succeeded; want a write error")
	}
	if shown, _ := builder.readShownGames(); len(shown) != 0 {
		t.Errorf("shown = %+v; want the game kept for a later build", shown)
	}
}
