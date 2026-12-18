ALTER TABLE metrics ADD COLUMN memory_available INTEGER NOT NULL DEFAULT 0;
ALTER TABLE metrics ADD COLUMN cpu_available INTEGER NOT NULL DEFAULT 0;

-- Rollback: ALTER TABLE metrics DROP COLUMN cpu_available;
-- Rollback: ALTER TABLE metrics DROP COLUMN memory_available;
-- Rollback: PRAGMA user_version=2; run only after the panel is stopped and before restoring a version-2 binary.
