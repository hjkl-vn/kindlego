package render

import (
	"image"
	"strconv"
)

type Problem struct {
	Region  Region
	Diagram Diagram
	Caption string
}

const (
	captionHeightPixels      = 100
	captionTextPixels        = 30
	captionMinTextPixels     = 22
	captionBadgeRadiusPixels = 20
	// Each board needs this many line spacings beyond its rows for overhang
	// and coordinates; the tsumego schedule's spacing assumes the same.
	boardExtraSpacings = 1.5
)

// DrawProblemPage stacks problems top to bottom at one common line spacing.
// Each panel's height follows its problem's rows and the spare height is
// shared equally between panels.
func DrawProblemPage(problems []Problem, lineSpacingPixels float64) *image.Gray {
	canvas := NewCanvas()

	usedPixels := 0.0
	for _, problem := range problems {
		usedPixels += problemBoardHeight(problem, lineSpacingPixels) + captionHeightPixels
	}
	panelPaddingPixels := (ScreenHeight - usedPixels) / float64(len(problems)) / 2

	panelTopPixels := 0.0
	for i, problem := range problems {
		boardTopPixels := panelTopPixels + panelPaddingPixels
		drawProblem(canvas, i+1, problem, boardTopPixels, lineSpacingPixels)
		panelTopPixels = boardTopPixels + problemBoardHeight(problem, lineSpacingPixels) + captionHeightPixels + panelPaddingPixels
	}

	return canvas.Image()
}

func problemBoardHeight(problem Problem, lineSpacingPixels float64) float64 {
	return (float64(problem.Region.Rows()) + boardExtraSpacings) * lineSpacingPixels
}

func drawProblem(canvas *Canvas, number int, problem Problem, blockTopPixels, lineSpacingPixels float64) {
	region := problem.Region
	overhangPixels := lineSpacingPixels * 0.5
	beyond := func(atEdge bool) float64 {
		if atEdge {
			return 0
		}
		return overhangPixels
	}

	leftLabelSpacePixels := lineSpacingPixels * 1.1
	gridWidthPixels := float64(region.Columns()-1) * lineSpacingPixels
	groupWidthPixels := leftLabelSpacePixels + beyond(region.MinCol == 0) + gridWidthPixels + beyond(region.MaxCol == boardSize-1)
	groupLeftPixels := (ScreenWidth - groupWidthPixels) / 2
	gridLeftPixels := groupLeftPixels + leftLabelSpacePixels + beyond(region.MinCol == 0)
	gridTopPixels := blockTopPixels + lineSpacingPixels*0.75

	DrawBoard(canvas, region, gridLeftPixels, gridTopPixels, lineSpacingPixels, problem.Diagram, Sides{Left: true, Bottom: true})

	captionCentrePixels := blockTopPixels + problemBoardHeight(problem, lineSpacingPixels) + captionHeightPixels/2
	drawCaption(canvas, number, problem.Caption, groupLeftPixels, captionCentrePixels)
}

func drawCaption(canvas *Canvas, number int, caption string, leftPixels, centrePixels float64) {
	badgeX := leftPixels + captionBadgeRadiusPixels
	canvas.Circle(badgeX, centrePixels, captionBadgeRadiusPixels, Ink)
	canvas.Text(badgeX, centrePixels, strconv.Itoa(number), canvas.Face(SemiBold, captionTextPixels*0.85), Paper, AnchorMiddle)

	textLeftPixels := badgeX + captionBadgeRadiusPixels + 16
	availablePixels := ScreenWidth - replayMarginPixels - textLeftPixels
	sizePixels := float64(captionTextPixels)
	face := canvas.Face(Regular, sizePixels)
	for sizePixels > captionMinTextPixels && TextWidth(caption, face) > availablePixels {
		sizePixels--
		face = canvas.Face(Regular, sizePixels)
	}
	canvas.Text(textLeftPixels, centrePixels, caption, face, Ink, AnchorLeftMiddle)
}
