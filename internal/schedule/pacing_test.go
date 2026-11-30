package schedule

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func date(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func TestReplayChunksInvariants(t *testing.T) {
	dates := []time.Time{date(2026, 1, 1), date(2026, 11, 30), date(2027, 6, 15), date(2030, 12, 31)}

	for moveCount := ReplayFrameCount; moveCount <= 500; moveCount++ {
		minChunk := min(3, moveCount/ReplayFrameCount)
		maxChunk := 2 * ((moveCount + ReplayFrameCount - 1) / ReplayFrameCount)
		for _, day := range dates {
			chunks, err := ReplayChunks(moveCount, day)
			if err != nil {
				t.Fatalf("ReplayChunks(%d, %s): %v", moveCount, day.Format(time.DateOnly), err)
			}
			if len(chunks) != ReplayFrameCount {
				t.Fatalf("ReplayChunks(%d, %s): %d chunks; want %d",
					moveCount, day.Format(time.DateOnly), len(chunks), ReplayFrameCount)
			}

			total := 0
			for i, chunk := range chunks {
				if chunk < minChunk || chunk > maxChunk {
					t.Errorf("ReplayChunks(%d, %s)[%d] = %d; want in [%d, %d]",
						moveCount, day.Format(time.DateOnly), i, chunk, minChunk, maxChunk)
				}
				total += chunk
			}
			if total != moveCount {
				t.Errorf("ReplayChunks(%d, %s) sums to %d", moveCount, day.Format(time.DateOnly), total)
			}
		}
	}
}

func TestReplayChunksDeterministic(t *testing.T) {
	first, _ := ReplayChunks(300, date(2026, 11, 30))
	again, _ := ReplayChunks(300, time.Date(2026, 11, 30, 23, 59, 0, 0, time.UTC))
	if !reflect.DeepEqual(first, again) {
		t.Errorf("same date gave different chunks:\n%v\n%v", first, again)
	}

	nextDay, _ := ReplayChunks(300, date(2026, 12, 1))
	if reflect.DeepEqual(first, nextDay) {
		t.Errorf("consecutive dates gave identical chunks: %v", first)
	}
}

func TestReplayChunksVaryInSize(t *testing.T) {
	chunks, _ := ReplayChunks(300, date(2026, 11, 30))
	smallest, largest := chunks[0], chunks[0]
	for _, chunk := range chunks {
		smallest = min(smallest, chunk)
		largest = max(largest, chunk)
	}
	if largest-smallest < 2 {
		t.Errorf("chunks barely vary (%d..%d): %v", smallest, largest, chunks)
	}
}

func TestReplayChunksWithoutSpareMoves(t *testing.T) {
	tests := []struct {
		moveCount int
		wantChunk int
	}{
		{66, 1},
		{132, 2},
		{198, 3},
	}

	for _, tt := range tests {
		chunks, _ := ReplayChunks(tt.moveCount, date(2026, 11, 30))
		for i, chunk := range chunks {
			if chunk != tt.wantChunk {
				t.Errorf("ReplayChunks(%d)[%d] = %d; want %d", tt.moveCount, i, chunk, tt.wantChunk)
			}
		}
	}
}

func TestReplayChunksTooShort(t *testing.T) {
	_, err := ReplayChunks(ReplayFrameCount-1, date(2026, 11, 30))
	if !errors.Is(err, ErrTooFewMoves) {
		t.Errorf("err = %v; want %v", err, ErrTooFewMoves)
	}
}

func TestClampChunks(t *testing.T) {
	tests := []struct {
		name     string
		chunks   []int
		maxChunk int
		want     []int
	}{
		{"already valid", []int{1, 2, 3}, 3, []int{1, 2, 3}},
		{"excess goes to the smaller neighbour, left on a tie", []int{0, 5, 1}, 3, []int{2, 3, 1}},
		{"excess skips full neighbours", []int{3, 6, 3, 0, 1}, 3, []int{3, 3, 3, 3, 1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := append([]int(nil), tt.chunks...)
			clampChunks(got, tt.maxChunk)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("clampChunks(%v, %d) = %v; want %v", tt.chunks, tt.maxChunk, got, tt.want)
			}
		})
	}
}

func TestLargestRemainder(t *testing.T) {
	tests := []struct {
		weights []float64
		total   int
		want    []int
	}{
		{[]float64{1, 1, 1}, 3, []int{1, 1, 1}},
		{[]float64{1, 1, 1}, 4, []int{2, 1, 1}},
		{[]float64{0.5, 1.5}, 10, []int{3, 7}},
		{[]float64{1, 2, 3}, 10, []int{2, 3, 5}},
	}

	for _, tt := range tests {
		if got := largestRemainder(tt.weights, tt.total); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("largestRemainder(%v, %d) = %v; want %v", tt.weights, tt.total, got, tt.want)
		}
	}
}
