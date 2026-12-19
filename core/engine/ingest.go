package engine

import (
	"cmp"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"math"
	"mime"
	"net/http"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/joansgarcia/o11y/core/tools/limiter"
)

const (
	DefaultRateLimit      = 200
	DefaultMaxPending     = 100_000
	Path                  = "/api/ingest/events"
	keyHeader             = "X-O11y-Ingest-Key"
	keyParam              = "ingest_key"
	maxSent               = 256 << 10
	maxBody               = 1 << 20
	overloadedRetry       = 5
	defaultReportInterval = time.Minute
	preflightMaxAge       = "86400"
)

const burstSeconds = 5

const (
	codeInvalidEvent     code = "invalid_event"
	codeKeyMissing       code = "ingest_key_missing"
	codeKeyInvalid       code = "ingest_key_invalid"
	codeKeyConflict      code = "ingest_key_conflict"
	codeTooLarge         code = "payload_too_large"
	codeUnsupportedMedia code = "unsupported_media_type"
	codeMethod           code = "method_not_allowed"
	codeRateLimited      code = "rate_limited"
	codeOverloaded       code = "ingest_overloaded"
	codeShuttingDown     code = "shutting_down"
	codeInternal         code = "internal_error"
)

var (
	errTooLarge   = errors.New("body too large")
	errUnreadable = errors.New("body unreadable")
)

type IngestConfig struct {
	Projects       *Projects
	Queue          *Queue
	Logger         *slog.Logger
	RateLimit      float64
	MaxPending     int
	ReportInterval time.Duration
}

type IngestHandler struct {
	config     IngestConfig
	logger     *slog.Logger
	limiter    *limiter.Limiter
	rejections *rejections
	stop       chan struct{}
	reported   chan struct{}
	closeOnce  sync.Once
}

type code string

type apiError struct {
	Code    code     `json:"code"`
	Message string   `json:"message"`
	Details []Detail `json:"details"`
}

type attempt struct {
	w          http.ResponseWriter
	projectID  string
	rejections *rejections
	bodyRead   bool
}

type rejections struct {
	mu     sync.Mutex
	counts map[rejection]int
}

type rejection struct {
	ProjectID string
	Code      code
}

type rejectionCount struct {
	ProjectID string `json:"project_id"`
	Code      code   `json:"code"`
	Count     int    `json:"count"`
}

func NewIngestHandler(config IngestConfig) *IngestHandler {
	logger := config.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	if config.RateLimit == 0 {
		config.RateLimit = DefaultRateLimit
	}
	if config.MaxPending == 0 {
		config.MaxPending = DefaultMaxPending
	}
	if config.ReportInterval == 0 {
		config.ReportInterval = defaultReportInterval
	}
	h := &IngestHandler{
		config:     config,
		logger:     logger,
		limiter:    limiter.New(computeBurst),
		rejections: &rejections{},
		stop:       make(chan struct{}),
		reported:   make(chan struct{}),
	}
	go h.report(config.ReportInterval)
	return h
}

func (h *IngestHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	switch r.Method {
	case http.MethodOptions:
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Encoding, "+keyHeader)
		w.Header().Set("Access-Control-Max-Age", preflightMaxAge)
		w.WriteHeader(http.StatusNoContent)
	case http.MethodPost:
		h.accept(w, r)
	default:
		w.Header().Set("Allow", "POST, OPTIONS")
		reject(w, http.StatusMethodNotAllowed, apiError{Code: codeMethod, Message: "the endpoint accepts only POST"})
	}
}

func (h *IngestHandler) Close() {
	h.closeOnce.Do(func() {
		close(h.stop)
		<-h.reported
	})
}

func (h *IngestHandler) accept(w http.ResponseWriter, r *http.Request) {
	project, ok := h.authenticate(w, r)
	if !ok {
		return
	}
	a := &attempt{w: w, projectID: project.ID, rejections: h.rejections}
	rate := h.chooseRate(project)
	events, ok := h.readEvents(a, r, project, rate)
	if !ok {
		return
	}
	h.enqueue(r.Context(), a, rate, events)
}

func (h *IngestHandler) authenticate(w http.ResponseWriter, r *http.Request) (Project, bool) {
	key, conflict := readKey(r)
	switch {
	case conflict:
		reject(w, http.StatusBadRequest, apiError{Code: codeKeyConflict, Message: "the " + keyHeader + " header and the " + keyParam + " parameter carry different keys"})
		return Project{}, false
	case key == "":
		reject(w, http.StatusUnauthorized, apiError{Code: codeKeyMissing, Message: "the " + keyHeader + " header or the " + keyParam + " parameter is required"})
		return Project{}, false
	}
	project, ok, err := h.config.Projects.Resolve(r.Context(), key)
	if err != nil {
		h.logger.Error("resolve ingest key failed", "err", err)
		reject(w, http.StatusInternalServerError, apiError{Code: codeInternal, Message: "the server failed to resolve the ingest key"})
		return Project{}, false
	}
	if !ok {
		reject(w, http.StatusUnauthorized, apiError{Code: codeKeyInvalid, Message: "the ingest key is unknown or revoked"})
		return Project{}, false
	}
	if err := h.config.Projects.MarkUsed(r.Context(), key, time.Now()); err != nil {
		h.logger.Warn("mark ingest key used failed", "err", err)
	}
	return project, true
}

func (h *IngestHandler) readEvents(a *attempt, r *http.Request, project Project, rate float64) ([]RawEvent, bool) {
	if !isSupported(r) {
		a.fail(http.StatusUnsupportedMediaType, apiError{Code: codeUnsupportedMedia, Message: "the body must be application/json or text/plain, optionally gzip"})
		return nil, false
	}
	if ok, wait := h.limiter.Check(project.ID, rate, 1, time.Now()); !ok {
		a.rejectRateLimited(wait)
		return nil, false
	}
	if h.config.Queue.Pending() >= h.config.MaxPending {
		a.rejectOverloaded()
		return nil, false
	}

	body, err := readBody(a.w, r)
	switch {
	case errors.Is(err, errTooLarge):
		a.fail(http.StatusRequestEntityTooLarge, apiError{Code: codeTooLarge, Message: "the body exceeds " + strconv.Itoa(maxSent) + " bytes as sent or " + strconv.Itoa(maxBody) + " bytes decompressed"})
		return nil, false
	case err != nil:
		a.fail(http.StatusBadRequest, apiError{Code: codeInvalidEvent, Message: "the body could not be read"})
		return nil, false
	}
	a.bodyRead = true

	events, err := DecodeBatch(body)
	if err != nil {
		var batchErr *BatchError
		errors.As(err, &batchErr)
		status, c := http.StatusBadRequest, codeInvalidEvent
		if batchErr.TooLarge {
			status, c = http.StatusRequestEntityTooLarge, codeTooLarge
		}
		a.fail(status, apiError{Code: c, Message: batchErr.Message, Details: batchErr.Details})
		return nil, false
	}
	for i := range events {
		events[i] = Redact(events[i], project.RedactionTerms)
	}
	return events, true
}

func (h *IngestHandler) enqueue(ctx context.Context, a *attempt, rate float64, events []RawEvent) {
	if ok, wait := h.limiter.Take(a.projectID, rate, len(events), time.Now()); !ok {
		a.rejectRateLimited(wait)
		return
	}
	if h.config.Queue.Pending()+len(events) > h.config.MaxPending {
		h.limiter.Give(a.projectID, len(events))
		a.rejectOverloaded()
		return
	}

	err := h.commit(ctx, a.projectID, events)
	if err != nil {
		h.limiter.Give(a.projectID, len(events))
	}
	switch {
	case err == nil:
		writeJSON(a.w, http.StatusAccepted, map[string]int{"accepted": len(events)})
	case errors.Is(err, ErrOverloaded), errors.Is(err, ErrFull):
		if errors.Is(err, ErrFull) {
			h.logger.Error("ingest.db is full", "project_id", a.projectID, "err", err)
		}
		a.rejectOverloaded()
	case errors.Is(err, ErrStopped):
		a.w.Header().Set("Retry-After", strconv.Itoa(overloadedRetry))
		a.fail(http.StatusServiceUnavailable, apiError{Code: codeShuttingDown, Message: "the server is shutting down"})
	default:
		h.logger.Error("enqueue Events failed", "project_id", a.projectID, "err", err)
		a.fail(http.StatusInternalServerError, apiError{Code: codeInternal, Message: "the server failed to accept the Events"})
	}
}

func (h *IngestHandler) commit(ctx context.Context, projectID string, events []RawEvent) error {
	receivedAt := time.Now().UTC()
	payloads := make([][]byte, len(events))
	for i, e := range events {
		payload, err := json.Marshal(Entry{ProjectID: projectID, ReceivedAt: receivedAt, Event: e})
		if err != nil {
			return err
		}
		payloads[i] = payload
	}
	return h.config.Queue.Enqueue(ctx, payloads)
}

func (h *IngestHandler) chooseRate(project Project) float64 {
	if project.RateLimit > 0 {
		return project.RateLimit
	}
	return h.config.RateLimit
}

func (h *IngestHandler) report(interval time.Duration) {
	defer close(h.reported)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			h.logRejections()
		case <-h.stop:
			h.logRejections()
			return
		}
	}
}

func (h *IngestHandler) logRejections() {
	if counts := h.rejections.take(); len(counts) > 0 {
		h.logger.Warn("ingest rejections", "rejections", counts)
	}
}

func (a *attempt) fail(status int, e apiError) {
	if !a.bodyRead {
		reject(a.w, status, e)
		return
	}
	writeError(a.w, status, e)
}

func (a *attempt) rejectRateLimited(wait time.Duration) {
	a.rejections.add(a.projectID, codeRateLimited)
	a.w.Header().Set("Retry-After", strconv.Itoa(roundUpSeconds(wait)))
	a.fail(http.StatusTooManyRequests, apiError{Code: codeRateLimited, Message: "the Project sent more Events than its rate limit allows"})
}

func (a *attempt) rejectOverloaded() {
	a.rejections.add(a.projectID, codeOverloaded)
	a.w.Header().Set("Retry-After", strconv.Itoa(overloadedRetry))
	a.fail(http.StatusServiceUnavailable, apiError{Code: codeOverloaded, Message: "the server is overloaded; retry later"})
}

func readKey(r *http.Request) (string, bool) {
	header := r.Header.Get(keyHeader)
	query := r.URL.Query().Get(keyParam)
	if header != "" && query != "" && header != query {
		return "", true
	}
	if header != "" {
		return header, false
	}
	return query, false
}

func isSupported(r *http.Request) bool {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || (mediaType != "application/json" && mediaType != "text/plain") {
		return false
	}
	switch r.Header.Get("Content-Encoding") {
	case "", "identity", "gzip":
		return true
	}
	return false
}

func readBody(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	var body io.Reader = http.MaxBytesReader(w, r.Body, maxSent)
	if r.Header.Get("Content-Encoding") == "gzip" {
		decompressed, err := gzip.NewReader(body)
		if err != nil {
			return nil, classify(err)
		}
		body = decompressed
	}

	content, err := io.ReadAll(io.LimitReader(body, maxBody+1))
	if err != nil {
		return nil, classify(err)
	}
	if len(content) > maxBody {
		return nil, errTooLarge
	}
	return content, nil
}

func classify(err error) error {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return errTooLarge
	}
	return errors.Join(errUnreadable, err)
}

// reject writes an error response without reading the rest of the body, and
// closes the connection so the server does not read the body to reuse it.
func reject(w http.ResponseWriter, status int, e apiError) {
	w.Header().Set("Connection", "close")
	writeError(w, status, e)
}

func writeError(w http.ResponseWriter, status int, e apiError) {
	if e.Details == nil {
		e.Details = []Detail{}
	}
	writeJSON(w, status, map[string]apiError{"error": e})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func (r *rejections) add(projectID string, c code) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.counts == nil {
		r.counts = map[rejection]int{}
	}
	r.counts[rejection{ProjectID: projectID, Code: c}]++
}

func (r *rejections) take() []rejectionCount {
	r.mu.Lock()
	counts := r.counts
	r.counts = nil
	r.mu.Unlock()

	list := make([]rejectionCount, 0, len(counts))
	for key, n := range counts {
		list = append(list, rejectionCount{ProjectID: key.ProjectID, Code: key.Code, Count: n})
	}
	slices.SortFunc(list, func(a, b rejectionCount) int {
		return cmp.Or(cmp.Compare(a.ProjectID, b.ProjectID), cmp.Compare(a.Code, b.Code))
	})
	return list
}

func computeBurst(rate float64) float64 {
	return max(rate*burstSeconds, MaxEvents)
}

func roundUpSeconds(wait time.Duration) int {
	return max(int(math.Ceil(wait.Seconds())), 1)
}
