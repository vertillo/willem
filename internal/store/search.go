package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"willem/internal/jobs"
	"willem/internal/library"
	"willem/internal/matching"
)

func (s *Store) CreateSearch(ctx context.Context, request jobs.SearchRequest) (jobs.Job, error) {
	var job jobs.Job
	if request.ScopeID == "" || len(request.Query) > 500 || (request.Mode != "single" && request.Mode != "album") {
		return job, library.ErrInvalid
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return job, err
	}
	defer tx.Rollback()
	if _, err = scopeQuery(ctx, tx, request.ScopeID); err != nil {
		return job, err
	}
	current, err := generation(ctx, tx)
	if err != nil {
		return job, err
	}
	if request.Generation != current {
		return job, library.ErrStale
	}
	job = jobs.Job{ID: newID(), Kind: "search", Status: "queued"}
	if _, err = tx.ExecContext(ctx, "INSERT INTO jobs(id,kind,status,created_at) VALUES(?,?,?,?)", job.ID, job.Kind, job.Status, time.Now().Unix()); err != nil {
		return job, err
	}
	encoded, err := json.Marshal(request)
	if err != nil {
		return job, err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO searches(job_id,request) VALUES(?,?)", job.ID, string(encoded)); err != nil {
		return job, err
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO search_tracks(job_id,track_id,revision)
		SELECT ?,id,revision FROM tracks WHERE id IN(SELECT track_id FROM selection_tracks WHERE selection_id=?)`, job.ID, request.ScopeID)
	if err != nil {
		return job, err
	}
	total, err := result.RowsAffected()
	if err != nil {
		return job, err
	}
	if total == 0 || (request.SourceURL != "" && (total != 1 || request.Mode != "single" || request.Fingerprint)) {
		return job, library.ErrInvalid
	}
	job.Total = int(total)
	if _, err = tx.ExecContext(ctx, "UPDATE jobs SET total=? WHERE id=?", total, job.ID); err != nil {
		return job, err
	}
	return job, tx.Commit()
}

func (s *Store) SearchRequest(ctx context.Context, id string) (jobs.SearchRequest, error) {
	var request jobs.SearchRequest
	var encoded string
	err := s.db.QueryRowContext(ctx, "SELECT request FROM searches WHERE job_id=?", id).Scan(&encoded)
	if errors.Is(err, sql.ErrNoRows) {
		return request, library.ErrNotFound
	}
	if err != nil {
		return request, err
	}
	return request, json.Unmarshal([]byte(encoded), &request)
}

func (s *Store) NextSearchTrack(ctx context.Context, id string) (jobs.SearchEntry, bool, error) {
	var item jobs.SearchEntry
	err := s.db.QueryRowContext(ctx, "SELECT track_id,revision FROM search_tracks WHERE job_id=? AND searched=0 ORDER BY track_id LIMIT 1", id).Scan(&item.TrackID, &item.Revision)
	if errors.Is(err, sql.ErrNoRows) {
		return item, false, nil
	}
	return item, err == nil, err
}

type storedCandidate struct {
	matching.RankedCandidate
	ArtworkURL string `json:"artworkUrl,omitempty"`
}

func (s *Store) CompleteSearchTrack(ctx context.Context, id, track string, revision int64, ranked []matching.RankedCandidate, sources map[string]string) error {
	return s.CompleteSearchGroup(ctx, id, []jobs.SearchEntry{{TrackID: track, Revision: revision}}, [][]matching.RankedCandidate{ranked}, sources)
}

func (s *Store) CompleteSearchGroup(ctx context.Context, id string, entries []jobs.SearchEntry, all [][]matching.RankedCandidate, sources map[string]string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	status, err := json.Marshal(sources)
	if err != nil {
		return err
	}
	var count int64
	for i, entry := range entries {
		items := make([]storedCandidate, 0, len(all[i]))
		for _, row := range all[i] {
			row.Candidate.HasArtwork = row.Candidate.ArtworkURL != ""
			items = append(items, storedCandidate{RankedCandidate: row, ArtworkURL: row.Candidate.ArtworkURL})
		}
		encoded, err := json.Marshal(items)
		if err != nil {
			return err
		}
		update, err := tx.ExecContext(ctx, `UPDATE search_tracks SET searched=1,results=?,sources=?,searched_at=? WHERE job_id=? AND track_id=? AND revision=? AND searched=0`, string(encoded), string(status), time.Now().Unix(), id, entry.TrackID, entry.Revision)
		if err != nil {
			return err
		}
		n, err := update.RowsAffected()
		if err != nil {
			return err
		}
		count += n
	}
	if count > 0 {
		if _, err = tx.ExecContext(ctx, "UPDATE jobs SET completed=completed+? WHERE id=?", count, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) SearchResults(ctx context.Context, id, track string, offset, limit int) (jobs.SearchResult, error) {
	result := jobs.SearchResult{Items: []matching.RankedCandidate{}, Sources: map[string]string{}}
	if offset < 0 {
		return result, library.ErrInvalid
	}
	var encoded, sources sql.NullString
	err := s.db.QueryRowContext(ctx, "SELECT results,sources FROM search_tracks WHERE job_id=? AND track_id=?", id, track).Scan(&encoded, &sources)
	if errors.Is(err, sql.ErrNoRows) {
		return result, library.ErrNotFound
	}
	if err != nil || !encoded.Valid {
		return result, err
	}
	var stored []storedCandidate
	if err = json.Unmarshal([]byte(encoded.String), &stored); err != nil {
		return result, err
	}
	if sources.Valid {
		if err = json.Unmarshal([]byte(sources.String), &result.Sources); err != nil {
			return result, err
		}
	}
	result.Total = len(stored)
	start := min(offset, len(stored))
	for _, item := range stored[start:min(start+pageLimit(limit), len(stored))] {
		result.Items = append(result.Items, item.RankedCandidate)
	}
	return result, nil
}

func (s *Store) PickCandidate(ctx context.Context, track, id, key string, revision, version int64) (library.Draft, error) {
	var draft library.Draft
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return draft, err
	}
	defer tx.Rollback()
	draft, err = readDraft(ctx, tx, track)
	if err != nil {
		return draft, err
	}
	if draft.TrackRevision != revision || draft.Version != version {
		return draft, library.ErrStale
	}
	if err = draftWritable(ctx, tx, track); err != nil {
		return draft, err
	}
	var data sql.NullString
	err = tx.QueryRowContext(ctx, "SELECT results FROM search_tracks WHERE job_id=? AND track_id=? AND revision=? AND searched=1", id, track, revision).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return draft, library.ErrStale
	}
	if err != nil {
		return draft, err
	}
	if !data.Valid {
		return draft, library.ErrStale
	}
	var items []storedCandidate
	if err = json.Unmarshal([]byte(data.String), &items); err != nil {
		return draft, err
	}
	for _, item := range items {
		if item.Candidate.Key() != key {
			continue
		}
		artwork := draft.CatalogCover
		draft.CandidateID = key
		draft.CandidateJobID = id
		draft.Provider = item.Candidate.Source
		draft.Set = nil
		draft.Clear = nil
		draft.CoverID = nil
		draft.KeepOriginalCover = false
		draft.CatalogCover = nil
		if item.ArtworkURL != "" {
			if artwork != nil && artwork.ID != "" && artwork.URL == item.ArtworkURL {
				draft.CatalogCover = artwork
			} else {
				draft.CatalogCover = &library.CatalogCover{URL: item.ArtworkURL}
			}
		}
		draft.CandidateTags = library.Tags{}
		for field, values := range item.Candidate.Tags {
			if len(values) > 0 && strings.TrimSpace(values[0]) != "" {
				draft.CandidateTags[field] = values
			}
		}
		draft.CandidateDurationMS = item.Candidate.DurationMS
		score := 100 * (1 - item.Distance)
		draft.Score = &score
		draft.Version++
		draft.ApprovedRevision = 0
		if err = saveDraft(ctx, tx, draft); err != nil {
			return draft, err
		}
		if err = advanceGeneration(ctx, tx); err != nil {
			return draft, err
		}
		return draft, tx.Commit()
	}
	return draft, library.ErrNotFound
}

func (s *Store) SetCandidateArtwork(ctx context.Context, expected library.Draft, coverID, issue string) (library.Draft, error) {
	if expected.CatalogCover == nil {
		return library.Draft{}, library.ErrInvalid
	}
	return s.editDraft(ctx, expected.TrackID, expected.TrackRevision, expected.Version, func(draft *library.Draft) error {
		if draft.CandidateID != expected.CandidateID || draft.CandidateJobID != expected.CandidateJobID || draft.CatalogCover == nil ||
			draft.CatalogCover.ID != "" || draft.CatalogCover.Error != expected.CatalogCover.Error {
			return library.ErrStale
		}
		draft.CatalogCover.ID = coverID
		draft.CatalogCover.Error = issue
		draft.ApprovedRevision = 0
		return nil
	})
}

func (s *Store) SearchArtwork(ctx context.Context, id, track, key string) (string, error) {
	var data sql.NullString
	err := s.db.QueryRowContext(ctx, `SELECT st.results FROM search_tracks st JOIN tracks t ON t.id=st.track_id AND t.revision=st.revision
		WHERE st.job_id=? AND st.track_id=? AND st.searched=1`, id, track).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return "", library.ErrNotFound
	}
	if err != nil {
		return "", err
	}
	if !data.Valid {
		return "", library.ErrNotFound
	}
	var items []storedCandidate
	if err = json.Unmarshal([]byte(data.String), &items); err != nil {
		return "", err
	}
	for _, item := range items {
		if item.Candidate.Key() == key && item.ArtworkURL != "" {
			return item.ArtworkURL, nil
		}
	}
	return "", library.ErrNotFound
}

func (s *Store) LatestSearch(ctx context.Context, track string) (string, error) {
	var id string
	err := s.db.QueryRowContext(ctx, `SELECT st.job_id FROM search_tracks st JOIN tracks t ON t.id=st.track_id AND t.revision=st.revision
		JOIN jobs j ON j.id=st.job_id WHERE st.track_id=? ORDER BY j.created_at DESC,j.rowid DESC LIMIT 1`, track).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return id, err
}

func (s *Store) SearchGroup(ctx context.Context, id string, anchor library.Track) ([]jobs.SearchEntry, error) {
	album := firstValue(anchor.Tags["album"])
	if album == "" {
		return nil, nil
	}
	rows, err := s.db.QueryContext(ctx, `SELECT tracks.id,tracks.revision FROM search_tracks
		JOIN tracks ON tracks.id=search_tracks.track_id AND tracks.revision=search_tracks.revision
		WHERE job_id=? AND searched=0 AND root=? AND willem_folder(relative_path)=willem_folder(?)
		AND willem_lower(tags->>'$.album[0]')=willem_lower(?)
		ORDER BY CAST(tags->>'$.disc[0]' AS INTEGER),CAST(tags->>'$.track[0]' AS INTEGER),relative_path LIMIT 501`, id, anchor.Root, anchor.RelativePath, album)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var entries []jobs.SearchEntry
	for rows.Next() {
		var entry jobs.SearchEntry
		if err = rows.Scan(&entry.TrackID, &entry.Revision); err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, rows.Err()
}
func (s *Store) PruneSearchCache(ctx context.Context, before time.Time) error {
	_, err := s.db.ExecContext(ctx, "UPDATE search_tracks SET results=NULL,sources=NULL WHERE results IS NOT NULL AND searched_at<?", before.Unix())
	return err
}

func firstValue(values []string) string {
	if len(values) > 0 {
		return values[0]
	}
	return ""
}
