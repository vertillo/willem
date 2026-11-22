package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"willem/internal/library"
)

const trackColumns = "id, root, relative_path, revision, format, tags, duration_ms, cover_id, writable, arrived_at, finalized_at, probe_error, size, modified_ns, device, inode, file_digest"

const approvalStatus = "CASE WHEN EXISTS(SELECT 1 FROM drafts WHERE track_id=tracks.id AND base_revision=tracks.revision AND content->>'$.approvedRevision'=tracks.revision) THEN 'ready' ELSE 'review' END"
const rawTrackSelection = trackColumns + ", '', ''"

func (s *Store) trackSelection() string {
	return trackColumns + ", " + approvalStatus + ", " + s.reviewIssueSQL()
}

type trackScanner interface{ Scan(...any) error }

func readTrack(row trackScanner) (library.Track, bool, error) {
	var track library.Track
	var encoded, arrived string
	var finalized sql.NullString
	err := row.Scan(&track.ID, &track.Root, &track.RelativePath, &track.Revision, &track.Format, &encoded, &track.DurationMS, &track.CoverID, &track.Writable, &arrived, &finalized, &track.ProbeError, &track.Stamp.Size, &track.Stamp.ModifiedNS, &track.Stamp.Device, &track.Stamp.Inode, &track.FileDigest, &track.Status, &track.StatusReason)
	if errors.Is(err, sql.ErrNoRows) {
		return track, false, nil
	}
	if err != nil {
		return track, false, err
	}
	if track.StatusReason != "" {
		track.Status = "blocked"
	}
	if err := json.Unmarshal([]byte(encoded), &track.Tags); err != nil {
		return track, false, err
	}
	track.ArrivedAt, err = time.Parse(time.RFC3339Nano, arrived)
	if err != nil {
		return track, false, err
	}
	if finalized.Valid {
		value, err := time.Parse(time.RFC3339Nano, finalized.String)
		if err != nil {
			return track, false, err
		}
		track.FinalizedAt = &value
	}
	return track, true, nil
}

func (s *Store) TrackByPath(ctx context.Context, root, path string) (library.Track, bool, error) {
	return readTrack(s.db.QueryRowContext(ctx, "SELECT "+s.trackSelection()+" FROM tracks WHERE root=? AND relative_path=?", root, path))
}

func (s *Store) TrackByID(ctx context.Context, id string) (library.Track, bool, error) {
	return readTrack(s.db.QueryRowContext(ctx, "SELECT "+s.trackSelection()+" FROM tracks WHERE id=?", id))
}

type scanWriter struct {
	ctx     context.Context
	tx      *sql.Tx
	changed bool
}

func (s *Store) UpdateScan(ctx context.Context, scan func(library.ScanWriter) error) error {
	return s.UpdateScanRoot(ctx, "", scan)
}

func (s *Store) UpdateScanRoot(ctx context.Context, root string, scan func(library.ScanWriter) error) error {
	return s.updateTracks(ctx, root, true, scan)
}

func (s *Store) UpdateTrack(ctx context.Context, update func(library.ScanWriter) error) error {
	return s.updateTracks(ctx, "", false, update)
}

func (s *Store) updateTracks(ctx context.Context, root string, prune bool, scan func(library.ScanWriter) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "CREATE TEMP TABLE scan_seen (id TEXT PRIMARY KEY) WITHOUT ROWID"); err != nil {
		return err
	}
	work := &scanWriter{ctx: ctx, tx: tx}
	if err := scan(work); err != nil {
		return err
	}
	if prune {
		result, err := tx.ExecContext(ctx, "DELETE FROM tracks WHERE (? = '' OR root = ?) AND id NOT IN (SELECT id FROM scan_seen)", root, root)
		if err != nil {
			return err
		}
		removed, err := result.RowsAffected()
		if err != nil {
			return err
		}
		work.changed = work.changed || removed > 0
	}
	if work.changed {
		if _, err := tx.ExecContext(ctx, "UPDATE library_state SET generation=generation+1 WHERE slot=1"); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, "DROP TABLE scan_seen"); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *scanWriter) Existing(root, path string) (library.Track, bool, error) {
	return readTrack(s.tx.QueryRowContext(s.ctx, "SELECT "+rawTrackSelection+" FROM tracks WHERE root=? AND relative_path=?", root, path))
}

func (s *scanWriter) Keep(id string) error {
	_, err := s.tx.ExecContext(s.ctx, "INSERT INTO scan_seen(id) VALUES(?)", id)
	return err
}

func (s *scanWriter) Mark(track library.Track) error {
	tagBytes, err := json.Marshal(track.Tags)
	if err != nil {
		return err
	}
	var finalized any
	if track.FinalizedAt != nil {
		finalized = track.FinalizedAt.UTC().Format(time.RFC3339Nano)
	}
	_, err = s.tx.ExecContext(s.ctx, "INSERT INTO tracks ("+trackColumns+") VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) "+
		"ON CONFLICT(id) DO UPDATE SET revision=excluded.revision, format=excluded.format, tags=excluded.tags, "+
		"duration_ms=excluded.duration_ms, cover_id=excluded.cover_id, writable=excluded.writable, "+
		"probe_error=excluded.probe_error, size=excluded.size, modified_ns=excluded.modified_ns, device=excluded.device, inode=excluded.inode, file_digest=excluded.file_digest",
		track.ID, track.Root, track.RelativePath, track.Revision, track.Format, string(tagBytes), track.DurationMS, track.CoverID, track.Writable,
		track.ArrivedAt.UTC().Format(time.RFC3339Nano), finalized, track.ProbeError, track.Stamp.Size, track.Stamp.ModifiedNS, track.Stamp.Device, track.Stamp.Inode, track.FileDigest)
	if err != nil {
		return err
	}
	s.changed = true
	return s.Keep(track.ID)
}
