CREATE TABLE previews (
  id TEXT PRIMARY KEY,
  scope_id TEXT NOT NULL,
  operation TEXT NOT NULL,
  version INTEGER NOT NULL,
  generation INTEGER NOT NULL,
  created_at INTEGER NOT NULL
);
CREATE TABLE preview_items (
  preview_id TEXT NOT NULL REFERENCES previews(id) ON DELETE CASCADE,
  track_id TEXT NOT NULL,
  destination TEXT NOT NULL,
  status TEXT NOT NULL,
  bulk_approvable INTEGER NOT NULL,
  content TEXT NOT NULL,
  PRIMARY KEY(preview_id, track_id)
) WITHOUT ROWID;
CREATE INDEX preview_destinations ON preview_items(preview_id,destination);
CREATE TABLE batches (
  job_id TEXT PRIMARY KEY REFERENCES jobs(id),
  preview_id TEXT NOT NULL,
  operation TEXT NOT NULL,
  undo_bytes INTEGER NOT NULL DEFAULT 0,
  completed_at INTEGER,
  undo_status TEXT NOT NULL DEFAULT ''
);
CREATE TABLE batch_items (
  job_id TEXT NOT NULL REFERENCES batches(job_id),
  track_id TEXT NOT NULL,
  content TEXT NOT NULL,
  stage TEXT NOT NULL DEFAULT 'planned',
  error_code TEXT NOT NULL DEFAULT '',
  error_message TEXT NOT NULL DEFAULT '',
  snapshot_path TEXT NOT NULL DEFAULT '',
  temp_name TEXT NOT NULL DEFAULT '',
  snapshot_bytes INTEGER NOT NULL DEFAULT 0,
  published_stamp TEXT NOT NULL DEFAULT '',
  PRIMARY KEY(job_id,track_id)
) WITHOUT ROWID;
