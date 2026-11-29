package core

import (
	"math"
	"time"
)

// burstSeconds is the burst of a bucket, in seconds of its rate. It is
// never below one full batch, so every valid batch fits eventually.
const burstSeconds = 5

func computeBurst(rate float64) float64 {
	return max(rate*burstSeconds, MaxEvents)
}

func roundUpSeconds(wait time.Duration) int {
	return max(int(math.Ceil(wait.Seconds())), 1)
}
