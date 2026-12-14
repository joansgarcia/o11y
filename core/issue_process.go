package core

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"
)

type Entry struct {
	ProjectID  string    `json:"project_id"`
	ReceivedAt time.Time `json:"received_at"`
	Event      RawEvent  `json:"event"`
}

func NewProcess(logger *slog.Logger) func(ctx context.Context, data *DB, payload []byte) ([]Change, error) {
	return func(ctx context.Context, data *DB, payload []byte) ([]Change, error) {
		var entry Entry
		if err := json.Unmarshal(payload, &entry); err != nil {
			logger.Error("drop undecodable queued Event", "err", err)
			return nil, nil
		}
		change, err := Record(ctx, data, entry.ProjectID, entry.ReceivedAt, entry.Event)
		switch {
		case errors.Is(err, ErrProjectNotFound):
			logger.Warn("drop queued Event of a deleted Project", "project_id", entry.ProjectID, "event_id", entry.Event.EventID)
			return nil, nil
		case err != nil:
			return nil, err
		case change.Kind == "":
			return nil, nil
		}
		return []Change{change}, nil
	}
}
