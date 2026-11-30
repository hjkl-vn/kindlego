// Package build turns games and problems into render inputs.
package build

import (
	"fmt"
	"strings"

	"github.com/rooklift/sgf"
	"hjkl.vn/kindlego/internal/kifu"
	"hjkl.vn/kindlego/internal/render"
	"hjkl.vn/kindlego/internal/tsumego"
)

// pointFromSGF converts an SGF point ("dd", y counted from the top) to a
// render point (row counted from the bottom).
func pointFromSGF(point string) render.Point {
	x, y, _ := sgf.ParsePoint(point, 19, 19)
	return render.Point{Row: 18 - y, Col: x}
}

func stoneFromColour(colour sgf.Colour) render.Stone {
	if colour == sgf.BLACK {
		return render.Black
	}
	return render.White
}

func diagramFromStones(stones map[string]sgf.Colour, numbers map[string]int) render.Diagram {
	diagram := render.Diagram{Stones: map[render.Point]render.Stone{}, Numbers: map[render.Point]int{}}
	for point, colour := range stones {
		diagram.Stones[pointFromSGF(point)] = stoneFromColour(colour)
	}
	for point, number := range numbers {
		diagram.Numbers[pointFromSGF(point)] = number
	}
	return diagram
}

func boardStones(board *sgf.Board) map[string]sgf.Colour {
	stones := map[string]sgf.Colour{}
	for x := range board.Width {
		for y := range board.Height {
			if colour := board.State[x][y]; colour != sgf.EMPTY {
				stones[sgf.Point(x, y)] = colour
			}
		}
	}
	return stones
}

// ReplayFrame builds frame frameIndex of a game split into chunks.
func ReplayFrame(game *kifu.Game, chunks []int, frameIndex int) (render.ReplayFrame, error) {
	if frameIndex < 0 || frameIndex >= len(chunks) {
		return render.ReplayFrame{}, fmt.Errorf("build: frame %d out of range [0, %d)", frameIndex, len(chunks))
	}

	movesBefore := 0
	for _, chunk := range chunks[:frameIndex] {
		movesBefore += chunk
	}
	lastMove := movesBefore + chunks[frameIndex]
	if lastMove > len(game.Moves) {
		return render.ReplayFrame{}, fmt.Errorf("build: chunks cover %d moves; game has %d", lastMove, len(game.Moves))
	}

	annotation := game.Annotate(movesBefore, lastMove)
	capturesByBlack, capturesByWhite := game.Prisoners(lastMove)
	frame := render.ReplayFrame{
		Black:      render.PlayerLine{Name: game.Black.Name, Rank: game.Black.Rank, Captures: capturesByBlack},
		White:      render.PlayerLine{Name: game.White.Name, Rank: game.White.Rank, Captures: capturesByWhite},
		Date:       game.Date,
		Komi:       game.Komi,
		Diagram:    diagramFromStones(boardStones(game.BoardAfter(lastMove)), annotation.Numbers),
		FirstMove:  movesBefore + 1,
		LastMove:   lastMove,
		TotalMoves: len(game.Moves),
		Notes:      annotation.Notes,
	}
	if lastMove == len(game.Moves) {
		frame.Result = game.ResultText()
	}
	return frame, nil
}

// Problem builds one problem panel from its manifest entry and SGF text.
func Problem(entry tsumego.Entry, sgfText string) (render.Problem, error) {
	board, err := tsumego.SetupBoard(sgfText)
	if err != nil {
		return render.Problem{}, fmt.Errorf("build: problem %s: %w", entry.ID, err)
	}
	return render.Problem{
		Region:  cropRegion(entry),
		Diagram: diagramFromStones(boardStones(board), nil),
		Caption: entry.Title,
	}, nil
}

// Solution builds the panel shown at 21:00 in place of Problem: same crop,
// the first correct line in book style, and "Solution" plus any notes as
// the caption.
func Solution(entry tsumego.Entry, sgfText string) (render.Problem, error) {
	solution, err := tsumego.BookSolution(sgfText)
	if err != nil {
		return render.Problem{}, fmt.Errorf("build: solution %s: %w", entry.ID, err)
	}
	return render.Problem{
		Region:  cropRegion(entry),
		Diagram: diagramFromStones(solution.Stones, solution.Numbers),
		Caption: strings.Join(append([]string{"Solution"}, solution.Notes...), " · "),
	}, nil
}

func cropRegion(entry tsumego.Entry) render.Region {
	return render.Region{
		MinRow: entry.Crop[0], MaxRow: entry.Crop[1],
		MinCol: entry.Crop[2], MaxCol: entry.Crop[3],
	}
}
