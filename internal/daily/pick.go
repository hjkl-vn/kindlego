package daily

import "time"

// daysSinceEpoch counts calendar days from 1970-01-01 to date's own
// calendar date.
func daysSinceEpoch(date time.Time) int {
	year, month, day := date.Date()
	return int(time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Unix() / 86400)
}

// weekdaysBefore counts Monday-to-Friday days from 1970-01-01 up to, not
// including, date. Consecutive weekdays get consecutive counts, so the
// weekday game schedule never skips a game.
func weekdaysBefore(date time.Time) int {
	const epochWeekday = time.Thursday
	days := daysSinceEpoch(date)
	weekdays := days / 7 * 5
	for offset := range days % 7 {
		weekday := (epochWeekday + time.Weekday(offset)) % 7
		if weekday != time.Saturday && weekday != time.Sunday {
			weekdays++
		}
	}
	return weekdays
}

func isWeekend(date time.Time) bool {
	weekday := date.Weekday()
	return weekday == time.Saturday || weekday == time.Sunday
}

// proGameOrder lists schedule indices to try for date, best first: the
// scheduled game, then the following ones in case a pick fails to load.
// Weekends count from the other end of the list so they never repeat the
// week's games.
func proGameOrder(date time.Time, gameCount int) []int {
	start := weekdaysBefore(date) % gameCount
	order := make([]int, gameCount)
	for attempt := range order {
		index := (start + attempt) % gameCount
		if isWeekend(date) {
			index = gameCount - 1 - index
		}
		order[attempt] = index
	}
	return order
}
