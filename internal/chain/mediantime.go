package chain

import "sort"

// MedianTimeSpan is how many previous blocks form the median time.
const MedianTimeSpan = 11

// medianTime returns the median time of the last MedianTimeSpan blocks
// (fewer if the chain is shorter). A block must have a time strictly
// greater than this value, so a few manipulated timestamps cannot drag
// the clock of the chain backwards.
func medianTime(blocks []Block) int64 {
	n := len(blocks)
	if n == 0 {
		return 0
	}
	start := 0
	if n > MedianTimeSpan {
		start = n - MedianTimeSpan
	}
	times := make([]int64, 0, n-start)
	for _, b := range blocks[start:] {
		times = append(times, b.Time)
	}
	sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })
	return times[len(times)/2]
}
