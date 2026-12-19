package engine

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"
)

const (
	commitDelay     = 5 * time.Millisecond
	commitSize      = 200
	fetchSize       = 100
	defaultWorkers  = 4
	retryDelay      = 100 * time.Millisecond
	maxRetryDelay   = 30 * time.Second
	requestBuffer   = 64
	admitWait       = 25 * time.Millisecond
	defaultCapacity = 5000
)

var (
	ErrOverloaded = errors.New("queue is overloaded")
	ErrFull       = errors.New("queue is full")
	ErrStopped    = errors.New("queue is shutting down")

	errWriterStopped = errors.New("queue writer is not running")
)

type QueueConfig struct {
	DB       *DB
	Process  func(ctx context.Context, event []byte) error
	Workers  int
	Capacity int
	Logger   *slog.Logger
}

type Queue struct {
	config   QueueConfig
	logger   *slog.Logger
	requests chan *request
	jobs     chan job
	wake     chan struct{}
	pending  atomic.Int64
	waiting  atomic.Int64
	alive    atomic.Bool

	mu         sync.RWMutex
	closed     bool
	stop       chan struct{}
	ctx        context.Context
	cancel     context.CancelFunc
	closeOnce  sync.Once
	writerDone chan struct{}
	workers    sync.WaitGroup
}

type request struct {
	events [][]byte
	done   chan error
}

type job struct {
	id      int64
	payload []byte
}

func NewQueue(config QueueConfig) (*Queue, error) {
	if config.Workers == 0 {
		config.Workers = defaultWorkers
	}
	if config.Capacity == 0 {
		config.Capacity = defaultCapacity
	}
	logger := config.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}

	ctx, cancel := context.WithCancel(context.Background())
	q := &Queue{
		config:     config,
		logger:     logger,
		requests:   make(chan *request, requestBuffer),
		jobs:       make(chan job),
		wake:       make(chan struct{}, 1),
		stop:       make(chan struct{}),
		ctx:        ctx,
		cancel:     cancel,
		writerDone: make(chan struct{}),
	}

	var pending int64
	if err := config.DB.Read.QueryRow("SELECT count(*) FROM queue").Scan(&pending); err != nil {
		cancel()
		return nil, fmt.Errorf("count queued Events: %w", err)
	}
	q.pending.Store(pending)

	q.alive.Store(true)
	go q.write()
	if config.Process == nil {
		close(q.jobs)
		return q, nil
	}
	go q.dispatch()
	for range config.Workers {
		q.workers.Add(1)
		go q.work()
	}

	return q, nil
}

func (q *Queue) Enqueue(ctx context.Context, events [][]byte) error {
	if len(events) == 0 {
		return nil
	}

	size := int64(len(events))
	if q.waiting.Add(size) > int64(q.config.Capacity) {
		q.waiting.Add(-size)
		return ErrOverloaded
	}

	r := &request{events: events, done: make(chan error, 1)}
	if err := q.send(ctx, r); err != nil {
		q.waiting.Add(-size)
		return err
	}

	select {
	case err := <-r.done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (q *Queue) Pending() int {
	return int(q.pending.Load())
}

func (q *Queue) Ping() error {
	if !q.alive.Load() {
		return errWriterStopped
	}
	return nil
}

func (q *Queue) Close(ctx context.Context) error {
	q.closeOnce.Do(func() {
		q.mu.Lock()
		q.closed = true
		close(q.requests)
		q.mu.Unlock()
		close(q.stop)
	})

	select {
	case <-q.writerDone:
	case <-ctx.Done():
		q.cancel()
		return fmt.Errorf("commit accepted Events: %w", ctx.Err())
	}

	done := make(chan struct{})
	go func() {
		q.workers.Wait()
		close(done)
	}()
	select {
	case <-done:
		q.cancel()
		return nil
	case <-ctx.Done():
		q.cancel()
		return fmt.Errorf("finish Events in progress: %w", ctx.Err())
	}
}

func (q *Queue) send(ctx context.Context, r *request) error {
	q.mu.RLock()
	defer q.mu.RUnlock()

	if q.closed {
		return ErrStopped
	}
	timer := time.NewTimer(admitWait)
	defer timer.Stop()
	select {
	case q.requests <- r:
		return nil
	case <-timer.C:
		return ErrOverloaded
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (q *Queue) write() {
	defer close(q.writerDone)
	defer q.alive.Store(false)

	for first := range q.requests {
		batch := []*request{first}
		size := len(first.events)
		timer := time.NewTimer(commitDelay)
	collect:
		for size < commitSize {
			select {
			case r, ok := <-q.requests:
				if !ok {
					break collect
				}
				batch = append(batch, r)
				size += len(r.events)
			case <-timer.C:
				break collect
			}
		}
		timer.Stop()

		err := q.commit(batch, size)
		if IsFull(err) {
			err = fmt.Errorf("%w: %w", ErrFull, err)
		}
		q.waiting.Add(-int64(size))
		if err == nil {
			q.notify()
		} else {
			q.logger.Error("group commit failed", "events", size, "err", err)
		}
		for _, r := range batch {
			r.done <- err
		}
	}
}

func (q *Queue) commit(batch []*request, size int) error {
	tx, err := q.config.DB.Write.Begin()
	if err != nil {
		return fmt.Errorf("begin group commit: %w", err)
	}
	insert, err := tx.Prepare("INSERT INTO queue (payload) VALUES (?)")
	if err != nil {
		return errors.Join(fmt.Errorf("prepare group commit: %w", err), tx.Rollback())
	}
	defer func() { _ = insert.Close() }()

	for _, r := range batch {
		for _, event := range r.events {
			if _, err := insert.Exec(event); err != nil {
				return errors.Join(fmt.Errorf("insert Event: %w", err), tx.Rollback())
			}
		}
	}
	q.pending.Add(int64(size))
	if err := tx.Commit(); err != nil {
		q.pending.Add(-int64(size))
		return fmt.Errorf("commit Events: %w", err)
	}

	return nil
}

func (q *Queue) notify() {
	select {
	case q.wake <- struct{}{}:
	default:
	}
}

func (q *Queue) dispatch() {
	defer close(q.jobs)

	var last int64
	for {
		jobs, err := q.fetch(last)
		if err != nil {
			q.logger.Error("read queue failed", "err", err)
		}
		for _, j := range jobs {
			select {
			case q.jobs <- j:
				last = j.id
			case <-q.stop:
				return
			}
		}
		if len(jobs) == fetchSize {
			continue
		}
		select {
		case <-q.wake:
		case <-q.stop:
			return
		}
	}
}

func (q *Queue) fetch(after int64) ([]job, error) {
	return queryAll(context.Background(), q.config.DB.Read, func(row scanner) (job, error) {
		var j job
		err := row.Scan(&j.id, &j.payload)
		return j, err
	}, "SELECT id, payload FROM queue WHERE id > ? ORDER BY id LIMIT ?", after, fetchSize)
}

func (q *Queue) work() {
	defer q.workers.Done()

	for j := range q.jobs {
		if !q.process(j) {
			return
		}
		if _, err := q.config.DB.Write.Exec("DELETE FROM queue WHERE id = ?", j.id); err != nil {
			q.logger.Error("delete processed Event failed; it will be processed again on the next start", "queue_id", j.id, "err", err)
			continue
		}
		q.pending.Add(-1)
	}
}

func (q *Queue) process(j job) bool {
	delay := retryDelay
	for {
		err := q.config.Process(q.ctx, j.payload)
		if err == nil {
			return true
		}
		q.logger.Warn("process Event failed; retrying", "queue_id", j.id, "retry_in", delay.String(), "err", err)

		select {
		case <-time.After(delay):
		case <-q.stop:
			return false
		}
		delay = min(delay*2, maxRetryDelay)
	}
}
