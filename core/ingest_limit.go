package core

import (
	"math"
	"time"
)

const burstSeconds = 5

func computeBurst(rate float64) float64 {
	return max(rate*burstSeconds, MaxEvents)
}

func roundUpSeconds(wait time.Duration) int {
	return max(int(math.Ceil(wait.Seconds())), 1)
}
