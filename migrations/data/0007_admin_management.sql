-- temporary_password is 1 while the Admin must replace a password another
-- Admin set, before it can start a session.
ALTER TABLE admins ADD COLUMN name TEXT NOT NULL DEFAULT '';
ALTER TABLE admins ADD COLUMN temporary_password INTEGER NOT NULL DEFAULT 0;
