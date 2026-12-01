-- last_used_at is when a request last used the session, which expires after
-- a period without use.
ALTER TABLE admin_sessions ADD COLUMN last_used_at TEXT NOT NULL DEFAULT '';

UPDATE admin_sessions SET last_used_at = created_at;
