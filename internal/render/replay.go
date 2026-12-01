package render

import (
	"fmt"
	"image"
	"slices"
	"strings"

	"golang.org/x/image/font"
)

type PlayerLine struct {
	Name, Rank string
	Captures   int
}

// ReplayFrame is everything shown on one replay screen.
type ReplayFrame struct {
	Black, White PlayerLine
	Date         string
	Komi         float64
	Diagram      Diagram
	FirstMove    int
	LastMove     int
	TotalMoves   int
	Notes        []string
	Result       string // set on the final frame only
}

const (
	replayLineSpacingPixels = 50
	replayBoardTopPixels    = 262
	replayMarginPixels      = 48
	headerFirstRowPixels    = 82
	headerSecondRowPixels   = 146
	headerTextPixels        = 34
	headerStoneRadiusPixels = 15
	footerFirstRowPixels    = 1262
	footerTextPixels        = 34
	notesTextPixels         = 28
	notesLineHeightPixels   = 40
	notesLastRowMaxPixels   = ScreenHeight - 24
)

func DrawReplayFrame(frame ReplayFrame) *image.Gray {
	canvas := NewCanvas()

	drawPlayerLine(canvas, headerFirstRowPixels, Black, frame.Black)
	drawPlayerLine(canvas, headerSecondRowPixels, White, frame.White)
	rightPixels := float64(ScreenWidth - replayMarginPixels)
	detailFace := canvas.Face(Regular, headerTextPixels)
	canvas.Text(rightPixels, headerFirstRowPixels, frame.Date, detailFace, Mid, AnchorRightMiddle)
	canvas.Text(rightPixels, headerSecondRowPixels, fmt.Sprintf("Komi %g", frame.Komi), detailFace, Mid, AnchorRightMiddle)

	boardWidthPixels := float64((boardSize - 1) * replayLineSpacingPixels)
	boardLeftPixels := (ScreenWidth - boardWidthPixels) / 2
	DrawBoard(canvas, FullBoard(), boardLeftPixels, replayBoardTopPixels, replayLineSpacingPixels,
		frame.Diagram, Sides{Left: true, Right: true, Top: true, Bottom: true})

	rowPixels := float64(footerFirstRowPixels)
	canvas.Text(replayMarginPixels, rowPixels, movesLabel(frame), canvas.Face(Bold, footerTextPixels), Ink, AnchorLeftMiddle)
	if frame.Result != "" {
		rowPixels += 50
		canvas.Text(replayMarginPixels, rowPixels, frame.Result, canvas.Face(SemiBold, footerTextPixels), Ink, AnchorLeftMiddle)
	}

	notesFace := canvas.Face(Regular, notesTextPixels)
	rowPixels += 48
	notesMaxLines := int((notesLastRowMaxPixels-rowPixels)/notesLineHeightPixels) + 1
	notesLines := wrapItems(frame.Notes, " · ", notesFace, ScreenWidth-2*replayMarginPixels)
	notesLines = limitLines(notesLines, notesMaxLines, " · ", "…", notesFace, ScreenWidth-2*replayMarginPixels)
	for _, line := range notesLines {
		canvas.Text(replayMarginPixels, rowPixels, line, notesFace, Mid, AnchorLeftMiddle)
		rowPixels += notesLineHeightPixels
	}

	return canvas.Image()
}

func drawPlayerLine(canvas *Canvas, rowPixels float64, stone Stone, player PlayerLine) {
	stoneX := float64(replayMarginPixels + headerStoneRadiusPixels)
	if stone == Black {
		canvas.Circle(stoneX, rowPixels, headerStoneRadiusPixels, Ink)
	} else {
		canvas.OutlinedCircle(stoneX, rowPixels, headerStoneRadiusPixels, Paper, Ink, 2.5)
	}

	nameFace := canvas.Face(Bold, headerTextPixels)
	detailFace := canvas.Face(Regular, headerTextPixels)
	xPixels := stoneX + headerStoneRadiusPixels + 16
	canvas.Text(xPixels, rowPixels, player.Name, nameFace, Ink, AnchorLeftMiddle)
	xPixels += TextWidth(player.Name+" ", nameFace)

	captures := "captures"
	if player.Captures == 1 {
		captures = "capture"
	}
	details := fmt.Sprintf("· %d %s", player.Captures, captures)
	if player.Rank != "" {
		details = player.Rank + " " + details
	}
	canvas.Text(xPixels, rowPixels, details, detailFace, Mid, AnchorLeftMiddle)
}

func movesLabel(frame ReplayFrame) string {
	if frame.FirstMove == frame.LastMove {
		return fmt.Sprintf("Move %d of %d", frame.LastMove, frame.TotalMoves)
	}
	return fmt.Sprintf("Moves %d–%d of %d", frame.FirstMove, frame.LastMove, frame.TotalMoves)
}

// wrapItems joins items with separator into lines no wider than
// maxWidthPixels, never splitting an item.
func wrapItems(items []string, separator string, face font.Face, maxWidthPixels float64) []string {
	var lines []string
	var current []string
	for _, item := range items {
		candidate := strings.Join(append(current, item), separator)
		if len(current) > 0 && TextWidth(candidate, face) > maxWidthPixels {
			lines = append(lines, strings.Join(current, separator))
			current = nil
		}
		current = append(current, item)
	}
	if len(current) > 0 {
		lines = append(lines, strings.Join(current, separator))
	}
	return lines
}

// limitLines keeps at most maxLines lines and, when it drops some, ends the
// last kept line with ellipsis, removing whole items from its end until
// the ellipsis fits.
func limitLines(lines []string, maxLines int, separator, ellipsis string, face font.Face, maxWidthPixels float64) []string {
	if len(lines) <= maxLines {
		return lines
	}
	if maxLines <= 0 {
		return nil
	}
	kept := slices.Clone(lines[:maxLines])
	last := kept[maxLines-1]
	for TextWidth(last+separator+ellipsis, face) > maxWidthPixels {
		cut := strings.LastIndex(last, separator)
		if cut < 0 {
			break
		}
		last = last[:cut]
	}
	kept[maxLines-1] = last + separator + ellipsis
	return kept
}
