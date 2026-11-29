package subscriptions

import "sync"

// Subscription receives the messages of its Broker until it unsubscribes or
// the Broker closes.
type Subscription[T any] struct {
	broker   *Broker[T]
	messages chan T
	once     sync.Once
}

// Messages is closed when the Broker closes, not on Unsubscribe.
func (s *Subscription[T]) Messages() <-chan T {
	return s.messages
}

// Unsubscribe stops the delivery of later messages. It is idempotent.
func (s *Subscription[T]) Unsubscribe() {
	s.once.Do(func() { s.broker.remove(s) })
}
