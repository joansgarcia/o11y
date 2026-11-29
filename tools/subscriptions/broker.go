package subscriptions

import "sync"

// Publisher is the sending side of a Broker. It never learns who receives.
type Publisher[T any] interface {
	Publish(message T)
}

// Subscriber is the receiving side of a Broker. It never learns who sends.
type Subscriber[T any] interface {
	Subscribe() *Subscription[T]
}

// Broker fans out each published message to every open Subscription.
type Broker[T any] struct {
	buffer        int
	mu            sync.Mutex
	subscriptions map[*Subscription[T]]struct{}
	closed        bool
}

// NewBroker returns a Broker whose subscriptions hold up to buffer unread
// messages each.
func NewBroker[T any](buffer int) *Broker[T] {
	return &Broker[T]{buffer: buffer, subscriptions: map[*Subscription[T]]struct{}{}}
}

// Subscribe opens a Subscription to every message published after it. On a
// closed Broker, the Subscription comes already closed.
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

// Publish never blocks: a Subscription that already holds buffer unread
// messages misses this one.
func (b *Broker[T]) Publish(message T) {
	b.mu.Lock()
	defer b.mu.Unlock()

	for s := range b.subscriptions {
		select {
		case s.messages <- message:
		default:
		}
	}
}

// Close closes the channel of every open Subscription. It is idempotent.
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
