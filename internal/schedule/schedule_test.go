package schedule

import (
	"testing"
	"time"
)

func TestScreenAt(t *testing.T) {
	tz, err := time.LoadLocation("Asia/Ho_Chi_Minh")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		now  time.Time
		want string
	}{
		{"opening", time.Date(2026, 11, 28, 10, 0, 0, 0, tz), "replay_00.png"},
		{"end of first frame", time.Date(2026, 11, 28, 10, 9, 0, 0, tz), "replay_00.png"},
		{"second frame", time.Date(2026, 11, 28, 10, 10, 0, 0, tz), "replay_01.png"},
		{"last frame", time.Date(2026, 11, 28, 20, 50, 0, 0, tz), "replay_65.png"},
		{"last playing minute", time.Date(2026, 11, 28, 20, 59, 0, 0, tz), "replay_65.png"},
		{"solution start", time.Date(2026, 11, 28, 21, 0, 0, 0, tz), "solution.png"},
		{"late night", time.Date(2026, 11, 28, 23, 59, 0, 0, tz), "solution.png"},
		{"midnight", time.Date(2026, 11, 28, 0, 0, 0, 0, tz), "problem.png"},
		{"last problem minute", time.Date(2026, 11, 28, 9, 59, 0, 0, tz), "problem.png"},
		{"UTC input", time.Date(2026, 11, 28, 3, 0, 0, 0, time.UTC), "replay_00.png"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ScreenAt(tc.now, tz)
			if got != tc.want {
				t.Errorf("ScreenAt(%v) = %q, want %q", tc.now, got, tc.want)
			}
		})
	}
}
