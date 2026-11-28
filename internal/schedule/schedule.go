package schedule

import (
	"fmt"
	"time"
)

func ScreenAt(now time.Time, loc *time.Location) string {
	local := now.In(loc)
	hh := local.Hour()
	mm := local.Minute()

	if hh >= 0 && hh <= 9 {
		return "problem.png"
	} else if hh >= 21 && hh <= 23 {
		return "solution.png"
	}

	// Minutes since 10am
	minutes := mm + (hh-10)*60
	frame := minutes / 10
	return fmt.Sprintf("replay_%02d.png", frame)
}
