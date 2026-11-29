ALTER TABLE jobs ADD COLUMN automatic INTEGER NOT NULL DEFAULT 0 CHECK(automatic IN (0, 1));

DROP TRIGGER notify_terminal_job;
CREATE TRIGGER notify_terminal_job AFTER UPDATE OF status ON jobs
WHEN OLD.status IN ('queued', 'running', 'paused')
  AND NEW.status IN ('complete', 'failed', 'partial', 'cancelled')
  AND (NEW.kind = 'scan' AND (NOT NEW.automatic OR NEW.status <> 'complete')
    OR (NEW.kind = 'search' AND NEW.total >= 2)
    OR (NEW.kind = 'changes' AND EXISTS (
      SELECT 1 FROM batches WHERE job_id = NEW.id AND operation = 'move'
    )))
BEGIN
  INSERT INTO notifications (job_id, completed_at) VALUES (NEW.id, unixepoch())
  ON CONFLICT(job_id) DO NOTHING;
END;
