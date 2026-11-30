package daily

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"hjkl.vn/kindlego/internal/kifu"
	"hjkl.vn/kindlego/internal/schedule"
)

const (
	shownGamesName = "shown_games.json"
	ogsTimeout     = 2 * time.Minute
)

// WeekendGames supplies the player's own games; ogs.Client implements it.
type WeekendGames interface {
	PickGame(ctx context.Context, shown map[int64]bool) (*kifu.Game, int64, error)
	LoadGame(ctx context.Context, gameID int64) (*kifu.Game, error)
}

type ShownGame struct {
	ID   int64  `json:"id"`
	Date string `json:"date"`
}

type shownGamesFile struct {
	Games []ShownGame `json:"games"`
}

func (b *Builder) shownGamesPath() string { return filepath.Join(b.dataDir, shownGamesName) }

// readShownGames returns the OGS games already shown; a missing file means
// none.
func (b *Builder) readShownGames() ([]ShownGame, error) {
	data, err := os.ReadFile(b.shownGamesPath())
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var file shownGamesFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("%s: %w", shownGamesName, err)
	}
	return file.Games, nil
}

// recordShownGame adds a game shown on date, unless that date already has
// it, writing the file atomically.
func (b *Builder) recordShownGame(gameID int64, date string) error {
	games, err := b.readShownGames()
	if err != nil {
		return err
	}
	for _, shown := range games {
		if shown.ID == gameID && shown.Date == date {
			return nil
		}
	}
	games = append(games, ShownGame{ID: gameID, Date: date})

	data, err := json.MarshalIndent(shownGamesFile{Games: games}, "", "  ")
	if err != nil {
		return err
	}
	temporaryPath := b.shownGamesPath() + ".new"
	if err := os.WriteFile(temporaryPath, data, 0o644); err != nil {
		return err
	}
	return os.Rename(temporaryPath, b.shownGamesPath())
}

// replayGame picks date's game: on weekends the player's OGS game, falling
// back to the pro library when OGS fails or no unshown game qualifies.
func (b *Builder) replayGame(date time.Time) (*kifu.Game, GameInfo, error) {
	if isWeekend(date) && b.weekendGames != nil {
		game, info, err := b.ogsGame(date)
		if err == nil {
			return game, info, nil
		}
		b.log.Warn("no OGS game; using the pro library", "date", date.Format(time.DateOnly), "err", err)
	}
	return b.proGame(date)
}

// ogsGame reuses the game already recorded for date, so a rebuild shows
// the same game; otherwise it picks the newest game not shown before.
func (b *Builder) ogsGame(date time.Time) (*kifu.Game, GameInfo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), ogsTimeout)
	defer cancel()

	shownGames, err := b.readShownGames()
	if err != nil {
		return nil, GameInfo{}, err
	}
	dateText := date.Format(time.DateOnly)
	shown := map[int64]bool{}
	recordedID := int64(0)
	for _, game := range shownGames {
		shown[game.ID] = true
		if game.Date == dateText {
			recordedID = game.ID
		}
	}

	var game *kifu.Game
	gameID := recordedID
	if recordedID != 0 {
		game, err = b.weekendGames.LoadGame(ctx, recordedID)
	} else {
		game, gameID, err = b.weekendGames.PickGame(ctx, shown)
	}
	if err != nil {
		return nil, GameInfo{}, err
	}
	if len(game.Moves) < schedule.ReplayFrameCount {
		return nil, GameInfo{}, fmt.Errorf("OGS game %d: %d moves: %w", gameID, len(game.Moves), schedule.ErrTooFewMoves)
	}

	return game, GameInfo{
		ID: fmt.Sprintf("ogs-%d", gameID), Source: "ogs", OGSID: gameID,
		Black: game.Black.Name, White: game.White.Name,
		Result: game.Result, Moves: len(game.Moves),
	}, nil
}
