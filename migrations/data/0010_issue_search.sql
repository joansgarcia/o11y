-- issues_search indexes the title of each Issue, "type: message", for
-- substring search without case. It stores only the index: the triggers keep
-- it in step with issues, whose rowid it shares.
CREATE VIRTUAL TABLE issues_search USING fts5 (title, content = 'issues', tokenize = 'trigram');

CREATE TRIGGER issues_search_insert AFTER INSERT ON issues BEGIN
	INSERT INTO issues_search (rowid, title) VALUES (new.rowid, new.title);
END;

-- An index without content is told the old text to remove it.
CREATE TRIGGER issues_search_delete AFTER DELETE ON issues BEGIN
	INSERT INTO issues_search (issues_search, rowid, title) VALUES ('delete', old.rowid, old.title);
END;

CREATE TRIGGER issues_search_update AFTER UPDATE OF title ON issues BEGIN
	INSERT INTO issues_search (issues_search, rowid, title) VALUES ('delete', old.rowid, old.title);
	INSERT INTO issues_search (rowid, title) VALUES (new.rowid, new.title);
END;

-- Index the Issues stored before this migration.
INSERT INTO issues_search (issues_search) VALUES ('rebuild');
