package kifu

import (
	"fmt"
	"github.com/rooklift/sgf"
)

type Player struct {
	Name string
	Rank string
}

type Move struct {
	Colour sgf.Colour
	Point  string
}

type Game struct {
	Black, White Player
	Result       string
	Date         string
	Event        string
	Komi         float64
	Handicap     int
	Moves        []Move
	mainLine     []*sgf.Node
}

func (g *Game) Prisoners(move int) (capturesByBlack, capturesByWhite int) {
	board := g.BoardAfter(move)
	return board.CapturesBy[sgf.BLACK], board.CapturesBy[sgf.WHITE]
}

func (g *Game) BoardAfter(move int) *sgf.Board {
	if move < 0 || move > len(g.Moves) {
		panic(fmt.Sprintf("kifu: BoardAfter(%d) out of range [0, %d]", move, len(g.Moves)))
	}

	return g.mainLine[move].Board()
}
