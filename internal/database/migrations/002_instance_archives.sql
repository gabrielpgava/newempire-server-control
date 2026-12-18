ALTER TABLE instances ADD COLUMN archived_at INTEGER;

CREATE INDEX instances_archived ON instances(archived_at);

CREATE TRIGGER jobs_reject_archived_instance
BEFORE INSERT ON jobs
WHEN NEW.instance_id != ''
 AND NEW.kind != 'instance_restore'
 AND EXISTS(SELECT 1 FROM instances WHERE id=NEW.instance_id AND archived_at IS NOT NULL)
BEGIN
 SELECT RAISE(ABORT,'instance is archived');
END;

-- Rollback: DROP TRIGGER jobs_reject_archived_instance;
-- Rollback: DROP INDEX instances_archived;
-- Rollback: ALTER TABLE instances DROP COLUMN archived_at;
