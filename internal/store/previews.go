package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"willem/internal/changes"
	"willem/internal/jobs"
	"willem/internal/library"
)

func (s *Store) CreatePreview(ctx context.Context, input changes.PreviewRequest, occupied changes.Occupied) (changes.Preview, error) {
	var preview changes.Preview
	if input.ScopeID == "" || (input.Operation != changes.Move && input.Operation != changes.LibraryEdit) {
		return preview, library.ErrInvalid
	}
	settings, err := s.Settings(ctx)
	if err != nil {
		return preview, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return preview, err
	}
	defer tx.Rollback()
	if _, err = scopeQuery(ctx, tx, input.ScopeID); err != nil {
		return preview, err
	}
	current, err := generation(ctx, tx)
	if err != nil {
		return preview, err
	}
	id := newID()
	if _, err = tx.ExecContext(ctx, "DELETE FROM previews WHERE created_at < ?", time.Now().Add(-24*time.Hour).Unix()); err != nil {
		return preview, err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO previews(id,scope_id,operation,version,generation,created_at) VALUES(?,?,?,?,?,?)", id, input.ScopeID, input.Operation, 1, current, time.Now().Unix()); err != nil {
		return preview, err
	}
	var last string
	for {
		rows, err := tracksFromRows(tx.QueryContext(ctx, "SELECT "+trackSelection+" FROM tracks WHERE id>? AND id IN (SELECT track_id FROM selection_tracks WHERE selection_id=?) ORDER BY id LIMIT 100", last, input.ScopeID))
		if err != nil {
			return preview, err
		}
		for _, track := range rows {
			draft, err := readDraft(ctx, tx, track.ID)
			if err != nil {
				return preview, err
			}
			item, err := previewItem(track, draft, input.Operation, settings.Pattern, "", occupied)
			if err != nil {
				return preview, err
			}
			if err = putPreviewItem(ctx, tx, id, item); err != nil {
				return preview, err
			}
			last = track.ID
		}
		if len(rows) < 100 {
			break
		}
	}
	if err = tx.Commit(); err != nil {
		return preview, err
	}
	return s.Preview(ctx, id, 0, 30)
}

func previewItem(track library.Track, draft library.Draft, operation, pattern, filename string, occupied changes.Occupied) (changes.Item, error) {
	item := changes.BuildItem(track, draft, operation, pattern, filename)
	if (item.Ready() || item.NeedsApproval()) && (item.After.Root != track.Root || item.After.RelativePath != track.RelativePath) {
		exists, err := occupied(item.After.RelativePath)
		if err != nil {
			return item, err
		}
		if exists {
			item.AddCollision()
		}
	}
	return item, nil
}

func putPreviewItem(ctx context.Context, tx *sql.Tx, id string, item changes.Item) error {
	status := "blocked"
	if item.Ready() {
		status = "ready"
	} else if item.NeedsApproval() {
		status = "approval"
	}
	content, err := json.Marshal(item)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO preview_items(preview_id,track_id,destination,status,bulk_approvable,content) VALUES(?,?,?,?,?,?)
		ON CONFLICT(preview_id,track_id) DO UPDATE SET destination=excluded.destination,status=excluded.status,
		bulk_approvable=excluded.bulk_approvable,content=excluded.content`, id, item.ID, item.After.RelativePath, status, item.BulkApprovable(), string(content))
	return err
}

func previewVersion(ctx context.Context, tx *sql.Tx, id string) (operation string, version, index int64, err error) {
	err = tx.QueryRowContext(ctx, "SELECT operation,version,generation FROM previews WHERE id=?", id).Scan(&operation, &version, &index)
	if errors.Is(err, sql.ErrNoRows) {
		err = library.ErrNotFound
	}
	return
}

const previewCollisions = `EXISTS(SELECT 1 FROM preview_items duplicate WHERE duplicate.preview_id=items.preview_id
	AND duplicate.destination=items.destination AND duplicate.track_id<>items.track_id AND duplicate.status<>'blocked')`

func (s *Store) Preview(ctx context.Context, id string, offset, limit int) (changes.Preview, error) {
	preview := changes.Preview{ID: id, Items: []changes.Item{}}
	if offset < 0 {
		return preview, library.ErrInvalid
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return preview, err
	}
	defer tx.Rollback()
	preview.Operation, preview.Version, _, err = previewVersion(ctx, tx, id)
	if err != nil {
		return preview, err
	}
	err = tx.QueryRowContext(ctx, `SELECT count(*),
		COALESCE(sum(status='ready' AND NOT `+previewCollisions+`),0),
		COALESCE(sum(status='approval' AND NOT `+previewCollisions+`),0),
		COALESCE(sum(bulk_approvable AND NOT `+previewCollisions+`),0)
		FROM preview_items items WHERE preview_id=?`, id).Scan(&preview.Total, &preview.Ready, &preview.NeedsApproval, &preview.BulkApprovable)
	if err != nil {
		return preview, err
	}
	preview.Blocked = preview.Total - preview.Ready - preview.NeedsApproval
	rows, err := tx.QueryContext(ctx, `SELECT content,`+previewCollisions+` FROM preview_items items WHERE preview_id=? ORDER BY track_id LIMIT ? OFFSET ?`, id, pageLimit(limit), offset)
	if err != nil {
		return preview, err
	}
	defer rows.Close()
	for rows.Next() {
		var raw string
		var collision bool
		if err = rows.Scan(&raw, &collision); err != nil {
			return preview, err
		}
		var item changes.Item
		if err = json.Unmarshal([]byte(raw), &item); err != nil {
			return preview, err
		}
		if collision {
			item.AddCollision()
		}
		preview.Items = append(preview.Items, item)
	}
	return preview, rows.Err()
}

func (s *Store) NextPreviewApproval(ctx context.Context, id, after string) (track string, index int, err error) {
	err = s.db.QueryRowContext(ctx, `WITH next AS (
		SELECT preview_id,track_id FROM preview_items items
		WHERE preview_id=? AND status='approval' AND NOT `+previewCollisions+`
		ORDER BY track_id<=?,track_id LIMIT 1
	)
	SELECT track_id,(SELECT count(*) FROM preview_items prior WHERE prior.preview_id=next.preview_id AND prior.track_id<next.track_id)
	FROM next`, id, after).Scan(&track, &index)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	return track, index, err
}

func (s *Store) RenamePreview(ctx context.Context, id, trackID, filename string, occupied changes.Occupied) error {
	settings, err := s.Settings(ctx)
	if err != nil {
		return err
	}
	return s.updatePreview(ctx, id, func(tx *sql.Tx, operation string) error {
		var raw string
		err := tx.QueryRowContext(ctx, "SELECT content FROM preview_items WHERE preview_id=? AND track_id=?", id, trackID).Scan(&raw)
		if errors.Is(err, sql.ErrNoRows) {
			return library.ErrNotFound
		}
		if err != nil {
			return err
		}
		var previous changes.Item
		if err = json.Unmarshal([]byte(raw), &previous); err != nil {
			return err
		}
		previous.Before.Stamp = previous.Stamp
		item, err := previewItem(previous.Before, previous.Draft, operation, settings.Pattern, filename, occupied)
		if err != nil {
			return err
		}
		return putPreviewItem(ctx, tx, id, item)
	})
}

func (s *Store) ApprovePreview(ctx context.Context, id, trackID string, occupied changes.Occupied) error {
	settings, err := s.Settings(ctx)
	if err != nil {
		return err
	}
	return s.updatePreview(ctx, id, func(tx *sql.Tx, operation string) error {
		if operation != changes.Move {
			return library.ErrInvalid
		}
		filter := "bulk_approvable=1"
		args := []any{id}
		if trackID != "" {
			filter = "track_id=? AND status='approval'"
			args = append(args, trackID)
		}
		var last string
		for {
			params := append(append([]any{}, args...), last)
			rows, err := tx.QueryContext(ctx, `SELECT content FROM preview_items items WHERE preview_id=? AND `+filter+` AND track_id>? AND NOT `+previewCollisions+` ORDER BY track_id LIMIT 100`, params...)
			if err != nil {
				return err
			}
			var picked []changes.Item
			for rows.Next() {
				var raw string
				if err = rows.Scan(&raw); err != nil {
					rows.Close()
					return err
				}
				var item changes.Item
				if err = json.Unmarshal([]byte(raw), &item); err != nil {
					rows.Close()
					return err
				}
				picked = append(picked, item)
			}
			err = rows.Err()
			rows.Close()
			if err != nil {
				return err
			}
			for _, item := range picked {
				last = item.ID
				item.Before.Stamp = item.Stamp
				checked, err := previewItem(item.Before, item.Draft, operation, settings.Pattern, item.Filename, occupied)
				if err != nil {
					return err
				}
				if checked.NeedsApproval() {
					checked.Draft.ApprovedRevision = checked.Before.Revision
					checked.Draft.Version++
					if err = saveDraft(ctx, tx, checked.Draft); err != nil {
						return err
					}
					checked, err = previewItem(checked.Before, checked.Draft, operation, settings.Pattern, checked.Filename, occupied)
					if err != nil {
						return err
					}
				}
				if err = putPreviewItem(ctx, tx, id, checked); err != nil {
					return err
				}
			}
			if len(picked) < 100 {
				break
			}
		}
		return advanceGeneration(ctx, tx)
	})
}

func (s *Store) updatePreview(ctx context.Context, id string, work func(*sql.Tx, string) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	operation, _, before, err := previewVersion(ctx, tx, id)
	if err != nil {
		return err
	}
	current, err := generation(ctx, tx)
	if err != nil {
		return err
	}
	if before != current {
		return library.ErrStale
	}
	if err = work(tx, operation); err != nil {
		return err
	}
	current, err = generation(ctx, tx)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "UPDATE previews SET version=version+1,generation=? WHERE id=?", current, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) ConfirmPreview(ctx context.Context, id string, expected int64) (jobs.Job, error) {
	var job jobs.Job
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return job, err
	}
	defer tx.Rollback()
	operation, version, index, err := previewVersion(ctx, tx, id)
	if err != nil {
		return job, err
	}
	current, err := generation(ctx, tx)
	if err != nil {
		return job, err
	}
	if expected != version || current != index {
		return job, library.ErrStale
	}
	var existing string
	err = tx.QueryRowContext(ctx, "SELECT job_id FROM batches WHERE preview_id=?", id).Scan(&existing)
	if err == nil {
		return readJob(tx.QueryRowContext(ctx, "SELECT "+jobColumns+" FROM jobs WHERE id=?", existing))
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return job, err
	}
	var active int
	if err = tx.QueryRowContext(ctx, "SELECT count(*) FROM batches WHERE completed_at IS NULL OR undo_status IN('running','partial')").Scan(&active); err != nil {
		return job, err
	}
	if active > 0 {
		return job, changes.ErrWorkerBusy
	}
	job = jobs.Job{ID: newID(), Kind: "changes", Status: "queued"}
	if _, err = tx.ExecContext(ctx, "INSERT INTO jobs(id,kind,status,created_at) VALUES(?,?,?,?)", job.ID, job.Kind, job.Status, time.Now().Unix()); err != nil {
		return job, err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO batches(job_id,preview_id,operation) VALUES(?,?,?)", job.ID, id, operation); err != nil {
		return job, err
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO batch_items(job_id,track_id,content)
		SELECT ?,track_id,content FROM preview_items items WHERE preview_id=? AND status='ready' AND NOT `+previewCollisions, job.ID, id)
	if err != nil {
		return job, err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return job, err
	}
	if count == 0 {
		return job, library.ErrInvalid
	}
	job.Total = int(count)
	if _, err = tx.ExecContext(ctx, "UPDATE jobs SET total=? WHERE id=?", job.Total, job.ID); err != nil {
		return job, err
	}
	return job, tx.Commit()
}
