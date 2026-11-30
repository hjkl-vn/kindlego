package render

import (
	"image"
	"testing"
)

func TestQuantise(t *testing.T) {
	tests := []struct {
		value, want uint8
	}{
		{0, 0}, {8, 0}, {9, 17}, {100, 102}, {246, 238}, {247, 255}, {255, 255},
	}

	for _, tt := range tests {
		if got := quantise(tt.value); got != tt.want {
			t.Errorf("quantise(%d) = %d; want %d", tt.value, got, tt.want)
		}
	}
}

func TestPointString(t *testing.T) {
	tests := []struct {
		point Point
		want  string
	}{
		{Point{0, 0}, "A1"},
		{Point{18, 18}, "T19"},
		{Point{3, 8}, "J4"},
	}

	for _, tt := range tests {
		if got := tt.point.String(); got != tt.want {
			t.Errorf("%#v.String() = %q; want %q", tt.point, got, tt.want)
		}
	}
}

const (
	testLeftPixels        = 80
	testTopPixels         = 140
	testLineSpacingPixels = 50
)

// pixelAt returns the grey at the screen pixel nearest to a full-board
// intersection drawn with the test layout, offset by (dx, dy) pixels.
func pixelAt(screen *image.Gray, p Point, dxPixels, dyPixels int) uint8 {
	x := testLeftPixels + p.Col*testLineSpacingPixels + dxPixels
	y := testTopPixels + (boardSize-1-p.Row)*testLineSpacingPixels + dyPixels
	return screen.GrayAt(x, y).Y
}

func drawTestBoard(diagram Diagram, labelSides Sides) *image.Gray {
	canvas := NewCanvas()
	DrawBoard(canvas, FullBoard(), testLeftPixels, testTopPixels, testLineSpacingPixels, diagram, labelSides)
	return canvas.Image()
}

func TestCanvasImage(t *testing.T) {
	screen := drawTestBoard(Diagram{}, Sides{Left: true, Bottom: true})

	if got := screen.Bounds(); got != image.Rect(0, 0, ScreenWidth, ScreenHeight) {
		t.Fatalf("bounds = %v; want %dx%d", got, ScreenWidth, ScreenHeight)
	}
	levels := map[uint8]bool{}
	for _, value := range screen.Pix {
		levels[value] = true
	}
	for value := range levels {
		if value%17 != 0 {
			t.Errorf("grey %d is not one of the 16 levels", value)
		}
	}
	if len(levels) < 3 {
		t.Errorf("only %d grey levels used; anti-aliasing missing?", len(levels))
	}
}

func TestDrawBoardStones(t *testing.T) {
	blackNumbered, whiteNumbered := Point{15, 15}, Point{3, 3}
	plainWhite, empty := Point{3, 15}, Point{10, 5}
	screen := drawTestBoard(Diagram{
		Stones:  map[Point]Stone{blackNumbered: Black, whiteNumbered: White, plainWhite: White},
		Numbers: map[Point]int{blackNumbered: 7, whiteNumbered: 158},
	}, Sides{})

	stoneRimPixels := testLineSpacingPixels*47/100 - 2

	checks := []struct {
		name     string
		got      uint8
		wantDark bool
	}{
		{"star point D10", pixelAt(screen, Point{9, 3}, 0, 0), true},
		{"empty point between lines", pixelAt(screen, empty, testLineSpacingPixels/2, testLineSpacingPixels/2), false},
		{"black stone body", pixelAt(screen, blackNumbered, stoneRimPixels-4, 0), true},
		{"white stone body", pixelAt(screen, plainWhite, stoneRimPixels/2, stoneRimPixels/2), false},
		{"white stone rim", pixelAt(screen, plainWhite, stoneRimPixels, 0), true},
		{"white stone covers the grid line", pixelAt(screen, plainWhite, stoneRimPixels/2, 0), false},
	}
	for _, check := range checks {
		if isDark := check.got < 128; isDark != check.wantDark {
			t.Errorf("%s: grey %d; want dark=%v", check.name, check.got, check.wantDark)
		}
	}

	if !anyPixel(screen, blackNumbered, 10, func(grey uint8) bool { return grey > 200 }) {
		t.Error("no light number pixels on the black stone")
	}
	if !anyPixel(screen, whiteNumbered, 10, func(grey uint8) bool { return grey < 50 }) {
		t.Error("no dark number pixels on the white stone")
	}
}

func TestDrawBoardLabelSides(t *testing.T) {
	screen := drawTestBoard(Diagram{}, Sides{Left: true})

	labelOffsetPixels := testLineSpacingPixels * 3 / 4
	row10 := Point{9, 0}
	if !anyPixel(screen, row10, 8, func(grey uint8) bool { return grey < 200 }, -labelOffsetPixels, 0) {
		t.Error("no row label left of the board")
	}
	if anyPixel(screen, Point{9, 18}, 8, func(grey uint8) bool { return grey < 200 }, labelOffsetPixels, 0) {
		t.Error("row label drawn right of the board")
	}
}

// anyPixel reports whether match holds for any pixel within radiusPixels of
// the intersection, optionally shifted by an (dx, dy) offset in pixels.
func anyPixel(screen *image.Gray, p Point, radiusPixels int, match func(grey uint8) bool, offsetPixels ...int) bool {
	dxPixels, dyPixels := 0, 0
	if len(offsetPixels) == 2 {
		dxPixels, dyPixels = offsetPixels[0], offsetPixels[1]
	}
	for dy := -radiusPixels; dy <= radiusPixels; dy++ {
		for dx := -radiusPixels; dx <= radiusPixels; dx++ {
			if match(pixelAt(screen, p, dxPixels+dx, dyPixels+dy)) {
				return true
			}
		}
	}
	return false
}
