package kifu

import (
	"errors"
	"reflect"
	"testing"

	"github.com/rooklift/sgf"
)

func TestParseSGFMetadata(t *testing.T) {
	game, err := ParseSGF(`(;GM[1]FF[4]SZ[19]PB[Lee Sedol]BR[9p]PW[AlphaGo]WR[-]` +
		`KM[7.5]HA[0]RE[W+R]DT[2016-03-09]EV[Google DeepMind Challenge Match];B[pd])`)
	if err != nil {
		t.Fatalf("ParseSGF: %v", err)
	}

	want := Game{
		Black:    Player{Name: "Lee Sedol", Rank: "9p"},
		White:    Player{Name: "AlphaGo", Rank: "-"},
		Result:   "W+R",
		Date:     "2016-03-09",
		Event:    "Google DeepMind Challenge Match",
		Komi:     7.5,
		Handicap: 0,
	}
	got := *game
	got.Moves, got.mainLine = nil, nil
	if !reflect.DeepEqual(got, want) {
		t.Errorf("metadata = %+v; want %+v", got, want)
	}
}

func TestParseSGFMoves(t *testing.T) {
	tests := []struct {
		name      string
		sgfText   string
		wantMoves []Move
	}{
		{
			name:    "alternating moves",
			sgfText: `(;SZ[19];B[pd];W[dp];B[pp])`,
			wantMoves: []Move{
				{sgf.BLACK, "pd"}, {sgf.WHITE, "dp"}, {sgf.BLACK, "pp"},
			},
		},
		{
			name:      "empty and tt are both passes",
			sgfText:   `(;SZ[19];B[pd];W[tt];B[])`,
			wantMoves: []Move{{sgf.BLACK, "pd"}, {sgf.WHITE, ""}, {sgf.BLACK, ""}},
		},
		{
			name:      "nodes without a move are skipped",
			sgfText:   `(;SZ[19];C[opening comment];B[pd];C[another])`,
			wantMoves: []Move{{sgf.BLACK, "pd"}},
		},
		{
			name:      "main line follows the first variation",
			sgfText:   `(;SZ[19];B[pd](;W[dp])(;W[dd]))`,
			wantMoves: []Move{{sgf.BLACK, "pd"}, {sgf.WHITE, "dp"}},
		},
		{
			name:      "no moves",
			sgfText:   `(;SZ[19])`,
			wantMoves: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			game, err := ParseSGF(tt.sgfText)
			if err != nil {
				t.Fatalf("ParseSGF: %v", err)
			}
			if !reflect.DeepEqual(game.Moves, tt.wantMoves) {
				t.Errorf("Moves = %v; want %v", game.Moves, tt.wantMoves)
			}
			if len(game.mainLine) != len(game.Moves)+1 {
				t.Errorf("len(mainLine) = %d; want %d", len(game.mainLine), len(game.Moves)+1)
			}
		})
	}
}

func TestParseSGFErrors(t *testing.T) {
	tests := []struct {
		name    string
		sgfText string
		wantErr error
	}{
		{"not sgf", `not sgf`, nil},
		{"small board", `(;SZ[9];B[ee])`, ErrBoardSize},
		{"move in root", `(;SZ[19]B[pd];W[dp])`, ErrBadMove},
		{"point off board", `(;SZ[19];B[pd];W[zz])`, ErrBadMove},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			game, err := ParseSGF(tt.sgfText)
			if err == nil {
				t.Fatalf("ParseSGF = %+v; want error", game)
			}
			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Errorf("err = %v; want %v", err, tt.wantErr)
			}
		})
	}
}
