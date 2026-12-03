package apis

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/joansgarcia/trace/core"
)

const (
	// pingInterval keeps proxies from closing an idle stream.
	pingInterval = 25 * time.Second
	// sessionCheck is the least time between two checks that the session of
	// a stream is still valid.
	sessionCheck = 25 * time.Second
	// retryDelay is how long a browser waits to reconnect, in milliseconds.
	retryDelay = 3000
)

func (a *API) bindRealtime(routes map[string]http.Handler) {
	routes["GET /api/realtime"] = a.authenticate(a.streamRealtime)
}

// streamRealtime sends the Signals of every Project as Server-Sent Events
// until the client leaves, its session ends or the Hub closes on shutdown.
// It replays nothing: a client loads what it shows on ready.
func (a *API) streamRealtime(w http.ResponseWriter, r *http.Request) {
	if a.streams.Add(1) > int64(a.SSEMaxConnections) {
		a.streams.Add(-1)
		writeError(w, http.StatusServiceUnavailable, apiError{Code: codeRealtimeOverloaded, Message: "too many open Realtime streams"})
		return
	}
	defer a.streams.Add(-1)
	subscription := a.Hub.Subscribe()
	defer subscription.Unsubscribe()

	header := w.Header()
	header.Set("Content-Type", "text/event-stream")
	header.Set("Cache-Control", "no-cache")
	header.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	controller := http.NewResponseController(w)
	if !writeEvent(w, controller, fmt.Sprintf("retry: %d\n\n", retryDelay)+formatSignal(core.Signal{Kind: core.SignalReady})) {
		return
	}

	cookie, _ := r.Cookie(sessionCookie)
	checked := a.Now()
	ping := time.NewTicker(pingInterval)
	defer ping.Stop()
	for {
		var message string
		select {
		case <-r.Context().Done():
			return
		case signal, open := <-subscription.Messages():
			if !open {
				return
			}
			message = formatSignal(signal)
		case <-ping.C:
			message = ": ping\n\n"
		}
		if now := a.Now(); now.Sub(checked) >= sessionCheck {
			checked = now
			ok, err := a.Admins.CheckSession(r.Context(), cookie.Value)
			if err != nil {
				a.Logger.Error("check session of a Realtime stream", "err", err)
			}
			if err != nil || !ok {
				return
			}
		}
		if !writeEvent(w, controller, message) {
			return
		}
	}
}

func writeEvent(w http.ResponseWriter, controller *http.ResponseController, message string) bool {
	if _, err := fmt.Fprint(w, message); err != nil {
		return false
	}
	return controller.Flush() == nil
}

func formatSignal(signal core.Signal) string {
	data := []byte("{}")
	if signal.Issue.ID != "" {
		data, _ = json.Marshal(newIssueItem(signal.Issue))
	}
	return fmt.Sprintf("event: %s\ndata: %s\n\n", signal.Kind, data)
}
