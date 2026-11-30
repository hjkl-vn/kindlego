package render

import (
	"fmt"
	"strconv"
)

const boardSize = 19

const columnLetters = "ABCDEFGHJKLMNOPQRST"

type Stone int

const (
	Black Stone = iota + 1
	White
)

// Point is a board intersection. Row 0 is the bottom row (row 1 in A19
// notation) and Col 0 is column A.
type Point struct {
	Row, Col int
}

func (p Point) String() string {
	return fmt.Sprintf("%c%d", columnLetters[p.Col], p.Row+1)
}

// Region is the part of the board that is drawn, inclusive on all sides.
type Region struct {
	MinRow, MaxRow, MinCol, MaxCol int
}

func FullBoard() Region {
	return Region{0, boardSize - 1, 0, boardSize - 1}
}

func (r Region) Rows() int    { return r.MaxRow - r.MinRow + 1 }
func (r Region) Columns() int { return r.MaxCol - r.MinCol + 1 }

func (r Region) Contains(p Point) bool {
	return r.MinRow <= p.Row && p.Row <= r.MaxRow && r.MinCol <= p.Col && p.Col <= r.MaxCol
}

type Diagram struct {
	Stones  map[Point]Stone
	Numbers map[Point]int
}

type Sides struct {
	Left, Right, Top, Bottom bool
}

// DrawBoard draws region with its top-left intersection at (leftPixels,
// topPixels). Lines on sides that are not the board edge run half a spacing
// further so a crop reads as part of a larger board.
func DrawBoard(canvas *Canvas, region Region, leftPixels, topPixels, lineSpacingPixels float64, diagram Diagram, labelSides Sides) {
	atLeftEdge := region.MinCol == 0
	atRightEdge := region.MaxCol == boardSize-1
	atTopEdge := region.MaxRow == boardSize-1
	atBottomEdge := region.MinRow == 0

	rightPixels := leftPixels + float64(region.Columns()-1)*lineSpacingPixels
	bottomPixels := topPixels + float64(region.Rows()-1)*lineSpacingPixels
	overhangPixels := lineSpacingPixels * 0.5
	thinLinePixels := max(2, lineSpacingPixels*0.04)
	edgeLinePixels := max(3.5, lineSpacingPixels*0.08)

	position := func(p Point) (xPixels, yPixels float64) {
		return leftPixels + float64(p.Col-region.MinCol)*lineSpacingPixels,
			topPixels + float64(region.MaxRow-p.Row)*lineSpacingPixels
	}
	beyond := func(atEdge bool) float64 {
		if atEdge {
			return 0
		}
		return overhangPixels
	}
	lineWidth := func(index int) float64 {
		if index == 0 || index == boardSize-1 {
			return edgeLinePixels
		}
		return thinLinePixels
	}

	for col := region.MinCol; col <= region.MaxCol; col++ {
		xPixels, _ := position(Point{0, col})
		canvas.Line(xPixels, topPixels-beyond(atTopEdge), xPixels, bottomPixels+beyond(atBottomEdge), lineWidth(col), Ink)
	}
	for row := region.MinRow; row <= region.MaxRow; row++ {
		_, yPixels := position(Point{row, 0})
		canvas.Line(leftPixels-beyond(atLeftEdge), yPixels, rightPixels+beyond(atRightEdge), yPixels, lineWidth(row), Ink)
	}

	for _, row := range []int{3, 9, 15} {
		for _, col := range []int{3, 9, 15} {
			if star := (Point{row, col}); region.Contains(star) {
				xPixels, yPixels := position(star)
				canvas.Circle(xPixels, yPixels, lineSpacingPixels*0.1, Ink)
			}
		}
	}

	labelFace := canvas.Face(Medium, max(19, lineSpacingPixels*0.36))
	labelOffsetPixels := lineSpacingPixels * 0.75
	topLabelY := topPixels - labelOffsetPixels - beyond(atTopEdge)
	bottomLabelY := bottomPixels + labelOffsetPixels + beyond(atBottomEdge)
	leftLabelX := leftPixels - labelOffsetPixels - beyond(atLeftEdge)
	rightLabelX := rightPixels + labelOffsetPixels + beyond(atRightEdge)
	for col := region.MinCol; col <= region.MaxCol; col++ {
		xPixels, _ := position(Point{0, col})
		letter := string(columnLetters[col])
		if labelSides.Top {
			canvas.Text(xPixels, topLabelY, letter, labelFace, Mid, AnchorMiddle)
		}
		if labelSides.Bottom {
			canvas.Text(xPixels, bottomLabelY, letter, labelFace, Mid, AnchorMiddle)
		}
	}
	for row := region.MinRow; row <= region.MaxRow; row++ {
		_, yPixels := position(Point{row, 0})
		rowNumber := strconv.Itoa(row + 1)
		if labelSides.Left {
			canvas.Text(leftLabelX, yPixels, rowNumber, labelFace, Mid, AnchorMiddle)
		}
		if labelSides.Right {
			canvas.Text(rightLabelX, yPixels, rowNumber, labelFace, Mid, AnchorMiddle)
		}
	}

	stoneRadiusPixels := lineSpacingPixels * 0.47
	whiteOutlinePixels := max(2.5, lineSpacingPixels*0.055)
	for point, stone := range diagram.Stones {
		if !region.Contains(point) {
			continue
		}
		xPixels, yPixels := position(point)
		if stone == Black {
			canvas.Circle(xPixels, yPixels, stoneRadiusPixels, Ink)
		} else {
			canvas.OutlinedCircle(xPixels, yPixels, stoneRadiusPixels, Paper, Ink, whiteOutlinePixels)
		}
	}

	for point, number := range diagram.Numbers {
		if !region.Contains(point) {
			continue
		}
		label := strconv.Itoa(number)
		sizeRatio := 0.5
		if len(label) >= 3 {
			sizeRatio = 0.4
		}
		numberGrey := Ink
		if diagram.Stones[point] == Black {
			numberGrey = Paper
		}
		xPixels, yPixels := position(point)
		canvas.Text(xPixels, yPixels, label, canvas.Face(SemiBold, lineSpacingPixels*sizeRatio), numberGrey, AnchorMiddle)
	}
}
