package subscriptions

import "sync"

type Subscription[T any] struct {
	broker   *Broker[T]
	messages chan T
	once     sync.Once
	lagging  bool
}

// Messages is closed when the Broker closes, not on Unsubscribe.
func (s *Subscription[T]) Messages() <-chan T {
	return s.messages
}

func (s *Subscription[T]) Unsubscribe() {
	s.once.Do(func() { s.broker.remove(s) })
}

// offer runs under the mutex of the broker, the only sender, so the length
// of messages can only shrink between its check and a send, which therefore
// never blocks.
func (s *Subscription[T]) offer(message T, overflow T) {
	if s.lagging {
		if len(s.messages) > 0 {
			return
		}
		s.lagging = false
	}
	if len(s.messages) < cap(s.messages)-1 {
		s.messages <- message
		return
	}
	s.messages <- overflow
	s.lagging = true
}
