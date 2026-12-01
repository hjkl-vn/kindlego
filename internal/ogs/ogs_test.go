package ogs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

const testPlayerID = 42

// Rating 1500 is about 6k; 1250 is weaker than 9k.
const historyTSV = "ended\tgame_id\tplayed_black\thandicap\trating\tdeviation\tvolatility\topponent_id\topponent_rating\topponent_deviation\toutcome\textra\tannulled\tresult\n" +
	"1000\t101\t1\t0\t1500.0\t60\t0.06\t7\t1600.0\t60\t1\tnull\t0\tResignation\n" + // qualifies (older)
	"3000\t102\t0\t0\t1500.0\t60\t0.06\t8\t1400.0\t60\t1\tnull\t0\tResignation\n" + // opponent weaker
	"4000\t103\t0\t0\t1500.0\t60\t0.06\t9\t1700.0\t60\t0\tnull\t0\tResignation\n" + // lost
	"5000\t104\t0\t0\t1250.0\t60\t0.06\t9\t1700.0\t60\t1\tnull\t0\tResignation\n" + // too weak
	"6000\t105\t0\t0\t1500.0\t60\t0.06\t9\t1700.0\t60\t1\tnull\t1\tResignation\n" + // annulled
	"7000\t106\t1\t0\t1500.0\t60\t0.06\t10\t1650.0\t60\t1\tnull\t0\t10.5 points\n" + // qualifies, bot opponent
	"8000\t107\t0\t0\t1500.0\t60\t0.06\t11\t1550.0\t60\t1\tnull\t0\tTimeout\n" // qualifies (newest)

func detailsJSON(gameID int64, opponentUIClass string, moveCount int, blackLost bool, outcome string) string {
	moves := strings.TrimSuffix(strings.Repeat("[3,3,1000],", moveCount), ",")
	return fmt.Sprintf(`{
		"id": %d, "width": 19, "height": 19, "rengo": false, "annulled": false,
		"black_lost": %t, "white_lost": %t, "outcome": %q,
		"players": {
			"black": {"id": 99, "username": "Opponent", "ui_class": %q},
			"white": {"id": %d, "username": "Me", "ui_class": ""}
		},
		"historical_ratings": {
			"black": {"ratings": {"overall": {"rating": 1700.0}}},
			"white": {"ratings": {"overall": {"rating": 1500.0}}}
		},
		"gamedata": {"moves": [%s]}
	}`, gameID, blackLost, !blackLost, outcome, opponentUIClass, testPlayerID, moves)
}

const gameSGF = `(;FF[4]GM[1]SZ[19]PB[opponent-handle]PW[me-handle]BR[1k]WR[1k]DT[2026-11-05]KM[6.5]RE[W+10.5];B[pd](;W[dp](;B[pp])))`

func newFakeOGS(t *testing.T) (*Client, *int) {
	t.Helper()
	detailRequests := 0
	mux := http.NewServeMux()
	mux.HandleFunc("GET /termination-api/player/42/v5-rating-history", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, historyTSV)
	})
	mux.HandleFunc("GET /api/v1/games/{id}", func(w http.ResponseWriter, r *http.Request) {
		detailRequests++
		switch r.PathValue("id") {
		case "107":
			fmt.Fprint(w, detailsJSON(107, "", 120, true, "Timeout"))
		case "106":
			fmt.Fprint(w, detailsJSON(106, "bot", 200, true, "10.5 points"))
		case "101":
			fmt.Fprint(w, detailsJSON(101, "", 200, true, "Resignation"))
		default:
			http.NotFound(w, r)
		}
	})
	mux.HandleFunc("GET /api/v1/games/{id}/sgf", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, gameSGF)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	client := NewClient()
	client.BaseURL = server.URL
	client.PlayerID = testPlayerID
	return client, &detailRequests
}

func TestCandidates(t *testing.T) {
	client, _ := newFakeOGS(t)
	got, err := client.Candidates(context.Background())
	if err != nil {
		t.Fatalf("Candidates: %v", err)
	}
	if want := []int64{107, 106, 101}; !reflect.DeepEqual(got, want) {
		t.Errorf("Candidates = %v; want %v (won, not annulled, 9k+, stronger opponent, newest first)", got, want)
	}
}

func TestPickGame(t *testing.T) {
	client, detailRequests := newFakeOGS(t)

	// 107 has too few moves and 106 is against a bot, so 101 is picked.
	game, gameID, err := client.PickGame(context.Background(), map[int64]bool{})
	if err != nil {
		t.Fatalf("PickGame: %v", err)
	}
	if gameID != 101 {
		t.Fatalf("picked %d; want 101", gameID)
	}
	if *detailRequests != 3 {
		t.Errorf("%d detail requests; want 3 (stop at the first that passes)", *detailRequests)
	}

	if game.Black.Name != "Opponent" || game.Black.Rank != "3k" || game.White.Name != "Me" || game.White.Rank != "6k" {
		t.Errorf("players = %+v, %+v; want names from OGS and ranks at game time", game.Black, game.White)
	}
	if game.Result != "W+R" || game.Event != "OGS #101" || game.Date != "2026-11-05" || len(game.Moves) != 3 {
		t.Errorf("game = result %q event %q date %q moves %d", game.Result, game.Event, game.Date, len(game.Moves))
	}
}

func TestPickGameSkipsShown(t *testing.T) {
	client, _ := newFakeOGS(t)
	_, _, err := client.PickGame(context.Background(), map[int64]bool{101: true})
	if !errors.Is(err, ErrNoGame) {
		t.Errorf("err = %v; want %v", err, ErrNoGame)
	}
}

func TestPickGameUnreachable(t *testing.T) {
	client := NewClient()
	client.BaseURL = "http://127.0.0.1:1"
	if _, _, err := client.PickGame(context.Background(), nil); err == nil {
		t.Error("unreachable OGS: want error")
	}
}

func TestRankLabel(t *testing.T) {
	tests := []struct {
		rating float64
		want   string
	}{
		{1500, "6k"},
		{1700, "3k"},
		{1310, "9k"},
		{2000, "1d"},
		{2300, "5d"},
		{0, ""},
		{-100, ""},
	}
	for _, tt := range tests {
		if got := rankLabel(tt.rating); got != tt.want {
			t.Errorf("rankLabel(%v) = %q (rank %.2f); want %q", tt.rating, got, rankFromRating(tt.rating), tt.want)
		}
	}
}

func TestSGFResult(t *testing.T) {
	tests := []struct {
		blackLost, whiteLost bool
		outcome, want        string
	}{
		{true, false, "Resignation", "W+R"},
		{false, true, "Timeout", "B+T"},
		{true, false, "10.5 points", "W+10.5"},
		{false, true, "Disqualification", "B+F"},
		{false, false, "Cancellation", ""},
	}
	for _, tt := range tests {
		details := Details{BlackLost: tt.blackLost, WhiteLost: tt.whiteLost, Outcome: tt.outcome}
		if got := details.sgfResult(); got != tt.want {
			t.Errorf("sgfResult(%q) = %q; want %q", tt.outcome, got, tt.want)
		}
	}
}

func TestRejection(t *testing.T) {
	passing := func() Details {
		var d Details
		d.Width, d.Height = 19, 19
		d.Players.White.ID = testPlayerID
		d.Gamedata.Moves = make([]json.RawMessage, 200)
		return d
	}
	tests := []struct {
		name   string
		change func(*Details)
		wantOK bool
	}{
		{"passes", func(*Details) {}, true},
		{"13x13", func(d *Details) { d.Width, d.Height = 13, 13 }, false},
		{"rengo", func(d *Details) { d.Rengo = true }, false},
		{"bot opponent", func(d *Details) { d.Players.Black.UIClass = "bot" }, false},
		{"bot is me, not the opponent", func(d *Details) { d.Players.White.UIClass = "bot" }, true},
		{"149 moves", func(d *Details) { d.Gamedata.Moves = make([]json.RawMessage, 149) }, false},
		{"351 moves", func(d *Details) { d.Gamedata.Moves = make([]json.RawMessage, 351) }, false},
	}
	for _, tt := range tests {
		details := passing()
		tt.change(&details)
		if reason := details.rejection(testPlayerID); (reason == "") != tt.wantOK {
			t.Errorf("%s: rejection = %q; want ok=%v", tt.name, reason, tt.wantOK)
		}
	}
}
