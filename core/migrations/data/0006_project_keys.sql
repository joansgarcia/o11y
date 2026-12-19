ALTER TABLE projects ADD COLUMN slug TEXT NOT NULL DEFAULT '';

UPDATE projects SET slug = id;

CREATE UNIQUE INDEX projects_slug ON projects (slug);

ALTER TABLE ingest_keys ADD COLUMN label TEXT NOT NULL DEFAULT 'default';
ALTER TABLE ingest_keys ADD COLUMN last_digits TEXT NOT NULL DEFAULT '';
ALTER TABLE ingest_keys ADD COLUMN last_used_at TEXT;

CREATE INDEX ingest_keys_project_id ON ingest_keys (project_id);
