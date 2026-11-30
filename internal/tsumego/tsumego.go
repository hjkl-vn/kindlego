// Package tsumego reads the prebuilt problem library: manifest.json,
// schedule.json and problems/<id>.sgf.
package tsumego

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/rooklift/sgf"
)

type Entry struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Verified bool   `json:"verified"`
	// Crop is [minRow, maxRow, minCol, maxCol], rows counted from the bottom.
	Crop [4]int `json:"crop"`
}

type Day struct {
	Problems          []string `json:"problems"`
	LineSpacingPixels float64  `json:"spacing"`
}

func LoadManifest(path string) (map[string]Entry, error) {
	var entries []Entry
	if err := readJSON(path, &entries); err != nil {
		return nil, err
	}
	byID := make(map[string]Entry, len(entries))
	for _, entry := range entries {
		byID[entry.ID] = entry
	}
	return byID, nil
}

func LoadSchedule(path string) ([]Day, error) {
	var schedule struct {
		Days []Day `json:"days"`
	}
	if err := readJSON(path, &schedule); err != nil {
		return nil, err
	}
	if len(schedule.Days) == 0 {
		return nil, fmt.Errorf("tsumego: %s: no days", path)
	}
	return schedule.Days, nil
}

// DayIndex follows schedule.json's rule: days since 1970-01-01 in the
// date's own location, modulo the number of days.
func DayIndex(date time.Time, dayCount int) int {
	year, month, day := date.Date()
	daysSinceEpoch := int(time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Unix() / 86400)
	return daysSinceEpoch % dayCount
}

// SetupBoard returns the board with the problem's AB/AW stones.
func SetupBoard(sgfText string) (*sgf.Board, error) {
	root, err := sgf.LoadSGF(sgfText)
	if err != nil {
		return nil, fmt.Errorf("tsumego: %w", err)
	}
	return root.Board(), nil
}

func readJSON(path string, target any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("tsumego: %w", err)
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("tsumego: %s: %w", path, err)
	}
	return nil
}
