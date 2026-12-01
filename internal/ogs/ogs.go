// Package ogs picks weekend replay games from a player's finished OGS games,
// using only public, unauthenticated endpoints.
package ogs

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"hjkl.vn/kindlego/internal/kifu"
)

const (
	DefaultBaseURL  = "https://online-go.com"
	DefaultPlayerID = 1182443

	// Rank 21 is 9k, rank 30 is 1d.
	minimumRank  = 21
	minimumMoves = 150
	maximumMoves = 350
)

var ErrNoGame = errors.New("no unshown game qualifies")

type Client struct {
	BaseURL  string
	PlayerID int64
	HTTP     *http.Client
}

func NewClient() *Client {
	return &Client{
		BaseURL:  DefaultBaseURL,
		PlayerID: DefaultPlayerID,
		HTTP:     &http.Client{Timeout: 30 * time.Second},
	}
}

// rankFromRating converts an OGS rating to its rank number (21 = 9k,
// 30 = 1d).
func rankFromRating(rating float64) float64 {
	return math.Log(rating/525) * 23.15
}

// rankLabel formats a rating as "6k" or "2d", or "" when OGS has no
// rating for the player, so the header leaves the rank out.
func rankLabel(rating float64) string {
	if rating <= 0 || math.IsNaN(rating) || math.IsInf(rating, 0) {
		return ""
	}
	rank := int(math.Floor(rankFromRating(rating)))
	if rank >= 30 {
		return fmt.Sprintf("%dd", rank-29)
	}
	return fmt.Sprintf("%dk", 30-rank)
}

// Candidates returns the ids of rated games the player won, not annulled,
// at 9k or stronger, against a stronger opponent, newest first.
func (c *Client) Candidates(ctx context.Context) ([]int64, error) {
	body, err := c.get(ctx, fmt.Sprintf("/termination-api/player/%d/v5-rating-history", c.PlayerID))
	if err != nil {
		return nil, err
	}

	reader := csv.NewReader(strings.NewReader(string(body)))
	reader.Comma = '\t'
	reader.LazyQuotes = true
	reader.FieldsPerRecord = -1
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("ogs: rating history: %w", err)
	}
	if len(records) == 0 {
		return nil, errors.New("ogs: rating history is empty")
	}

	column := map[string]int{}
	for index, name := range records[0] {
		column[name] = index
	}
	for _, name := range []string{"ended", "game_id", "rating", "opponent_rating", "outcome", "annulled"} {
		if _, ok := column[name]; !ok {
			return nil, fmt.Errorf("ogs: rating history has no %q column", name)
		}
	}

	type candidate struct {
		gameID int64
		ended  int64
	}
	var candidates []candidate
	for _, record := range records[1:] {
		field := func(name string) string {
			if index := column[name]; index < len(record) {
				return record[index]
			}
			return ""
		}
		rating, ratingErr := strconv.ParseFloat(field("rating"), 64)
		opponentRating, opponentErr := strconv.ParseFloat(field("opponent_rating"), 64)
		gameID, idErr := strconv.ParseInt(field("game_id"), 10, 64)
		ended, _ := strconv.ParseInt(field("ended"), 10, 64)
		if ratingErr != nil || opponentErr != nil || idErr != nil {
			continue
		}

		won := field("outcome") == "1"
		annulled := field("annulled") != "0"
		if won && !annulled && rankFromRating(rating) >= minimumRank && opponentRating > rating {
			candidates = append(candidates, candidate{gameID, ended})
		}
	}

	slices.SortStableFunc(candidates, func(a, b candidate) int {
		switch {
		case a.ended > b.ended:
			return -1
		case a.ended < b.ended:
			return 1
		}
		return 0
	})
	ids := make([]int64, len(candidates))
	for index, candidate := range candidates {
		ids[index] = candidate.gameID
	}
	return ids, nil
}

type playerDetails struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	UIClass  string `json:"ui_class"`
}

type historicalPlayer struct {
	Ratings struct {
		Overall struct {
			Rating float64 `json:"rating"`
		} `json:"overall"`
	} `json:"ratings"`
}

// Details is the part of /api/v1/games/<id> the filters and normaliser use.
type Details struct {
	ID        int64  `json:"id"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	Rengo     bool   `json:"rengo"`
	Annulled  bool   `json:"annulled"`
	BlackLost bool   `json:"black_lost"`
	WhiteLost bool   `json:"white_lost"`
	Outcome   string `json:"outcome"`
	Players   struct {
		Black playerDetails `json:"black"`
		White playerDetails `json:"white"`
	} `json:"players"`
	HistoricalRatings struct {
		Black historicalPlayer `json:"black"`
		White historicalPlayer `json:"white"`
	} `json:"historical_ratings"`
	Gamedata struct {
		Moves []json.RawMessage `json:"moves"`
	} `json:"gamedata"`
}

func (c *Client) Details(ctx context.Context, gameID int64) (Details, error) {
	body, err := c.get(ctx, fmt.Sprintf("/api/v1/games/%d", gameID))
	if err != nil {
		return Details{}, err
	}
	var details Details
	if err := json.Unmarshal(body, &details); err != nil {
		return Details{}, fmt.Errorf("ogs: game %d: %w", gameID, err)
	}
	return details, nil
}

// rejection returns why a game fails the per-game filters, or "" if it
// passes.
func (d Details) rejection(playerID int64) string {
	opponent := d.Players.White
	if d.Players.White.ID == playerID {
		opponent = d.Players.Black
	}
	moveCount := len(d.Gamedata.Moves)
	switch {
	case d.Width != 19 || d.Height != 19:
		return fmt.Sprintf("board %dx%d", d.Width, d.Height)
	case d.Rengo:
		return "rengo"
	case d.Annulled:
		return "annulled"
	case strings.Contains(opponent.UIClass, "bot"):
		return "opponent is a bot"
	case moveCount < minimumMoves || moveCount > maximumMoves:
		return fmt.Sprintf("%d moves", moveCount)
	}
	return ""
}

// sgfResult turns OGS's outcome into the standard RE form.
func (d Details) sgfResult() string {
	winner := ""
	switch {
	case d.BlackLost && !d.WhiteLost:
		winner = "W"
	case d.WhiteLost && !d.BlackLost:
		winner = "B"
	default:
		return ""
	}

	outcome := strings.TrimSpace(d.Outcome)
	switch lower := strings.ToLower(outcome); {
	case lower == "resignation":
		return winner + "+R"
	case lower == "timeout":
		return winner + "+T"
	case strings.HasSuffix(lower, " points"):
		return winner + "+" + strings.TrimSuffix(outcome, " points")
	}
	return winner + "+F"
}

// LoadGame downloads a game's SGF and normalises it in memory: names and
// ranks at game time from the details, standard result, event "OGS #<id>".
func (c *Client) LoadGame(ctx context.Context, gameID int64) (*kifu.Game, error) {
	details, err := c.Details(ctx, gameID)
	if err != nil {
		return nil, err
	}
	return c.loadGame(ctx, details)
}

func (c *Client) loadGame(ctx context.Context, details Details) (*kifu.Game, error) {
	sgfText, err := c.get(ctx, fmt.Sprintf("/api/v1/games/%d/sgf", details.ID))
	if err != nil {
		return nil, err
	}
	game, err := kifu.ParseSGF(string(sgfText))
	if err != nil {
		return nil, fmt.Errorf("ogs: game %d: %w", details.ID, err)
	}

	game.Black = kifu.Player{Name: details.Players.Black.Username, Rank: rankLabel(details.HistoricalRatings.Black.Ratings.Overall.Rating)}
	game.White = kifu.Player{Name: details.Players.White.Username, Rank: rankLabel(details.HistoricalRatings.White.Ratings.Overall.Rating)}
	game.Result = details.sgfResult()
	game.Event = fmt.Sprintf("OGS #%d", details.ID)
	return game, nil
}

// PickGame walks the candidates newest first, skipping shown games, and
// returns the first one that passes every filter. A game whose details or
// SGF cannot be loaded is skipped; its error is reported only if no game
// qualifies.
func (c *Client) PickGame(ctx context.Context, shown map[int64]bool) (*kifu.Game, int64, error) {
	candidates, err := c.Candidates(ctx)
	if err != nil {
		return nil, 0, err
	}
	var lastErr error
	for _, gameID := range candidates {
		if shown[gameID] {
			continue
		}
		if err := ctx.Err(); err != nil {
			return nil, 0, err
		}
		details, err := c.Details(ctx, gameID)
		if err != nil {
			lastErr = err
			continue
		}
		if details.rejection(c.PlayerID) != "" {
			continue
		}
		game, err := c.loadGame(ctx, details)
		if err != nil {
			lastErr = err
			continue
		}
		return game, gameID, nil
	}
	if lastErr != nil {
		return nil, 0, fmt.Errorf("%w (last error: %v)", ErrNoGame, lastErr)
	}
	return nil, 0, ErrNoGame
}

func (c *Client) get(ctx context.Context, path string) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+path, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", "kindlego (fridge Go display)")
	response, err := c.HTTP.Do(request)
	if err != nil {
		return nil, fmt.Errorf("ogs: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ogs: GET %s: %s", path, response.Status)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 8<<20))
	if err != nil {
		return nil, fmt.Errorf("ogs: GET %s: %w", path, err)
	}
	return body, nil
}
