CREATE TABLE tracks (
  id TEXT PRIMARY KEY,
  root TEXT NOT NULL CHECK(root IN ('inbox', 'library')),
  relative_path TEXT NOT NULL,
  revision INTEGER NOT NULL CHECK(revision > 0),
  format TEXT NOT NULL,
  tags TEXT NOT NULL,
  duration_ms INTEGER NOT NULL,
  cover_id TEXT NOT NULL,
  writable INTEGER NOT NULL,
  arrived_at TEXT NOT NULL,
  finalized_at TEXT,
  probe_error TEXT NOT NULL,
  size INTEGER NOT NULL,
  modified_ns INTEGER NOT NULL,
  device INTEGER NOT NULL,
  inode INTEGER NOT NULL,
  UNIQUE(root, relative_path)
);
CREATE TABLE library_state (
  slot INTEGER PRIMARY KEY CHECK(slot = 1),
  generation INTEGER NOT NULL
);
INSERT INTO library_state(slot, generation) VALUES (1, 0);
