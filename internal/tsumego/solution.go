package tsumego

import (
	"errors"
	"fmt"
	"strings"

	"github.com/rooklift/sgf"
)

var ErrNoSolution = errors.New("no correct line")

// Solution is the first correct line drawn book style: the first stone on
// each point keeps its colour and number even if captured, because the key
// move is often a sacrifice; later plays there become notes like "7 at 3".
type Solution struct {
	Stones  map[string]sgf.Colour
	Numbers map[string]int // numbered from 1
	Notes   []string       // in move order
}

func BookSolution(sgfText string) (Solution, error) {
	root, err := sgf.LoadSGF(sgfText)
	if err != nil {
		return Solution{}, fmt.Errorf("tsumego: %w", err)
	}
	correct := firstCorrectNode(root)
	if correct == nil {
		return Solution{}, fmt.Errorf("tsumego: %w", ErrNoSolution)
	}

	type firstPlay struct {
		colour     sgf.Colour
		moveNumber int
	}
	firstPlays := map[string]firstPlay{}
	solution := Solution{Stones: map[string]sgf.Colour{}, Numbers: map[string]int{}}

	moveNumber := 0
	for _, node := range correct.GetLine()[1:] {
		colour, point, isMove := nodeMove(node)
		if !isMove {
			continue
		}
		moveNumber++
		if point == "" {
			solution.Notes = append(solution.Notes, fmt.Sprintf("%d pass", moveNumber))
			continue
		}
		if first, seen := firstPlays[point]; seen {
			solution.Notes = append(solution.Notes, fmt.Sprintf("%d at %d", moveNumber, first.moveNumber))
			continue
		}
		firstPlays[point] = firstPlay{colour, moveNumber}
	}

	board := correct.Board()
	for x := range board.Width {
		for y := range board.Height {
			if colour := board.State[x][y]; colour != sgf.EMPTY {
				solution.Stones[sgf.Point(x, y)] = colour
			}
		}
	}
	for point, first := range firstPlays {
		solution.Stones[point] = first.colour
		solution.Numbers[point] = first.moveNumber
	}
	return solution, nil
}

// firstCorrectNode walks the tree depth first, children in order, and
// returns the first node whose comment starts with "Correct".
func firstCorrectNode(node *sgf.Node) *sgf.Node {
	if comment, ok := node.GetValue("C"); ok && strings.HasPrefix(strings.TrimSpace(comment), "Correct") {
		return node
	}
	for _, child := range node.Children() {
		if found := firstCorrectNode(child); found != nil {
			return found
		}
	}
	return nil
}

// nodeMove returns the node's move; point is "" for a pass.
func nodeMove(node *sgf.Node) (colour sgf.Colour, point string, isMove bool) {
	if point, ok := node.GetValue("B"); ok {
		return sgf.BLACK, normalisePass(point), true
	}
	if point, ok := node.GetValue("W"); ok {
		return sgf.WHITE, normalisePass(point), true
	}
	return sgf.EMPTY, "", false
}

func normalisePass(point string) string {
	if point == "tt" || !sgf.ValidPoint(point, 19, 19) {
		return ""
	}
	return point
}
