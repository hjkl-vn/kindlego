package tsumego

import (
	"errors"
	"reflect"
	"testing"

	"github.com/rooklift/sgf"
)

func TestBookSolution(t *testing.T) {
	tests := []struct {
		name        string
		sgfText     string
		wantNumbers map[string]int
		wantNotes   []string
	}{
		{
			name:        "single move",
			sgfText:     `(;SZ[19]AB[ar]AW[br];B[bs]C[Correct])`,
			wantNumbers: map[string]int{"bs": 1},
		},
		{
			name: "first correct line in tree order",
			sgfText: `(;SZ[19](;B[aa];W[bb]C[Wrong])` +
				`(;B[cc];W[dd](;B[ee]C[Correct.])(;B[ff]C[Correct])))`,
			wantNumbers: map[string]int{"cc": 1, "dd": 2, "ee": 3},
		},
		{
			name:        "comments that merely mention correct are skipped",
			sgfText:     `(;SZ[19](;B[aa]C[Also correct, but slow])(;B[cc]C[Correct]))`,
			wantNumbers: map[string]int{"cc": 1},
		},
		{
			name: "captured sacrifice keeps its number, replay is noted",
			sgfText: `(;SZ[19]AB[ac][bb]AW[ba]` +
				`;B[aa];W[ab];B[cc];W[dd];B[aa]C[Correct])`,
			wantNumbers: map[string]int{"aa": 1, "ab": 2, "cc": 3, "dd": 4},
			wantNotes:   []string{"5 at 1"},
		},
		{
			name:        "pass",
			sgfText:     `(;SZ[19];B[cc];W[];B[dd]C[Correct])`,
			wantNumbers: map[string]int{"cc": 1, "dd": 3},
			wantNotes:   []string{"2 pass"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			solution, err := BookSolution(tt.sgfText)
			if err != nil {
				t.Fatalf("BookSolution: %v", err)
			}
			if !reflect.DeepEqual(solution.Numbers, tt.wantNumbers) {
				t.Errorf("Numbers = %v; want %v", solution.Numbers, tt.wantNumbers)
			}
			if !reflect.DeepEqual(solution.Notes, tt.wantNotes) {
				t.Errorf("Notes = %q; want %q", solution.Notes, tt.wantNotes)
			}
		})
	}
}

func TestBookSolutionStones(t *testing.T) {
	solution, err := BookSolution(`(;SZ[19]AB[ac][bb]AW[ba];B[aa];W[ab];B[cc];W[dd];B[aa]C[Correct])`)
	if err != nil {
		t.Fatalf("BookSolution: %v", err)
	}

	want := map[string]sgf.Colour{
		"ac": sgf.BLACK, "bb": sgf.BLACK, "ba": sgf.WHITE,
		"aa": sgf.BLACK, "ab": sgf.WHITE, "cc": sgf.BLACK, "dd": sgf.WHITE,
	}
	if !reflect.DeepEqual(solution.Stones, want) {
		t.Errorf("Stones = %v; want %v", solution.Stones, want)
	}
}

func TestBookSolutionWithoutCorrectLine(t *testing.T) {
	_, err := BookSolution(`(;SZ[19];B[aa]C[Wrong])`)
	if !errors.Is(err, ErrNoSolution) {
		t.Errorf("err = %v; want %v", err, ErrNoSolution)
	}
}
