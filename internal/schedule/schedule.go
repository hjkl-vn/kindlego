package schedule

import (
	"fmt"
	"time"
)

func ScreenAt(now time.Time, loc *time.Location) string {
	local := now.In(loc)
	hour := local.Hour()

	if hour < 10 {
		return "problem.png"
	} else if hour >= 21 {
		return "solution.png"
	}

	minutesSinceTen := (hour-10)*60 + local.Minute()
	frame := minutesSinceTen / 10
	return fmt.Sprintf("replay_%02d.png", frame)
}
