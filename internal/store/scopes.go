package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"willem/internal/library"
)

func newID() string {
	data := make([]byte, 16)
	rand.Read(data)
	return hex.EncodeToString(data)
}

func (s *Store) CreateScope(ctx context.Context, selection library.Selection) (library.Scope, error) {
	if !selection.Query.Valid() || len(selection.IDs) > 1000 || (selection.FromScope != "" && (selection.All || len(selection.IDs) > 0)) {
		return library.Scope{}, library.ErrInvalid
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return library.Scope{}, err
	}
	defer tx.Rollback()
	id := newID()
	filter, err := json.Marshal(selection.Query)
	if err != nil {
		return library.Scope{}, err
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM selections WHERE modified_at < ?", time.Now().Add(-7*24*time.Hour).Unix()); err != nil {
		return library.Scope{}, err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO selections(id,root,filter,modified_at) VALUES(?,?,?,?)", id, selection.Query.View, string(filter), time.Now().Unix()); err != nil {
		return library.Scope{}, err
	}
	if selection.FromScope != "" {
		original, err := scopeQuery(ctx, tx, selection.FromScope)
		if err != nil {
			return library.Scope{}, err
		}
		if original.View != selection.Query.View {
			return library.Scope{}, library.ErrInvalid
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO selection_tracks(selection_id,track_id) SELECT ?,track_id FROM selection_tracks WHERE selection_id=?", id, selection.FromScope); err != nil {
			return library.Scope{}, err
		}
	}
	if selection.All {
		condition, args := s.sqlFilter(selection.Query)
		if _, err = tx.ExecContext(ctx, "INSERT INTO selection_tracks(selection_id,track_id) SELECT ?,id FROM tracks WHERE "+condition, append([]any{id}, args...)...); err != nil {
			return library.Scope{}, err
		}
	}
	for _, track := range selection.IDs {
		if err = includeTrack(ctx, tx, id, selection.Query.View, track); err != nil {
			return library.Scope{}, err
		}
	}
	scope, err := s.scopeStats(ctx, tx, id, selection.Query)
	if err != nil {
		return scope, err
	}
	return scope, tx.Commit()
}

func (s *Store) CreateGroupScope(ctx context.Context, trackID, kind string) (library.Scope, error) {
	if kind != "album" && kind != "folder" {
		return library.Scope{}, library.ErrInvalid
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return library.Scope{}, err
	}
	defer tx.Rollback()
	track, found, err := readTrack(tx.QueryRowContext(ctx, "SELECT "+s.trackSelection()+" FROM tracks WHERE id=?", trackID))
	if err != nil {
		return library.Scope{}, err
	}
	if !found {
		return library.Scope{}, library.ErrNotFound
	}
	query := library.Query{View: track.Root}
	filter, err := json.Marshal(query)
	if err != nil {
		return library.Scope{}, err
	}
	id := newID()
	if _, err = tx.ExecContext(ctx, "INSERT INTO selections(id,root,filter,modified_at) VALUES(?,?,?,?)", id, track.Root, string(filter), time.Now().Unix()); err != nil {
		return library.Scope{}, err
	}
	condition, args, err := relatedFilter(track, kind)
	if err != nil {
		return library.Scope{}, err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO selection_tracks(selection_id,track_id) SELECT ?,id FROM tracks WHERE "+condition, append([]any{id}, args...)...); err != nil {
		return library.Scope{}, err
	}
	scope, err := s.scopeStats(ctx, tx, id, query)
	if err != nil {
		return scope, err
	}
	return scope, tx.Commit()
}

func includeTrack(ctx context.Context, tx *sql.Tx, scope, root, track string) error {
	_, err := tx.ExecContext(ctx, "INSERT OR IGNORE INTO selection_tracks(selection_id,track_id) SELECT ?,id FROM tracks WHERE id=? AND root=?", scope, track, root)
	return err
}

func scopeQuery(ctx context.Context, tx *sql.Tx, id string) (library.Query, error) {
	var q library.Query
	var filter string
	err := tx.QueryRowContext(ctx, "SELECT filter FROM selections WHERE id=?", id).Scan(&filter)
	if errors.Is(err, sql.ErrNoRows) {
		return q, library.ErrNotFound
	}
	if err != nil {
		return q, err
	}
	return q, json.Unmarshal([]byte(filter), &q)
}

func (s *Store) scopeStats(ctx context.Context, tx *sql.Tx, id string, q library.Query) (library.Scope, error) {
	scope := library.Scope{ID: id}
	var inFilter int
	condition, args := s.sqlFilter(q)
	err := tx.QueryRowContext(ctx, "SELECT count(*),COALESCE(sum(CASE WHEN "+condition+" THEN 1 ELSE 0 END),0) FROM tracks WHERE id IN (SELECT track_id FROM selection_tracks WHERE selection_id=?)", append(args, id)...).Scan(&scope.Selected, &inFilter)
	if err != nil {
		return scope, err
	}
	scope.OutsideFilter = scope.Selected - inFilter
	scope.Generation, err = generation(ctx, tx)
	return scope, err
}

func (s *Store) Scope(ctx context.Context, id string) (library.Scope, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return library.Scope{}, err
	}
	defer tx.Rollback()
	query, err := scopeQuery(ctx, tx, id)
	if err != nil {
		return library.Scope{}, err
	}
	return s.scopeStats(ctx, tx, id, query)
}

func (s *Store) EditScope(ctx context.Context, id string, edit library.ScopeEdit) (library.Scope, error) {
	if len(edit.Include)+len(edit.Exclude) > 1000 || (edit.SelectMatching != nil && edit.Filter == nil) {
		return library.Scope{}, library.ErrInvalid
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return library.Scope{}, err
	}
	defer tx.Rollback()
	query, err := scopeQuery(ctx, tx, id)
	if err != nil {
		return library.Scope{}, err
	}
	if edit.Filter != nil {
		if !edit.Filter.Valid() || edit.Filter.View != query.View {
			return library.Scope{}, library.ErrInvalid
		}
		query = *edit.Filter
	}
	membershipChanged := len(edit.Include)+len(edit.Exclude) > 0
	if edit.SelectMatching != nil {
		condition, args := s.sqlFilter(query)
		command := "DELETE FROM selection_tracks WHERE selection_id=? AND track_id IN (SELECT id FROM tracks WHERE " + condition + ")"
		if *edit.SelectMatching {
			command = "INSERT OR IGNORE INTO selection_tracks(selection_id,track_id) SELECT ?,id FROM tracks WHERE " + condition
		}
		res, err := tx.ExecContext(ctx, command, append([]any{id}, args...)...)
		if err != nil {
			return library.Scope{}, err
		}
		changed, err := res.RowsAffected()
		if err != nil {
			return library.Scope{}, err
		}
		membershipChanged = membershipChanged || changed > 0
	}
	for _, track := range edit.Include {
		if err = includeTrack(ctx, tx, id, query.View, track); err != nil {
			return library.Scope{}, err
		}
	}
	for _, track := range edit.Exclude {
		if _, err = tx.ExecContext(ctx, "DELETE FROM selection_tracks WHERE selection_id=? AND track_id=?", id, track); err != nil {
			return library.Scope{}, err
		}
	}
	filter, err := json.Marshal(query)
	if err != nil {
		return library.Scope{}, err
	}
	if _, err = tx.ExecContext(ctx, "UPDATE selections SET filter=?,modified_at=? WHERE id=?", string(filter), time.Now().Unix(), id); err != nil {
		return library.Scope{}, err
	}
	if membershipChanged {
		if err = advanceGeneration(ctx, tx); err != nil {
			return library.Scope{}, err
		}
	}
	scope, err := s.scopeStats(ctx, tx, id, query)
	if err != nil {
		return scope, err
	}
	return scope, tx.Commit()
}

func (s *Store) ScopeTracks(ctx context.Context, id string, offset, limit int) (library.Page, error) {
	page := library.Page{}
	if offset < 0 {
		return page, library.ErrInvalid
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return page, err
	}
	defer tx.Rollback()
	query, err := scopeQuery(ctx, tx, id)
	if err != nil {
		return page, err
	}
	stats, err := s.scopeStats(ctx, tx, id, query)
	if err != nil {
		return page, err
	}
	page.Total, page.Generation = stats.Selected, stats.Generation
	page.Items, err = tracksFromRows(tx.QueryContext(ctx, "SELECT "+s.trackSelection()+" FROM tracks WHERE id IN (SELECT track_id FROM selection_tracks WHERE selection_id=?) ORDER BY "+s.sortTracks(query)+" LIMIT ? OFFSET ?", id, pageLimit(limit), offset))
	return page, err
}

func (s *Store) FreezeScope(ctx context.Context, id string, expected int64, visit func(library.TrackRevision) error) error {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	query, err := scopeQuery(ctx, tx, id)
	if err != nil {
		return err
	}
	current, err := generation(ctx, tx)
	if err != nil {
		return err
	}
	if current != expected {
		return library.ErrStale
	}
	rows, err := tx.QueryContext(ctx, "SELECT id,revision FROM tracks WHERE id IN (SELECT track_id FROM selection_tracks WHERE selection_id=?) ORDER BY "+s.sortTracks(query), id)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var item library.TrackRevision
		if err := rows.Scan(&item.ID, &item.Revision); err != nil {
			return err
		}
		if err := visit(item); err != nil {
			return err
		}
	}
	return rows.Err()
}

func (s *Store) ScopeMembership(ctx context.Context, id string, tracks []string) ([]string, error) {
	if len(tracks) > 100 {
		return nil, library.ErrInvalid
	}
	keys, err := json.Marshal(tracks)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, "SELECT track_id FROM selection_tracks WHERE selection_id=? AND track_id IN (SELECT value FROM json_each(?))", id, string(keys))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []string{}
	for rows.Next() {
		var track string
		if err = rows.Scan(&track); err != nil {
			return nil, err
		}
		result = append(result, track)
	}
	return result, rows.Err()
}

func (s *Store) ScopePosition(ctx context.Context, id, trackID string) (int, int, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback()
	query, err := scopeQuery(ctx, tx, id)
	if err != nil {
		return 0, 0, err
	}
	var position, total int
	err = tx.QueryRowContext(ctx, "SELECT position,total FROM (SELECT id,row_number() OVER (ORDER BY "+s.sortTracks(query)+")-1 AS position,count(*) OVER () AS total FROM tracks WHERE id IN (SELECT track_id FROM selection_tracks WHERE selection_id=?)) WHERE id=?", id, trackID).Scan(&position, &total)
	if errors.Is(err, sql.ErrNoRows) {
		err = library.ErrNotFound
	}
	return position, total, err
}
