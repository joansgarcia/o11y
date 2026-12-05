-- The Events of an Issue are browsed by received_at. The new index also
-- serves what events_issue_id did.
CREATE INDEX events_issue_received ON events (issue_id, received_at);
DROP INDEX events_issue_id;
