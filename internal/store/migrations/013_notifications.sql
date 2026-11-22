CREATE TABLE notifications (
  sequence INTEGER PRIMARY KEY,
  job_id TEXT NOT NULL UNIQUE REFERENCES jobs(id),
  completed_at INTEGER NOT NULL
);

CREATE TABLE notification_reads (
  id INTEGER PRIMARY KEY CHECK(id = 1),
  through INTEGER NOT NULL
);
INSERT INTO notification_reads(id, through) VALUES(1, 0);

CREATE TRIGGER notify_terminal_job AFTER UPDATE OF status ON jobs
WHEN OLD.status IN ('queued', 'running', 'paused')
  AND NEW.status IN ('complete', 'failed', 'partial', 'cancelled')
  AND (NEW.kind = 'scan' OR (NEW.kind = 'search' AND NEW.total >= 2)
    OR (NEW.kind = 'changes' AND EXISTS (
      SELECT 1 FROM batches WHERE job_id = NEW.id AND operation = 'move'
    )))
BEGIN
  INSERT INTO notifications (job_id, completed_at) VALUES (NEW.id, unixepoch())
  ON CONFLICT(job_id) DO NOTHING;
END;
