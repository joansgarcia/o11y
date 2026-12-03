package subscriptions_test

import (
	"slices"
	"testing"

	"github.com/joansgarcia/trace/tools/subscriptions"
)

const overflow = -1

func TestPublishReachesEverySubscription(t *testing.T) {
	b := subscriptions.NewBroker(1, overflow)
	first, second := b.Subscribe(), b.Subscribe()

	b.Publish(7)

	for _, s := range []*subscriptions.Subscription[int]{first, second} {
		if got, ok := receive(s); !ok || got != 7 {
			t.Errorf("message = %d, %t, want 7, true", got, ok)
		}
	}
}

func TestSlowSubscriptionGetsOverflowWithoutBlockingAPublish(t *testing.T) {
	b := subscriptions.NewBroker(4, overflow)
	s := b.Subscribe()

	// Far more messages than a subscription buffers, none read.
	for i := range 1000 {
		b.Publish(i)
	}

	if got := drain(s); !slices.Equal(got, []int{0, 1, 2, 3, overflow}) {
		t.Errorf("messages = %v, want 0 to 3, then the overflow", got)
	}
}

func TestSubscriptionThatCaughtUpGetsMessagesAgain(t *testing.T) {
	b := subscriptions.NewBroker(1, overflow)
	s := b.Subscribe()
	for i := range 10 {
		b.Publish(i)
	}
	drain(s)

	b.Publish(7)

	if got, ok := receive(s); !ok || got != 7 {
		t.Errorf("message = %d, %t, want 7, true", got, ok)
	}
}

func TestUnsubscribedSubscriptionGetsNothing(t *testing.T) {
	b := subscriptions.NewBroker(1, overflow)
	s := b.Subscribe()
	s.Unsubscribe()
	s.Unsubscribe()

	b.Publish(7)

	if _, ok := receive(s); ok {
		t.Error("got a message after Unsubscribe")
	}
}

func TestCloseClosesEverySubscription(t *testing.T) {
	b := subscriptions.NewBroker(1, overflow)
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

func drain(s *subscriptions.Subscription[int]) []int {
	var messages []int
	for len(s.Messages()) > 0 {
		messages = append(messages, <-s.Messages())
	}
	return messages
}

func receive(s *subscriptions.Subscription[int]) (int, bool) {
	select {
	case m := <-s.Messages():
		return m, true
	default:
		return 0, false
	}
}
