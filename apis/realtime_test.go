package apis_test

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/joansgarcia/trace/core"
)

type signal struct {
	Kind  string
	Issue struct {
		ID         string `json:"id"`
		ProjectID  string `json:"project_id"`
		Status     string `json:"status"`
		Title      string `json:"title"`
		EventCount int    `json:"event_count"`
	}
}

type stream struct {
	signals <-chan signal
}

func TestStreamStartsWithReady(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	cookie := signIn(t, a, "ana@example.com")

	s := openStream(t, a, cookie)

	if got := s.next(t); got.Kind != "ready" {
		t.Errorf("first signal = %q, want ready", got.Kind)
	}
}

func TestStreamWithoutSessionIsUnauthenticated(t *testing.T) {
	a := NewApp(t)

	res, body := a.send(t, http.MethodGet, "/api/realtime", nil, nil)

	assertError(t, res, body, http.StatusUnauthorized, "unauthenticated")
}

func TestFirstEventOfAnIssueSignalsItsCreation(t *testing.T) {
	a, cookie := startAppSignedIn(t)
	s := openStream(t, a, cookie)
	s.next(t)
	project, key := createProject(t, a, cookie, "Checkout", "checkout")

	ingest(t, a, key.Key, 1)

	got := s.next(t)
	if got.Kind != "issue.created" || got.Issue.ProjectID != project.ID || got.Issue.Title != "TypeError: x is undefined" || got.Issue.EventCount != 1 {
		t.Errorf("signal = %+v, want issue.created of the Issue of Checkout with 1 Event", got)
	}
}

func TestEventsOfAnIssueWithinASecondSignalOneUpdate(t *testing.T) {
	a, cookie := startAppSignedIn(t)
	s := openStream(t, a, cookie)
	s.next(t)
	_, key := createProject(t, a, cookie, "Checkout", "checkout")

	ingestBody(t, a, key.Key, batchOf(5))

	created, updated := s.next(t), s.next(t)
	if created.Kind != "issue.created" || updated.Kind != "issue.updated" || updated.Issue.EventCount != 5 {
		t.Errorf("signals = %s, %s with %d Events; want issue.created, then one issue.updated with 5", created.Kind, updated.Kind, updated.Issue.EventCount)
	}
}

func TestRegressionIsSignaledAtOnce(t *testing.T) {
	a, cookie := startAppSignedIn(t)
	s := openStream(t, a, cookie)
	s.next(t)
	_, key := createProject(t, a, cookie, "Checkout", "checkout")
	ingest(t, a, key.Key, 1)
	issue := s.next(t).Issue
	setStatus(t, a, issue.ID, core.StatusResolved)

	sent := time.Now()
	ingest(t, a, key.Key, 2)

	got := s.next(t)
	if got.Kind != "issue.regressed" || got.Issue.ID != issue.ID || got.Issue.Status != "open" {
		t.Errorf("signal = %+v, want issue.regressed of Issue %s, open", got, issue.ID)
	}
	if elapsed := time.Since(sent); elapsed >= time.Second {
		t.Errorf("signaled after %v, want before the 1 s window of updates", elapsed)
	}
}

func TestIgnoredIssueSignalsNothing(t *testing.T) {
	a, cookie := startAppSignedIn(t)
	s := openStream(t, a, cookie)
	s.next(t)
	_, key := createProject(t, a, cookie, "Checkout", "checkout")
	ingest(t, a, key.Key, 1)
	ignored := s.next(t).Issue
	setStatus(t, a, ignored.ID, core.StatusIgnored)
	ingestBody(t, a, key.Key, `{"events":[`+eventOf(2, "RangeError", "y")+`]}`)
	open := s.next(t).Issue
	if open.ID == ignored.ID {
		t.Fatalf("signal of the ignored Issue %s, want the creation of another", ignored.ID)
	}

	// The update of the open Issue comes after the window that the update of
	// the ignored one would have opened first.
	ingest(t, a, key.Key, 3)
	ingestBody(t, a, key.Key, `{"events":[`+eventOf(4, "RangeError", "y")+`]}`)

	if got := s.next(t); got.Issue.ID != open.ID {
		t.Errorf("signal = %s of Issue %s, want only the update of the open Issue %s", got.Kind, got.Issue.ID, open.ID)
	}
}

func TestStalledStreamGetsResyncWithoutSlowingIngestion(t *testing.T) {
	a, cookie := startAppSignedIn(t)
	body := connectStream(t, a, cookie, slowClient(t))
	_, key := createProject(t, a, cookie, "Checkout", "checkout")

	// Far more distinct Issues, each signaled at once, than the stream and
	// the TCP buffers between it and the client hold.
	message := strings.Repeat("x", 8000)
	for batch := range 20 {
		events := make([]string, 25)
		for i := range events {
			n := batch*len(events) + i
			events[i] = eventOf(n, fmt.Sprintf("Error%c%c%c", 'A'+n/676, 'A'+n/26%26, 'A'+n%26), message)
		}
		if status, body := ingestBody(t, a, key.Key, `{"events":[`+strings.Join(events, ",")+`]}`); status != http.StatusAccepted {
			t.Fatalf("ingest = %d %s, want 202", status, body)
		}
	}
	waitPending(t, a, 0)

	s := readStream(body)
	for {
		if s.next(t).Kind == "resync" {
			return
		}
	}
}

func TestStreamBeyondTheLimitIsOverloaded(t *testing.T) {
	a, cookie := startAppSignedIn(t, WithSSEMaxConnections(1))
	openStream(t, a, cookie).next(t)

	res, body := a.send(t, http.MethodGet, "/api/realtime", nil, cookie)

	assertError(t, res, body, http.StatusServiceUnavailable, "realtime_overloaded")
}

func TestStreamEndsWhenTheSessionExpiresWhileOpen(t *testing.T) {
	clock := NewClock()
	a, cookie := startAppSignedIn(t, WithClock(clock))
	s := openStream(t, a, cookie)
	s.next(t)
	_, key := createProject(t, a, cookie, "Checkout", "checkout")
	clock.Advance(6 * 24 * time.Hour)
	ingest(t, a, key.Key, 1)
	s.next(t)

	clock.Advance(2 * 24 * time.Hour)
	ingest(t, a, key.Key, 2)

	s.end(t)
}

func TestShutdownEndsTheStream(t *testing.T) {
	a, cookie := startAppSignedIn(t)
	s := openStream(t, a, cookie)
	s.next(t)

	a.Stop(t)

	s.end(t)
}

func setStatus(t *testing.T, a *App, issueID string, status core.Status) {
	t.Helper()

	if err := core.SetStatus(t.Context(), a.Database().Data, issueID, status, time.Now()); err != nil {
		t.Fatalf("set status %s: %v", status, err)
	}
}

// startAppSignedIn returns the headers of a session that may change state.
func startAppSignedIn(t *testing.T, options ...Option) (*App, map[string]string) {
	t.Helper()

	a := startAppWithAdmin(t, "ana@example.com", options...)
	return a, withHeaders(signIn(t, a, "ana@example.com"), sameOrigin)
}

func openStream(t *testing.T, a *App, cookie map[string]string) *stream {
	t.Helper()

	return readStream(connectStream(t, a, cookie, &http.Client{}))
}

// connectStream returns the body of a Realtime stream, which nothing reads
// until readStream does.
func connectStream(t *testing.T, a *App, cookie map[string]string, client *http.Client) io.Reader {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, a.URL+"/api/realtime", nil)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	for name, value := range cookie {
		req.Header.Set(name, value)
	}
	res, err := client.Do(req)
	if err != nil {
		t.Fatalf("open stream: %v", err)
	}
	t.Cleanup(func() { _ = res.Body.Close() })
	if res.StatusCode != http.StatusOK {
		t.Fatalf("stream status = %d, want 200", res.StatusCode)
	}
	return res.Body
}

// readStream reads the signals of body in the background until the server
// ends the stream.
func readStream(body io.Reader) *stream {
	signals := make(chan signal, 1024)
	go func() {
		defer close(signals)
		var current signal
		scanner := bufio.NewScanner(body)
		for scanner.Scan() {
			field, value, _ := strings.Cut(scanner.Text(), ": ")
			switch field {
			case "event":
				current.Kind = value
			case "data":
				_ = json.Unmarshal([]byte(value), &current.Issue)
			case "":
				if current.Kind != "" {
					signals <- current
				}
				current = signal{}
			}
		}
	}()
	return &stream{signals: signals}
}

// slowClient reads through a small TCP buffer, so a stream it leaves unread
// soon stalls the server.
func slowClient(t *testing.T) *http.Client {
	t.Helper()

	// The buffer must be set before connecting: Linux drops what the peer
	// already sent within a window advertised before a later, smaller buffer,
	// and the peer then backs off its retransmissions past the test timeout.
	dialer := &net.Dialer{Control: func(_, _ string, conn syscall.RawConn) error {
		var err error
		if controlErr := conn.Control(func(fd uintptr) {
			err = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_RCVBUF, 4<<10)
		}); controlErr != nil {
			return controlErr
		}
		return err
	}}
	transport := &http.Transport{DialContext: dialer.DialContext}
	t.Cleanup(transport.CloseIdleConnections)
	return &http.Client{Transport: transport}
}

// eventOf returns the Event number n with one exception of typ and message.
func eventOf(n int, typ, message string) string {
	return strings.Replace(eventWith(n, ""), `{"type":"TypeError","message":"x is undefined"}`,
		fmt.Sprintf(`{"type":%q,"message":%q}`, typ, message), 1)
}

func (s *stream) next(t *testing.T) signal {
	t.Helper()

	select {
	case got, open := <-s.signals:
		if !open {
			t.Fatal("stream ended, want a signal")
		}
		return got
	case <-time.After(timeout):
		t.Fatal("timed out waiting for a signal")
		return signal{}
	}
}

// end waits for the server to end the stream, with no signal before.
func (s *stream) end(t *testing.T) {
	t.Helper()

	select {
	case got, open := <-s.signals:
		if open {
			t.Fatalf("got %s, want the stream to end", got.Kind)
		}
	case <-time.After(timeout):
		t.Fatal("timed out waiting for the stream to end")
	}
}
