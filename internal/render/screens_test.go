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

func TestLimitLines(t *testing.T) {
	face := NewCanvas().Face(Regular, notesTextPixels)
	lines := []string{"1 at A1 · 2 at B2", "3 at C3", "4 at D4"}

	if got := limitLines(lines, 3, " · ", "…", face, 2000); !reflect.DeepEqual(got, lines) {
		t.Errorf("lines that fit = %q; want unchanged", got)
	}
	if got, want := limitLines(lines, 2, " · ", "…", face, 2000), []string{"1 at A1 · 2 at B2", "3 at C3 · …"}; !reflect.DeepEqual(got, want) {
		t.Errorf("one line over = %q; want %q", got, want)
	}

	tightPixels := TextWidth("1 at A1 · …", face) + 1
	if got, want := limitLines(lines, 1, " · ", "…", face, tightPixels), []string{"1 at A1 · …"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ellipsis too wide = %q; want last item dropped: %q", got, want)
	}
}

func TestReplayNotesStayOnScreen(t *testing.T) {
	notes := make([]string, 60)
	for index := range notes {
		notes[index] = "123, 125 at Q16"
	}
	frame := ReplayFrame{FirstMove: 1, LastMove: 12, TotalMoves: 350, Result: "B+R", Notes: notes}
	image := DrawReplayFrame(frame)

	const bottomRows = 8
	for y := ScreenHeight - bottomRows; y < ScreenHeight; y++ {
		for x := range ScreenWidth {
			if image.GrayAt(x, y).Y != Paper {
				t.Fatalf("pixel (%d, %d) inked; notes run off the bottom of the screen", x, y)
			}
		}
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
