package kifu

import (
	"fmt"
	"strings"
)

// ResultText phrases the SGF result for the final frame, e.g.
// "Lee Sedol (White) wins by resignation".
func (g *Game) ResultText() string {
	result := strings.TrimSpace(g.Result)
	switch strings.ToLower(result) {
	case "":
		return ""
	case "0", "draw", "jigo":
		return "Draw"
	case "void", "?":
		return "No result"
	}

	winner, margin, found := strings.Cut(result, "+")
	var player Player
	var colour string
	switch {
	case found && strings.EqualFold(winner, "B"):
		player, colour = g.Black, "Black"
	case found && strings.EqualFold(winner, "W"):
		player, colour = g.White, "White"
	default:
		return result
	}

	who := colour
	if player.Name != "" {
		who = fmt.Sprintf("%s (%s)", player.Name, colour)
	}

	switch strings.ToUpper(margin) {
	case "":
		return who + " wins"
	case "R", "RESIGN":
		return who + " wins by resignation"
	case "T", "TIME":
		return who + " wins on time"
	case "F", "FORFEIT":
		return who + " wins by forfeit"
	}
	if margin == "1" {
		return who + " wins by 1 point"
	}
	return fmt.Sprintf("%s wins by %s points", who, margin)
}
