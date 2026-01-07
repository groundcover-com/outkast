-- Add owner column to notifiers table
-- Note: ALTER TABLE ADD COLUMN errors are handled gracefully by the migration runner
ALTER TABLE notifiers ADD COLUMN owner TEXT DEFAULT 'system';

