package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"willem/internal/library"
)

type queryRower interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func readDraft(ctx context.Context, db queryRower, id string) (library.Draft, error) {
	var draft library.Draft
	var stored sql.NullString
	err := db.QueryRowContext(ctx, "SELECT revision,(SELECT content FROM drafts WHERE track_id=tracks.id) FROM tracks WHERE id=?", id).Scan(&draft.TrackRevision, &stored)
	if errors.Is(err, sql.ErrNoRows) {
		return draft, library.ErrNotFound
	}
	if err != nil {
		return draft, err
	}
	draft.TrackID = id
	draft.Set = library.Tags{}
	current := draft.TrackRevision
	if stored.Valid {
		if err = json.Unmarshal([]byte(stored.String), &draft); err != nil {
			return draft, err
		}
	}
	if draft.TrackRevision != current {
		draft.TrackRevision = current
		draft.CandidateID = ""
		draft.Provider = ""
		draft.Score = nil
		draft.ApprovedRevision = 0
	}
	return draft, nil
}

func (s *Store) GetDraft(ctx context.Context, id string) (library.Draft, error) {
	return readDraft(ctx, s.db, id)
}

func saveDraft(ctx context.Context, tx *sql.Tx, draft library.Draft) error {
	content, err := json.Marshal(draft)
	if err != nil {
		return err
	}
	status := ""
	if draft.ApprovedRevision == draft.TrackRevision {
		status = "ready"
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO drafts(track_id,base_revision,status,provider,score,content) VALUES(?,?,?,?,?,?)
		ON CONFLICT(track_id) DO UPDATE SET base_revision=excluded.base_revision,status=excluded.status,
		provider=excluded.provider,score=excluded.score,content=excluded.content`, draft.TrackID, draft.TrackRevision, status, draft.Provider, draft.Score, string(content))
	return err
}

func (s *Store) PatchDraft(ctx context.Context, id string, patch library.DraftPatch) (library.Draft, error) {
	var draft library.Draft
	if !patch.Valid() || patch.TrackRevision < 1 || patch.Version < 0 {
		return draft, library.ErrInvalid
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return draft, err
	}
	defer tx.Rollback()
	draft, err = readDraft(ctx, tx, id)
	if err != nil {
		return draft, err
	}
	if draft.TrackRevision != patch.TrackRevision || draft.Version != patch.Version {
		return draft, library.ErrStale
	}
	draft.Apply(patch)
	if err = saveDraft(ctx, tx, draft); err != nil {
		return draft, err
	}
	if err = advanceGeneration(ctx, tx); err != nil {
		return draft, err
	}
	return draft, tx.Commit()
}

func (s *Store) PatchScopeDrafts(ctx context.Context, id string, patch library.DraftPatch) (int, error) {
	if !patch.Valid() {
		return 0, library.ErrInvalid
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	if _, err = scopeQuery(ctx, tx, id); err != nil {
		return 0, err
	}
	if patch.Generation != nil {
		current, err := generation(ctx, tx)
		if err != nil {
			return 0, err
		}
		if current != *patch.Generation {
			return 0, library.ErrStale
		}
	}
	total := 0
	var last string
	for {
		rows, err := tx.QueryContext(ctx, "SELECT track_id FROM selection_tracks WHERE selection_id=? AND track_id>? ORDER BY track_id LIMIT 100", id, last)
		if err != nil {
			return 0, err
		}
		ids := make([]string, 0, 100)
		for rows.Next() {
			var trackID string
			if err = rows.Scan(&trackID); err != nil {
				rows.Close()
				return 0, err
			}
			ids = append(ids, trackID)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return 0, err
		}
		if len(ids) == 0 {
			break
		}
		for _, trackID := range ids {
			draft, err := readDraft(ctx, tx, trackID)
			if err != nil {
				return 0, err
			}
			draft.Apply(patch)
			if err = saveDraft(ctx, tx, draft); err != nil {
				return 0, err
			}
		}
		last = ids[len(ids)-1]
		total += len(ids)
	}
	if total > 0 {
		if err = advanceGeneration(ctx, tx); err != nil {
			return 0, err
		}
	}
	return total, tx.Commit()
}
