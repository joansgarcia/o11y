ALTER TABLE projects ADD COLUMN deleted_at TEXT;

DROP INDEX projects_slug;
CREATE UNIQUE INDEX projects_slug ON projects (slug) WHERE deleted_at IS NULL;

CREATE VIEW live_projects AS SELECT * FROM projects WHERE deleted_at IS NULL;
