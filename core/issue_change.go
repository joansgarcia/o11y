package core

import (
	"context"

	"github.com/joansgarcia/o11y/tools/subscriptions"
)

const (
	IssueCreated   ChangeKind = "created"
	IssueUpdated   ChangeKind = "updated"
	IssueRegressed ChangeKind = "regressed"
)

type ChangeKind string

type Change struct {
	Kind  ChangeKind
	Issue Issue
}

func PublishChanges(publisher subscriptions.Publisher[Change], process func(ctx context.Context, data *DB, event []byte) ([]Change, error), data *DB) func(context.Context, []byte) error {
	return func(ctx context.Context, event []byte) error {
		changes, err := process(ctx, data, event)
		if err != nil {
			return err
		}
		for _, change := range changes {
			publisher.Publish(change)
		}
		return nil
	}
}
