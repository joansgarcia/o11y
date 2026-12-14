CREATE VIRTUAL TABLE issues_search USING fts5 (title, content = 'issues', tokenize = 'trigram');

CREATE TRIGGER issues_search_insert AFTER INSERT ON issues BEGIN
	INSERT INTO issues_search (rowid, title) VALUES (new.rowid, new.title);
END;

CREATE TRIGGER issues_search_delete AFTER DELETE ON issues BEGIN
	INSERT INTO issues_search (issues_search, rowid, title) VALUES ('delete', old.rowid, old.title);
END;

CREATE TRIGGER issues_search_update AFTER UPDATE OF title ON issues BEGIN
	INSERT INTO issues_search (issues_search, rowid, title) VALUES ('delete', old.rowid, old.title);
	INSERT INTO issues_search (rowid, title) VALUES (new.rowid, new.title);
END;

INSERT INTO issues_search (issues_search) VALUES ('rebuild');
