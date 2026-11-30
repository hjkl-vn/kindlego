package render

import (
	"reflect"
	"testing"
)

func TestWrapItems(t *testing.T) {
	face := NewCanvas().Face(Regular, notesTextPixels)
	items := []string{"160, 166 at 171", "158 at E4", "175 pass"}

	if got := wrapItems(items, " · ", face, 2000); !reflect.DeepEqual(got, []string{"160, 166 at 171 · 158 at E4 · 175 pass"}) {
		t.Errorf("wide wrap = %q", got)
	}

	narrowPixels := TextWidth("160, 166 at 171", face) + 1
	if got := wrapItems(items, " · ", face, narrowPixels); len(got) != 3 {
		t.Errorf("narrow wrap = %q; want one item per line", got)
	}
	if got := wrapItems(nil, " · ", face, 100); got != nil {
		t.Errorf("no items = %q; want nil", got)
	}
}

func TestMovesLabel(t *testing.T) {
	if got := movesLabel(ReplayFrame{FirstMove: 76, LastMove: 79, TotalMoves: 180}); got != "Moves 76–79 of 180" {
		t.Errorf("range = %q", got)
	}
	if got := movesLabel(ReplayFrame{FirstMove: 12, LastMove: 12, TotalMoves: 180}); got != "Move 12 of 180" {
		t.Errorf("single = %q", got)
	}
}

func TestScreensRenderAtScreenSize(t *testing.T) {
	stones := map[Point]Stone{{Row: 0, Col: 0}: Black, {Row: 0, Col: 1}: White}
	problem := Problem{Region: Region{0, 5, 0, 7}, Diagram: Diagram{Stones: stones}, Caption: "Book · 1"}

	screens := map[string]func() (width, height int){
		"problem page": func() (int, int) {
			bounds := DrawProblemPage([]Problem{problem, problem}, 70).Bounds()
			return bounds.Dx(), bounds.Dy()
		},
		"single problem": func() (int, int) {
			bounds := DrawProblemPage([]Problem{problem}, 90).Bounds()
			return bounds.Dx(), bounds.Dy()
		},
		"replay frame": func() (int, int) {
			bounds := DrawReplayFrame(ReplayFrame{
				Black: PlayerLine{Name: "Alice"}, White: PlayerLine{Name: "Bob", Rank: "9p"},
				Diagram: Diagram{Stones: stones}, FirstMove: 1, LastMove: 2, TotalMoves: 2,
				Notes: []string{"1 pass"}, Result: "Draw",
			}).Bounds()
			return bounds.Dx(), bounds.Dy()
		},
	}
	for name, draw := range screens {
		if width, height := draw(); width != ScreenWidth || height != ScreenHeight {
			t.Errorf("%s: %dx%d; want %dx%d", name, width, height, ScreenWidth, ScreenHeight)
		}
	}
}
