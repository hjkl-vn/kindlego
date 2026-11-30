package kifu

import (
	"reflect"
	"testing"
)

// Black C17 sits in White's mouth and D17 is surrounded by Black, so the
// players can take a ko at C17/D17 back and forth.
const koFightSGF = `(;SZ[19]AB[cc][db][ec][dd]AW[bc][cb][cd]` +
	`;W[dc];B[pd];W[pp];B[cc];W[pq];B[qq];W[dc];B[jj];W[kk];B[cc];W[];B[qd])`

func TestAnnotate(t *testing.T) {
	koFight, err := ParseSGF(koFightSGF)
	if err != nil {
		t.Fatalf("ParseSGF: %v", err)
	}

	tests := []struct {
		name        string
		from, to    int
		wantNumbers map[string]int
		wantNotes   []string
	}{
		{
			name:        "empty range",
			from:        3,
			to:          3,
			wantNumbers: map[string]int{},
		},
		{
			name:        "plain moves",
			from:        1,
			to:          3,
			wantNumbers: map[string]int{"pd": 2, "pp": 3},
		},
		{
			name:        "captured stone is noted by its point",
			from:        0,
			to:          4,
			wantNumbers: map[string]int{"pd": 2, "pp": 3, "cc": 4},
			wantNotes:   []string{"1 at D17"},
		},
		{
			name:        "replayed point shows its latest stone",
			from:        0,
			to:          7,
			wantNumbers: map[string]int{"pd": 2, "pp": 3, "pq": 5, "qq": 6, "dc": 7},
			wantNotes:   []string{"1 at 7", "4 at C17"},
		},
		{
			name:        "range starting mid-game keeps absolute numbers",
			from:        3,
			to:          7,
			wantNumbers: map[string]int{"pq": 5, "qq": 6, "dc": 7},
			wantNotes:   []string{"4 at C17"},
		},
		{
			name: "several plays at a captured point, then a pass",
			from: 0,
			to:   12,
			wantNumbers: map[string]int{
				"pd": 2, "pp": 3, "pq": 5, "qq": 6, "jj": 8, "kk": 9, "cc": 10, "qd": 12,
			},
			wantNotes: []string{"1, 7 at D17", "4 at 10", "11 pass"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := koFight.Annotate(tt.from, tt.to)
			if !reflect.DeepEqual(got.Numbers, tt.wantNumbers) {
				t.Errorf("Numbers = %v; want %v", got.Numbers, tt.wantNumbers)
			}
			if !reflect.DeepEqual(got.Notes, tt.wantNotes) {
				t.Errorf("Notes = %q; want %q", got.Notes, tt.wantNotes)
			}
		})
	}
}

func TestAnnotatePassesComeLast(t *testing.T) {
	game, err := ParseSGF(`(;SZ[19];B[pp];W[];B[aa];W[ba];B[qq];W[ab])`)
	if err != nil {
		t.Fatalf("ParseSGF: %v", err)
	}

	want := []string{"3 at A19", "2 pass"}
	if got := game.Annotate(0, 6).Notes; !reflect.DeepEqual(got, want) {
		t.Errorf("Notes = %q; want %q", got, want)
	}
}

func TestAnnotateOutOfRange(t *testing.T) {
	tests := []struct {
		name     string
		from, to int
	}{
		{"negative from", -1, 2},
		{"from after to", 3, 2},
		{"to past last move", 0, len(game.Moves) + 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Errorf("Annotate(%d, %d) did not panic", tt.from, tt.to)
				}
			}()
			game.Annotate(tt.from, tt.to)
		})
	}
}

func TestA19(t *testing.T) {
	tests := []struct {
		point string
		want  string
	}{
		{"aa", "A19"},
		{"ss", "T1"},
		{"ha", "H19"},
		{"ia", "J19"},
		{"dp", "D4"},
		{"pd", "Q16"},
	}

	for _, tt := range tests {
		if got := a19(tt.point); got != tt.want {
			t.Errorf("a19(%q) = %q; want %q", tt.point, got, tt.want)
		}
	}
}
