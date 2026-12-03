-- A Project created before this migration takes its id as its slug.
ALTER TABLE projects ADD COLUMN slug TEXT NOT NULL DEFAULT '';

UPDATE projects SET slug = id;

CREATE UNIQUE INDEX projects_slug ON projects (slug);

-- last_digits are the last characters of the key, so the UI can tell keys
-- apart without the key itself; empty for a key stored before this
-- migration.
ALTER TABLE ingest_keys ADD COLUMN label TEXT NOT NULL DEFAULT 'default';
ALTER TABLE ingest_keys ADD COLUMN last_digits TEXT NOT NULL DEFAULT '';
ALTER TABLE ingest_keys ADD COLUMN last_used_at TEXT;

CREATE INDEX ingest_keys_project_id ON ingest_keys (project_id);
