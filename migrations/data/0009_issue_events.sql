CREATE INDEX events_issue_received ON events (issue_id, received_at);
DROP INDEX events_issue_id;
