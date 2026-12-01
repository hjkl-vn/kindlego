package daily

import (
	"reflect"
	"testing"
	"time"
)

func day(year int, month time.Month, dayOfMonth int) time.Time {
	return time.Date(year, month, dayOfMonth, 12, 0, 0, 0, time.UTC)
}

func TestWeekdaysBefore(t *testing.T) {
	tests := []struct {
		date time.Time
		want int
	}{
		{day(1970, 1, 1), 0}, // Thursday
		{day(1970, 1, 2), 1}, // Friday
		{day(1970, 1, 3), 2}, // Saturday
		{day(1970, 1, 4), 2}, // Sunday
		{day(1970, 1, 5), 2}, // Monday
		{day(1970, 1, 6), 3}, // Tuesday
		{day(1970, 1, 8), 5}, // next Thursday: one full week
		{day(1970, 1, 15), 10},
	}

	for _, tt := range tests {
		if got := weekdaysBefore(tt.date); got != tt.want {
			t.Errorf("weekdaysBefore(%s) = %d; want %d", tt.date.Format("Mon 2006-01-02"), got, tt.want)
		}
	}
}

func TestWeekdaysAreConsecutive(t *testing.T) {
	previous := weekdaysBefore(day(2026, 1, 1)) - 1
	for date := day(2026, 1, 1); date.Year() == 2026; date = date.AddDate(0, 0, 1) {
		if isWeekend(date) {
			continue
		}
		count := weekdaysBefore(date)
		if count != previous+1 {
			t.Fatalf("%s: count %d after %d", date.Format("Mon 2006-01-02"), count, previous)
		}
		previous = count
	}
}

func TestProGameOrder(t *testing.T) {
	monday := day(1970, 1, 5)
	if got, want := proGameOrder(monday, 5), []int{2, 3, 4, 0, 1}; !reflect.DeepEqual(got, want) {
		t.Errorf("Monday order = %v; want %v", got, want)
	}

	saturday := day(1970, 1, 3)
	if got, want := proGameOrder(saturday, 5), []int{4, 0, 1, 2, 3}; !reflect.DeepEqual(got, want) {
		t.Errorf("Saturday order = %v; want %v", got, want)
	}
	sunday := day(1970, 1, 4)
	if got, want := proGameOrder(sunday, 5)[0], 0; got != want {
		t.Errorf("Sunday game = %d; want %d", got, want)
	}

	friday := day(1970, 1, 2)
	if got := proGameOrder(friday, 5)[0]; got != 1 {
		t.Errorf("Friday game = %d; want 1", got)
	}
}

func TestWeekendGamesNeverRepeatTheWeek(t *testing.T) {
	const gameCount = 337
	monday := day(2026, 1, 5)
	for week := range 52 * 10 {
		weekStart := monday.AddDate(0, 0, 7*week)
		seen := map[int]string{}
		for offset := range 7 {
			date := weekStart.AddDate(0, 0, offset)
			game := proGameOrder(date, gameCount)[0]
			if previous, ok := seen[game]; ok {
				t.Fatalf("game %d shown on %s and %s", game, previous, date.Format("Mon 2006-01-02"))
			}
			seen[game] = date.Format("Mon 2006-01-02")
		}
	}
}
