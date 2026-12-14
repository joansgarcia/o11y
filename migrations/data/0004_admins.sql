CREATE TABLE admins (
	id            TEXT PRIMARY KEY,
	email         TEXT NOT NULL UNIQUE,
	password_hash TEXT NOT NULL,
	created_at    TEXT NOT NULL
) STRICT;

CREATE TABLE admin_sessions (
	token      TEXT PRIMARY KEY,
	admin_id   TEXT NOT NULL REFERENCES admins (id) ON DELETE CASCADE,
	created_at TEXT NOT NULL
) STRICT, WITHOUT ROWID;

CREATE INDEX admin_sessions_admin_id ON admin_sessions (admin_id);
