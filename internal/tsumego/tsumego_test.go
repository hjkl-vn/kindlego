package tsumego

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDayIndex(t *testing.T) {
	saigon := time.FixedZone("ICT", 7*60*60)
	tests := []struct {
		name string
		date time.Time
		want int
	}{
		{"epoch", time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC), 0},
		{"next day", time.Date(1970, 1, 2, 12, 0, 0, 0, time.UTC), 1},
		{"wraps", time.Date(1970, 1, 11, 0, 0, 0, 0, time.UTC), 0},
		{"uses the local date, not UTC", time.Date(1970, 1, 3, 1, 0, 0, 0, saigon), 2},
	}

	for _, tt := range tests {
		if got := DayIndex(tt.date, 10); got != tt.want {
			t.Errorf("%s: DayIndex = %d; want %d", tt.name, got, tt.want)
		}
	}
}

func TestLoadManifestAndSchedule(t *testing.T) {
	dir := t.TempDir()
	manifestPath := filepath.Join(dir, "manifest.json")
	schedulePath := filepath.Join(dir, "schedule.json")
	os.WriteFile(manifestPath, []byte(`[{"id": "abc", "title": "Book · 1", "verified": true, "crop": [0, 5, 0, 7], "level": "advanced"}]`), 0o644)
	os.WriteFile(schedulePath, []byte(`{"seed": "x", "days": [{"problems": ["abc", "def"], "spacing": 69.3}]}`), 0o644)

	manifest, err := LoadManifest(manifestPath)
	if err != nil {
		t.Fatalf("LoadManifest: %v", err)
	}
	if entry := manifest["abc"]; entry.Title != "Book · 1" || entry.Crop != [4]int{0, 5, 0, 7} || !entry.Verified {
		t.Errorf("manifest[abc] = %+v", entry)
	}

	days, err := LoadSchedule(schedulePath)
	if err != nil {
		t.Fatalf("LoadSchedule: %v", err)
	}
	if len(days) != 1 || len(days[0].Problems) != 2 || days[0].LineSpacingPixels != 69.3 {
		t.Errorf("days = %+v", days)
	}

	os.WriteFile(schedulePath, []byte(`{"days": []}`), 0o644)
	if _, err := LoadSchedule(schedulePath); err == nil {
		t.Error("empty schedule: want error")
	}
}
