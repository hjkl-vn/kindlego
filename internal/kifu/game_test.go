package kifu

import (
	"testing"

	"github.com/rooklift/sgf"
)

const sgfText = `(;GM[1]FF[4]SZ[19]PB[Alice]PW[Bob]KM[6.5]RE[B+R];B[ab];W[aa];B[pd];W[dp];B[ba])`

var game, _ = ParseSGF(sgfText)

func TestInvalidBoardAfter(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected panic")
		}
	}()

	game.BoardAfter(len(game.Moves) + 1)
}

type Point struct {
	X, Y int
}

func TestBoardAfter(t *testing.T) {
	tests := []struct {
		move       int
		point      Point
		wantColour sgf.Colour
	}{
		{1, Point{X: 0, Y: 1}, sgf.BLACK},
		{2, Point{X: 0, Y: 0}, sgf.WHITE},
		{3, Point{X: 15, Y: 3}, sgf.BLACK},
		{4, Point{X: 3, Y: 15}, sgf.WHITE},
		{5, Point{X: 1, Y: 0}, sgf.BLACK},
	}

	for _, tt := range tests {
		board := game.BoardAfter(tt.move)
		if board.State[tt.point.X][tt.point.Y] != tt.wantColour {
			t.Errorf("Move %d made by %s", tt.move, tt.wantColour.Word())
		}
	}
}

func TestPrisoners(t *testing.T) {
	tests := []struct {
		move                                     int
		wantCapturesByBlack, wantCapturesByWhite int
	}{
		{0, 0, 0},
		{4, 0, 0},
		{5, 1, 0},
	}

	for _, tt := range tests {
		black, white := game.Prisoners(tt.move)
		if black != tt.wantCapturesByBlack || white != tt.wantCapturesByWhite {
			t.Errorf("Prisoners(%d) = %d, %d; want %d, %d",
				tt.move, black, white,
				tt.wantCapturesByBlack, tt.wantCapturesByWhite,
			)
		}
	}
}
