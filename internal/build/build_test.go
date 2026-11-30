package build

import (
	"reflect"
	"testing"

	"hjkl.vn/kindlego/internal/kifu"
	"hjkl.vn/kindlego/internal/render"
	"hjkl.vn/kindlego/internal/tsumego"
)

func TestPointFromSGF(t *testing.T) {
	tests := []struct {
		point string
		want  render.Point
	}{
		{"aa", render.Point{Row: 18, Col: 0}},
		{"as", render.Point{Row: 0, Col: 0}},
		{"pd", render.Point{Row: 15, Col: 15}},
	}

	for _, tt := range tests {
		if got := pointFromSGF(tt.point); got != tt.want {
			t.Errorf("pointFromSGF(%q) = %+v; want %+v", tt.point, got, tt.want)
		}
	}
}

func TestReplayFrame(t *testing.T) {
	game, err := kifu.ParseSGF(`(;SZ[19]PB[Alice]BR[3d]PW[Bob]KM[6.5]DT[2026-11-30]RE[B+R]` +
		`;B[pp];W[aa];B[ba];W[dd];B[ab];W[];B[qq])`)
	if err != nil {
		t.Fatalf("ParseSGF: %v", err)
	}
	chunks := []int{2, 3, 2}

	middle, err := ReplayFrame(game, chunks, 1)
	if err != nil {
		t.Fatalf("ReplayFrame: %v", err)
	}
	if middle.FirstMove != 3 || middle.LastMove != 5 || middle.TotalMoves != 7 {
		t.Errorf("moves %d-%d of %d; want 3-5 of 7", middle.FirstMove, middle.LastMove, middle.TotalMoves)
	}
	if middle.Black.Captures != 1 || middle.White.Captures != 0 {
		t.Errorf("captures B=%d W=%d; want 1, 0", middle.Black.Captures, middle.White.Captures)
	}
	wantNumbers := map[render.Point]int{{Row: 18, Col: 1}: 3, {Row: 15, Col: 3}: 4, {Row: 17, Col: 0}: 5}
	if !reflect.DeepEqual(middle.Diagram.Numbers, wantNumbers) {
		t.Errorf("Numbers = %v; want %v", middle.Diagram.Numbers, wantNumbers)
	}
	if _, ok := middle.Diagram.Stones[render.Point{Row: 18, Col: 0}]; ok {
		t.Error("captured stone at A19 still drawn")
	}
	if middle.Result != "" {
		t.Errorf("Result on a middle frame = %q", middle.Result)
	}

	final, err := ReplayFrame(game, chunks, 2)
	if err != nil {
		t.Fatalf("ReplayFrame: %v", err)
	}
	if want := "Alice (Black) wins by resignation"; final.Result != want {
		t.Errorf("final Result = %q; want %q", final.Result, want)
	}
	if want := []string{"6 pass"}; !reflect.DeepEqual(final.Notes, want) {
		t.Errorf("final Notes = %q; want %q", final.Notes, want)
	}

	if _, err := ReplayFrame(game, chunks, 3); err == nil {
		t.Error("frame past the last chunk: want error")
	}
	if _, err := ReplayFrame(game, []int{4, 4}, 1); err == nil {
		t.Error("chunks longer than the game: want error")
	}
}

func TestProblem(t *testing.T) {
	entry := tsumego.Entry{ID: "abc", Title: "Book · 12", Crop: [4]int{0, 5, 0, 7}}
	problem, err := Problem(entry, `(;SZ[19]PL[B]AB[as][bs]AW[cs];B[ar]C[Correct])`)
	if err != nil {
		t.Fatalf("Problem: %v", err)
	}

	wantRegion := render.Region{MinRow: 0, MaxRow: 5, MinCol: 0, MaxCol: 7}
	if problem.Region != wantRegion {
		t.Errorf("Region = %+v; want %+v", problem.Region, wantRegion)
	}
	wantStones := map[render.Point]render.Stone{
		{Row: 0, Col: 0}: render.Black, {Row: 0, Col: 1}: render.Black, {Row: 0, Col: 2}: render.White,
	}
	if !reflect.DeepEqual(problem.Diagram.Stones, wantStones) {
		t.Errorf("Stones = %v; want %v (solution moves must not be applied)", problem.Diagram.Stones, wantStones)
	}
	if problem.Caption != "Book · 12" {
		t.Errorf("Caption = %q", problem.Caption)
	}
}

func TestSolution(t *testing.T) {
	entry := tsumego.Entry{ID: "abc", Title: "Book · 12", Crop: [4]int{14, 18, 0, 5}}
	panel, err := Solution(entry, `(;SZ[19]AB[ac][bb]AW[ba];B[aa];W[ab];B[cc];W[dd];B[aa]C[Correct])`)
	if err != nil {
		t.Fatalf("Solution: %v", err)
	}

	if want := "Solution · 5 at 1"; panel.Caption != want {
		t.Errorf("Caption = %q; want %q", panel.Caption, want)
	}
	if want := (render.Region{MinRow: 14, MaxRow: 18, MinCol: 0, MaxCol: 5}); panel.Region != want {
		t.Errorf("Region = %+v; want %+v", panel.Region, want)
	}
	sacrifice := render.Point{Row: 18, Col: 0}
	if panel.Diagram.Stones[sacrifice] != render.Black || panel.Diagram.Numbers[sacrifice] != 1 {
		t.Errorf("A19 = %v numbered %d; want the black sacrifice numbered 1",
			panel.Diagram.Stones[sacrifice], panel.Diagram.Numbers[sacrifice])
	}

	if _, err := Solution(entry, `(;SZ[19];B[aa]C[Wrong])`); err == nil {
		t.Error("no correct line: want error")
	}
}
