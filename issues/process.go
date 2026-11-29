package issues

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/joansgarcia/trace/event"
	"github.com/joansgarcia/trace/hub"
	"github.com/joansgarcia/trace/projects"
	"github.com/joansgarcia/trace/store"
)

// Entry is one accepted Event as it waits in the queue. Its JSON is the
// payload of a row of the queue, so a change to it must still decode the
// Entries an earlier version left there.
type Entry struct {
	ProjectID  string      `json:"project_id"`
	ReceivedAt time.Time   `json:"received_at"`
	Event      event.Event `json:"event"`
}

// NewProcess returns the function that records a queued Entry into its
// Issue and returns the change it made, if any. An Entry it cannot decode,
// or whose Project was deleted, is logged and dropped, since retrying it
// would never succeed.
func NewProcess(logger *slog.Logger) func(ctx context.Context, data *store.DB, payload []byte) ([]hub.Change, error) {
	return func(ctx context.Context, data *store.DB, payload []byte) ([]hub.Change, error) {
		var entry Entry
		if err := json.Unmarshal(payload, &entry); err != nil {
			logger.Error("drop undecodable queued Event", "err", err)
			return nil, nil
		}
		change, err := Record(ctx, data, entry.ProjectID, entry.ReceivedAt, entry.Event)
		switch {
		case errors.Is(err, projects.ErrNotFound):
			logger.Warn("drop queued Event of a deleted Project", "project_id", entry.ProjectID, "event_id", entry.Event.EventID)
			return nil, nil
		case err != nil:
			return nil, err
		case change == hub.Change{}:
			return nil, nil
		}
		return []hub.Change{change}, nil
	}
}
