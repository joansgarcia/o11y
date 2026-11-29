package ratelimit_test

import (
	"testing"
	"time"

	"github.com/joansgarcia/trace/tools/ratelimit"
)

var start = time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)

func fixed(burst float64) func(float64) float64 {
	return func(float64) float64 { return burst }
}

func TestBucketStartsFull(t *testing.T) {
	l := ratelimit.New(fixed(10))

	if ok, _ := l.Take("a", 1, 10, start); !ok {
		t.Error("full bucket refused its burst")
	}
	if ok, wait := l.Take("a", 1, 1, start); ok || wait != time.Second {
		t.Errorf("empty bucket = %t, %s, want false, 1s", ok, wait)
	}
}

func TestRefusedTakeTakesNothing(t *testing.T) {
	l := ratelimit.New(fixed(10))

	if ok, _ := l.Take("a", 1, 11, start); ok {
		t.Fatal("took more than the burst")
	}
	if ok, _ := l.Take("a", 1, 10, start); !ok {
		t.Error("refused take consumed tokens")
	}
}

func TestBucketRefillsAtItsRate(t *testing.T) {
	l := ratelimit.New(fixed(10))
	l.Take("a", 2, 10, start)

	if ok, _ := l.Check("a", 2, 4, start.Add(2*time.Second)); !ok {
		t.Error("bucket did not refill 4 tokens in 2s at 2/s")
	}
	if ok, _ := l.Check("a", 2, 5, start.Add(2*time.Second)); ok {
		t.Error("bucket refilled more than its rate")
	}
}

func TestGiveReturnsTokensUpToTheBurst(t *testing.T) {
	l := ratelimit.New(fixed(10))
	l.Take("a", 1, 10, start)

	l.Give("a", 100)

	if ok, _ := l.Check("a", 1, 10, start); !ok {
		t.Error("given tokens did not come back")
	}
	if ok, _ := l.Check("a", 1, 11, start); ok {
		t.Error("Give went past the burst")
	}
}

func TestKeysHaveTheirOwnBucket(t *testing.T) {
	l := ratelimit.New(fixed(10))
	l.Take("a", 1, 10, start)

	if ok, _ := l.Take("b", 1, 10, start); !ok {
		t.Error("one key drained another")
	}
}
