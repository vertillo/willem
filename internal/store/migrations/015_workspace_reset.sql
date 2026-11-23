CREATE TABLE workspace_reset (
  slot INTEGER PRIMARY KEY CHECK(slot=1),
  generation INTEGER NOT NULL,
  phase TEXT NOT NULL CHECK(phase IN ('idle','cleaning','cleanup_failed','complete')),
  scan_job_id TEXT NOT NULL
);
INSERT INTO workspace_reset VALUES(1,0,'idle','');
