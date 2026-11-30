package schedule

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"time"
)

// ReplayFrameCount is the number of replay frames from 10:00 to 20:50.
const ReplayFrameCount = 66

// contentSeed is mixed with the date in every daily pick, so a day can be
// rebuilt exactly. Changing it reshuffles all past and future days.
const contentSeed uint64 = 0x6b696e646c65676f

const (
	minChunkWeight = 0.3
	maxChunkWeight = 1.7
)

// preferredMinChunk keeps frames from crawling one move at a time; shorter
// games get the largest minimum they can afford.
const preferredMinChunk = 3

var ErrTooFewMoves = errors.New("too few moves for one per replay frame")

// ReplayChunks splits moveCount moves into ReplayFrameCount chunks for the
// given date: each chunk gets the minimum, and the moves left over are shared
// out by random weights. Only the date's year, month and day are used.
func ReplayChunks(moveCount int, date time.Time) ([]int, error) {
	if moveCount < ReplayFrameCount {
		return nil, fmt.Errorf("schedule: %d moves: %w", moveCount, ErrTooFewMoves)
	}

	random := rand.New(rand.NewPCG(contentSeed, dateSeed(date)))
	weights := make([]float64, ReplayFrameCount)
	for i := range weights {
		weights[i] = minChunkWeight + (maxChunkWeight-minChunkWeight)*random.Float64()
	}

	minChunk := min(preferredMinChunk, moveCount/ReplayFrameCount)
	chunks := largestRemainder(weights, moveCount-minChunk*ReplayFrameCount)
	for i := range chunks {
		chunks[i] += minChunk
	}

	maxChunk := 2 * ((moveCount + ReplayFrameCount - 1) / ReplayFrameCount)
	clampChunks(chunks, maxChunk)
	return chunks, nil
}

func dateSeed(date time.Time) uint64 {
	year, month, day := date.Date()
	return uint64(year*10000 + int(month)*100 + day)
}

// largestRemainder scales weights to sum to total and rounds them so the
// result still sums to total exactly.
func largestRemainder(weights []float64, total int) []int {
	weightSum := 0.0
	for _, weight := range weights {
		weightSum += weight
	}

	rounded := make([]int, len(weights))
	remainders := make([]float64, len(weights))
	assigned := 0
	for i, weight := range weights {
		scaled := weight * float64(total) / weightSum
		rounded[i] = int(scaled)
		remainders[i] = scaled - float64(rounded[i])
		assigned += rounded[i]
	}

	order := make([]int, len(weights))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		switch {
		case remainders[a] > remainders[b]:
			return -1
		case remainders[a] < remainders[b]:
			return 1
		}
		return 0
	})
	for _, i := range order[:total-assigned] {
		rounded[i]++
	}
	return rounded
}

// clampChunks moves single moves out of chunks above maxChunk, keeping the
// total. Each goes to the nearest chunk with room, preferring the smaller one
// and the left one on a tie.
func clampChunks(chunks []int, maxChunk int) {
	for i := range chunks {
		for chunks[i] > maxChunk {
			receiver := nearest(chunks, i,
				func(chunk int) bool { return chunk < maxChunk },
				func(left, right int) bool { return left <= right })
			chunks[i]--
			chunks[receiver]++
		}
	}
}

// nearest returns the index closest to i whose chunk is eligible, using
// preferLeft to choose between two eligible chunks at the same distance.
// The caller's total guarantees one exists.
func nearest(chunks []int, i int, eligible func(chunk int) bool, preferLeft func(left, right int) bool) int {
	for distance := 1; distance < len(chunks); distance++ {
		left, right := i-distance, i+distance
		leftOK := left >= 0 && eligible(chunks[left])
		rightOK := right < len(chunks) && eligible(chunks[right])
		switch {
		case leftOK && rightOK:
			if preferLeft(chunks[left], chunks[right]) {
				return left
			}
			return right
		case leftOK:
			return left
		case rightOK:
			return right
		}
	}
	panic("schedule: no chunk can absorb the move")
}
