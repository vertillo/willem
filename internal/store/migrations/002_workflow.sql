CREATE TABLE drafts (
  track_id TEXT PRIMARY KEY REFERENCES tracks(id) ON DELETE CASCADE,
  base_revision INTEGER NOT NULL,
  status TEXT NOT NULL DEFAULT '',
  provider TEXT NOT NULL DEFAULT '',
  score REAL,
  content TEXT NOT NULL
);
CREATE TABLE selections (
  id TEXT PRIMARY KEY,
  root TEXT NOT NULL,
  filter TEXT NOT NULL,
  modified_at INTEGER NOT NULL
);
CREATE TABLE selection_tracks (
  selection_id TEXT NOT NULL REFERENCES selections(id) ON DELETE CASCADE,
  track_id TEXT NOT NULL REFERENCES tracks(id) ON DELETE CASCADE,
  PRIMARY KEY(selection_id, track_id)
) WITHOUT ROWID;
CREATE TABLE saved_views (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  filter TEXT NOT NULL
);
CREATE TABLE settings (
  slot INTEGER PRIMARY KEY CHECK(slot = 1),
  content TEXT NOT NULL
);
