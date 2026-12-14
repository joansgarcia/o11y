ALTER TABLE projects ADD COLUMN redaction_terms TEXT NOT NULL DEFAULT '[]';
ALTER TABLE projects ADD COLUMN rate_limit REAL CHECK (rate_limit > 0);

ALTER TABLE events ADD COLUMN grouping_version INTEGER NOT NULL DEFAULT 0;
ALTER TABLE events ADD COLUMN group_components TEXT NOT NULL DEFAULT '[]';

ALTER TABLE issues ADD COLUMN level TEXT NOT NULL DEFAULT 'error' CHECK (level IN ('fatal', 'error', 'warning'));
ALTER TABLE issues ADD COLUMN user_count INTEGER NOT NULL DEFAULT 0;
ALTER TABLE issues ADD COLUMN first_seen TEXT NOT NULL DEFAULT '';
ALTER TABLE issues ADD COLUMN last_seen TEXT NOT NULL DEFAULT '';
ALTER TABLE issues ADD COLUMN status_changed_at TEXT NOT NULL DEFAULT '';
ALTER TABLE issues ADD COLUMN resolved_at TEXT;
ALTER TABLE issues ADD COLUMN regressed_at TEXT;

CREATE TABLE issue_users (
	issue_id TEXT NOT NULL REFERENCES issues (id) ON DELETE CASCADE,
	user_id  TEXT NOT NULL,
	PRIMARY KEY (issue_id, user_id)
) STRICT, WITHOUT ROWID;

INSERT OR IGNORE INTO issue_users (issue_id, user_id)
	SELECT issue_id, json_extract(CAST(payload AS TEXT), '$.user.id')
	FROM events
	WHERE json_extract(CAST(payload AS TEXT), '$.user.id') IS NOT NULL;

UPDATE issues SET
	first_seen = coalesce((SELECT min(received_at) FROM events WHERE issue_id = issues.id), ''),
	last_seen = coalesce((SELECT max(received_at) FROM events WHERE issue_id = issues.id), ''),
	user_count = (SELECT count(*) FROM issue_users WHERE issue_id = issues.id);
UPDATE issues SET status_changed_at = first_seen;
