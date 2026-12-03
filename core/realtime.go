package core

import (
	"sync"
	"time"

	"github.com/joansgarcia/trace/tools/subscriptions"
)

const (
	// signalBuffer is the number of Signals a subscriber may leave unread
	// before it gets SignalResync.
	signalBuffer   = 64
	coalesceWindow = time.Second
)

const (
	SignalReady     SignalKind = "ready"
	SignalResync    SignalKind = "resync"
	SignalCreated   SignalKind = "issue.created"
	SignalUpdated   SignalKind = "issue.updated"
	SignalRegressed SignalKind = "issue.regressed"
)

var signalKinds = map[ChangeKind]SignalKind{
	IssueCreated:   SignalCreated,
	IssueUpdated:   SignalUpdated,
	IssueRegressed: SignalRegressed,
}

type SignalKind string

type Signal struct {
	Kind  SignalKind
	Issue Issue
}

// Hub turns the changes of Issues into the Signals of the Realtime stream.
// A creation or a Regression is signaled at once; the updates of an Issue
// are gathered for coalesceWindow into one Signal with its latest state. An
// ignored Issue is never signaled.
type Hub struct {
	broker  *subscriptions.Broker[Signal]
	mu      sync.Mutex
	pending map[string]Issue
	closed  bool
}

func NewHub() *Hub {
	return &Hub{
		broker:  subscriptions.NewBroker(signalBuffer, Signal{Kind: SignalResync}),
		pending: map[string]Issue{},
	}
}

// A slow subscriber never slows the processing of Events: Publish never
// blocks.
func (h *Hub) Publish(change Change) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.closed {
		return
	}
	id := change.Issue.ID
	if change.Kind != IssueUpdated || change.Issue.Status == StatusIgnored {
		// The change is later than the pending update, which it replaces
		// or, for an ignored Issue, cancels.
		delete(h.pending, id)
		if change.Issue.Status != StatusIgnored {
			h.broker.Publish(Signal{Kind: signalKinds[change.Kind], Issue: change.Issue})
		}
		return
	}
	if _, waiting := h.pending[id]; !waiting {
		time.AfterFunc(coalesceWindow, func() { h.flush(id) })
	}
	h.pending[id] = change.Issue
}

// Subscribe returns a subscription to every Signal from now on. Its
// channel closes when the Hub closes.
func (h *Hub) Subscribe() *subscriptions.Subscription[Signal] {
	return h.broker.Subscribe()
}

func (h *Hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.closed = true
	clear(h.pending)
	h.broker.Close()
}

func (h *Hub) flush(id string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	issue, waiting := h.pending[id]
	if !waiting {
		return
	}
	delete(h.pending, id)
	h.broker.Publish(Signal{Kind: SignalUpdated, Issue: issue})
}
