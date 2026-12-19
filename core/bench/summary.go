package main

import (
	"slices"
	"time"
)

const rateTolerance = 0.95

type Target struct {
	Rate float64
	P99  time.Duration
}

type Summary struct {
	Accepted int
	Failed   int
	Rate     float64
	P50      time.Duration
	P99      time.Duration
	Max      time.Duration
	Pass     bool
}

func Summarize(latencies []time.Duration, failed int, elapsed time.Duration, target Target) Summary {
	s := Summary{Accepted: len(latencies), Failed: failed}
	if len(latencies) == 0 || elapsed <= 0 {
		return s
	}

	sorted := slices.Sorted(slices.Values(latencies))
	s.Rate = float64(len(sorted)) / elapsed.Seconds()
	s.P50 = rankPercentile(sorted, 50)
	s.P99 = rankPercentile(sorted, 99)
	s.Max = sorted[len(sorted)-1]
	s.Pass = failed == 0 && s.Rate >= target.Rate*rateTolerance && s.P99 < target.P99

	return s
}

func rankPercentile(sorted []time.Duration, p int) time.Duration {
	rank := (len(sorted)*p + 99) / 100
	return sorted[max(rank, 1)-1]
}
