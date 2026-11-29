package subscriptions

import "sync"

type Subscription[T any] struct {
	broker   *Broker[T]
	messages chan T
	once     sync.Once
}

// Messages is closed when the Broker closes, not on Unsubscribe.
func (s *Subscription[T]) Messages() <-chan T {
	return s.messages
}

func (s *Subscription[T]) Unsubscribe() {
	s.once.Do(func() { s.broker.remove(s) })
}
