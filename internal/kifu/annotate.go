package kifu

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/rooklift/sgf"
)

// Annotation numbers moves from+1..to on the board after move to,
// following the spec's current-position rule.
type Annotation struct {
	Numbers map[string]int // SGF point -> move number drawn on its stone
	Notes   []string       // point notes by first move, then passes, as in the prototype
}

func (g *Game) Annotate(from, to int) Annotation {
	if from < 0 || from > to || to > len(g.Moves) {
		panic(fmt.Sprintf("kifu: Annotate(%d, %d) out of range [0, %d]", from, to, len(g.Moves)))
	}

	board := g.BoardAfter(to)

	movesAtPoint := map[string][]int{}
	for moveNumber := from + 1; moveNumber <= to; moveNumber++ {
		point := g.Moves[moveNumber-1].Point
		if point != "" {
			movesAtPoint[point] = append(movesAtPoint[point], moveNumber)
		}
	}

	annotation := Annotation{Numbers: map[string]int{}}
	var passNotes []string
	for moveNumber := from + 1; moveNumber <= to; moveNumber++ {
		point := g.Moves[moveNumber-1].Point
		if point == "" {
			passNotes = append(passNotes, fmt.Sprintf("%d pass", moveNumber))
			continue
		}

		moveNumbers := movesAtPoint[point]
		if moveNumbers[0] != moveNumber {
			continue
		}

		// No later move in the range played here, so a stone on this point
		// after move to can only be the latest one.
		if board.Get(point) == sgf.EMPTY {
			annotation.Notes = append(annotation.Notes,
				fmt.Sprintf("%s at %s", joinMoveNumbers(moveNumbers), a19(point)))
			continue
		}

		latest := moveNumbers[len(moveNumbers)-1]
		annotation.Numbers[point] = latest
		if len(moveNumbers) > 1 {
			annotation.Notes = append(annotation.Notes,
				fmt.Sprintf("%s at %d", joinMoveNumbers(moveNumbers[:len(moveNumbers)-1]), latest))
		}
	}

	annotation.Notes = append(annotation.Notes, passNotes...)
	return annotation
}

func joinMoveNumbers(moveNumbers []int) string {
	texts := make([]string, len(moveNumbers))
	for i, moveNumber := range moveNumbers {
		texts[i] = strconv.Itoa(moveNumber)
	}
	return strings.Join(texts, ", ")
}

// a19 converts an SGF point like "dd" to A19 notation like "D16".
func a19(point string) string {
	const columnLetters = "ABCDEFGHJKLMNOPQRST"
	x, y, _ := sgf.ParsePoint(point, 19, 19)
	return fmt.Sprintf("%c%d", columnLetters[x], 19-y)
}
