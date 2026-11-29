package subscriptions_test

import (
	"testing"

	"github.com/joansgarcia/trace/tools/subscriptions"
)

func TestPublishReachesEverySubscription(t *testing.T) {
	b := subscriptions.NewBroker[int](1)
	first, second := b.Subscribe(), b.Subscribe()

	b.Publish(7)

	for _, s := range []*subscriptions.Subscription[int]{first, second} {
		if got, ok := receive(s); !ok || got != 7 {
			t.Errorf("message = %d, %t, want 7, true", got, ok)
		}
	}
}

func TestSlowSubscriptionNeverBlocksAPublish(t *testing.T) {
	b := subscriptions.NewBroker[int](4)
	s := b.Subscribe()

	// Far more messages than a subscription buffers, none read.
	for i := range 1000 {
		b.Publish(i)
	}

	if got := len(s.Messages()); got != 4 {
		t.Errorf("unread = %d, want 4", got)
	}
}

func TestUnsubscribedSubscriptionGetsNothing(t *testing.T) {
	b := subscriptions.NewBroker[int](1)
	s := b.Subscribe()
	s.Unsubscribe()
	s.Unsubscribe()

	b.Publish(7)

	if _, ok := receive(s); ok {
		t.Error("got a message after Unsubscribe")
	}
}

func TestCloseClosesEverySubscription(t *testing.T) {
	b := subscriptions.NewBroker[int](1)
	s := b.Subscribe()

	b.Close()
	b.Close()

	if _, open := <-s.Messages(); open {
		t.Error("channel open after Close")
	}
	if _, open := <-b.Subscribe().Messages(); open {
		t.Error("subscription to a closed broker is open")
	}
}

func receive(s *subscriptions.Subscription[int]) (int, bool) {
	select {
	case m := <-s.Messages():
		return m, true
	default:
		return 0, false
	}
}
