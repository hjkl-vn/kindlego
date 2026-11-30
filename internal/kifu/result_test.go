package kifu

import "testing"

func TestResultText(t *testing.T) {
	tests := []struct {
		result string
		want   string
	}{
		{"W+R", "Bob (White) wins by resignation"},
		{"B+Resign", "Alice (Black) wins by resignation"},
		{"B+13.5", "Alice (Black) wins by 13.5 points"},
		{"W+1", "Bob (White) wins by 1 point"},
		{"B+T", "Alice (Black) wins on time"},
		{"W+F", "Bob (White) wins by forfeit"},
		{"B+", "Alice (Black) wins"},
		{"0", "Draw"},
		{"Draw", "Draw"},
		{"Void", "No result"},
		{"", ""},
		{"something odd", "something odd"},
	}

	for _, tt := range tests {
		game := Game{Black: Player{Name: "Alice"}, White: Player{Name: "Bob"}, Result: tt.result}
		if got := game.ResultText(); got != tt.want {
			t.Errorf("ResultText(%q) = %q; want %q", tt.result, got, tt.want)
		}
	}

	unnamed := Game{Result: "B+R"}
	if got, want := unnamed.ResultText(), "Black wins by resignation"; got != want {
		t.Errorf("ResultText without names = %q; want %q", got, want)
	}
}
