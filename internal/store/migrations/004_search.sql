CREATE TABLE searches (
  job_id TEXT PRIMARY KEY REFERENCES jobs(id) ON DELETE CASCADE,
  request TEXT NOT NULL
);
CREATE TABLE search_tracks (
  job_id TEXT NOT NULL REFERENCES searches(job_id) ON DELETE CASCADE,
  track_id TEXT NOT NULL,
  revision INTEGER NOT NULL,
  searched INTEGER NOT NULL DEFAULT 0,
  results TEXT,
  sources TEXT,
  PRIMARY KEY(job_id,track_id)
) WITHOUT ROWID;
CREATE INDEX next_search_track ON search_tracks(job_id,searched,track_id);
