-- The Admins who sign in to the UI, and their sessions. Times are UTC with
-- nine fractional digits, so they sort as text.

-- email is stored in lowercase, so it is unique regardless of case.
-- password_hash is the PHC string of argon2id, with its parameters and salt.
CREATE TABLE admins (
	id            TEXT PRIMARY KEY,
	email         TEXT NOT NULL UNIQUE,
	password_hash TEXT NOT NULL,
	created_at    TEXT NOT NULL
) STRICT;

-- token is the SHA-256 of the opaque session token, never the token itself.
CREATE TABLE admin_sessions (
	token      TEXT PRIMARY KEY,
	admin_id   TEXT NOT NULL REFERENCES admins (id) ON DELETE CASCADE,
	created_at TEXT NOT NULL
) STRICT, WITHOUT ROWID;

CREATE INDEX admin_sessions_admin_id ON admin_sessions (admin_id);
