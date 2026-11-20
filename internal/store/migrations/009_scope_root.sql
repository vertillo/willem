CREATE INDEX selection_tracks_by_track ON selection_tracks(track_id);

DELETE FROM selection_tracks
WHERE selection_id IN (
  SELECT id FROM selections WHERE root <> (SELECT root FROM tracks WHERE id = selection_tracks.track_id)
);

CREATE TRIGGER drop_scope_memberships_on_move
AFTER UPDATE OF root ON tracks
WHEN OLD.root <> NEW.root
BEGIN
  DELETE FROM selection_tracks
  WHERE track_id = NEW.id AND selection_id IN (SELECT id FROM selections WHERE root <> NEW.root);
END;
