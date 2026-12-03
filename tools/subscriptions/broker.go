package subscriptions

import "sync"

type Publisher[T any] interface {
	Publish(message T)
}

type Broker[T any] struct {
	buffer        int
	overflow      T
	mu            sync.Mutex
	subscriptions map[*Subscription[T]]struct{}
	closed        bool
}

// NewBroker returns a Broker whose subscriptions hold up to buffer unread
// messages each. A subscription that leaves buffer messages unread gets
// overflow after them, then misses every message until it has read
// overflow, so it knows that it missed some.
func NewBroker[T any](buffer int, overflow T) *Broker[T] {
	return &Broker[T]{buffer: buffer + 1, overflow: overflow, subscriptions: map[*Subscription[T]]struct{}{}}
}

// Subscribe on a closed Broker returns a Subscription already closed.
func (b *Broker[T]) Subscribe() *Subscription[T] {
	s := &Subscription[T]{broker: b, messages: make(chan T, b.buffer)}

	b.mu.Lock()
	defer b.mu.Unlock()

	if b.closed {
		close(s.messages)
	} else {
		b.subscriptions[s] = struct{}{}
	}
	return s
}

func (b *Broker[T]) Publish(message T) {
	b.mu.Lock()
	defer b.mu.Unlock()

	for s := range b.subscriptions {
		s.offer(message, b.overflow)
	}
}

func (b *Broker[T]) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.closed {
		return
	}
	b.closed = true
	for s := range b.subscriptions {
		close(s.messages)
	}
	clear(b.subscriptions)
}

func (b *Broker[T]) remove(s *Subscription[T]) {
	b.mu.Lock()
	defer b.mu.Unlock()

	delete(b.subscriptions, s)
}
