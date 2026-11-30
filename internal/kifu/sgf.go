package kifu

import (
	"errors"
	"fmt"
	"github.com/rooklift/sgf"
)

var ErrBadMove = errors.New("invalid move")
var ErrBoardSize = errors.New("unsupported board size")

func ParseSGF(sgfText string) (*Game, error) {
	root, err := sgf.LoadSGF(sgfText)
	if err != nil {
		return nil, fmt.Errorf("kifu: %w", err)
	}

	w, h := root.RootBoardSize()
	if w != 19 || h != 19 {
		return nil, fmt.Errorf("kifu: board %dx%d: %w", w, h, ErrBoardSize)
	}

	if root.HasKey("B") || root.HasKey("W") {
		return nil, fmt.Errorf("kifu: move in root node: %w", ErrBadMove)
	}

	result, _ := root.GetValue("RE")
	blackName, _ := root.GetValue("PB")
	blackRank, _ := root.GetValue("BR")
	whiteName, _ := root.GetValue("PW")
	whiteRank, _ := root.GetValue("WR")
	date, _ := root.GetValue("DT")
	event, _ := root.GetValue("EV")

	var moves []Move
	mainLine := []*sgf.Node{root}
	line := root.GetEnd().GetLine()
	for _, node := range line[1:] {
		colour := sgf.BLACK
		point, ok := node.GetValue("B")
		if !ok {
			colour = sgf.WHITE
			point, ok = node.GetValue("W")
			if !ok {
				continue
			}
		}

		switch {
		case point == "" || point == "tt":
			point = ""
		case !sgf.ValidPoint(point, 19, 19):
			return nil, fmt.Errorf("kifu: move %d: bad point %q: %w", len(moves)+1, point, ErrBadMove)
		}

		mainLine = append(mainLine, node)
		moves = append(moves, Move{
			Colour: colour,
			Point:  point,
		})
	}

	return &Game{
		Black: Player{
			Name: blackName,
			Rank: blackRank,
		},
		White: Player{
			Name: whiteName,
			Rank: whiteRank,
		},
		Result:   result,
		Date:     date,
		Event:    event,
		Komi:     root.RootKomi(),
		Handicap: root.RootHandicap(),
		Moves:    moves,
		mainLine: mainLine,
	}, nil
}
