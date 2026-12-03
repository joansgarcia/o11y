-- deleted_at is set when an Admin deletes the Project. From then on the
-- Project is gone for the API and ingestion, and its rows are purged in the
-- background, the projects row last; its slug is free at once.
ALTER TABLE projects ADD COLUMN deleted_at TEXT;

DROP INDEX projects_slug;
CREATE UNIQUE INDEX projects_slug ON projects (slug) WHERE deleted_at IS NULL;

-- Every read of the Projects the API and ingestion see goes through
-- live_projects, so none can miss the filter.
CREATE VIEW live_projects AS SELECT * FROM projects WHERE deleted_at IS NULL;
