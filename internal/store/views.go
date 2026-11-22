package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"willem/internal/audio"
	"willem/internal/library"
)

func (s *Store) Views(ctx context.Context) ([]library.SavedView, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id,name,filter FROM saved_views ORDER BY name COLLATE NOCASE,id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	views := []library.SavedView{}
	for rows.Next() {
		var view library.SavedView
		var filter string
		if err = rows.Scan(&view.ID, &view.Name, &filter); err != nil {
			return nil, err
		}
		if err = json.Unmarshal([]byte(filter), &view.Query); err != nil {
			return nil, err
		}
		views = append(views, view)
	}
	return views, rows.Err()
}

func (s *Store) SaveView(ctx context.Context, view library.SavedView) (library.SavedView, error) {
	view.Name = strings.TrimSpace(view.Name)
	if !view.Query.Valid() || view.Name == "" || len(view.Name) > 100 {
		return view, library.ErrInvalid
	}
	filter, err := json.Marshal(view.Query)
	if err != nil {
		return view, err
	}
	if view.ID == "" {
		view.ID = newID()
		result, err := s.db.ExecContext(ctx, "INSERT INTO saved_views(id,name,filter) SELECT ?,?,? WHERE (SELECT count(*) FROM saved_views)<100", view.ID, view.Name, string(filter))
		if err != nil {
			return view, err
		}
		count, err := result.RowsAffected()
		if err == nil && count == 0 {
			err = library.ErrInvalid
		}
		return view, err
	}
	result, err := s.db.ExecContext(ctx, "UPDATE saved_views SET name=?,filter=? WHERE id=?", view.Name, string(filter), view.ID)
	if err != nil {
		return view, err
	}
	count, err := result.RowsAffected()
	if err == nil && count == 0 {
		err = library.ErrNotFound
	}
	return view, err
}

func (s *Store) DeleteView(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM saved_views WHERE id=?", id)
	return err
}

func (s *Store) Settings(ctx context.Context) (library.Settings, error) {
	settings := library.DefaultSettings
	settings.Providers = slices.Clone(settings.Providers)
	var content string
	err := s.db.QueryRowContext(ctx, "SELECT content FROM settings WHERE slot=1").Scan(&content)
	if errors.Is(err, sql.ErrNoRows) {
		return settings, nil
	}
	if err != nil {
		return settings, err
	}
	return settings, json.Unmarshal([]byte(content), &settings)
}

func (s *Store) SaveSettings(ctx context.Context, settings library.Settings) error {
	if settings.DownloadedCoverMaxPixels == 0 {
		settings.DownloadedCoverMaxPixels = library.DefaultSettings.DownloadedCoverMaxPixels
	}
	if settings.DownloadedCoverMaxBytes == 0 {
		settings.DownloadedCoverMaxBytes = library.DefaultSettings.DownloadedCoverMaxBytes
	}
	if !library.ValidPattern(settings.Pattern) || settings.DownloadedCoverMaxPixels < 1 || settings.DownloadedCoverMaxPixels > audio.MaxArtworkSide ||
		settings.DownloadedCoverMaxBytes < 1024 || settings.DownloadedCoverMaxBytes > audio.MaxArtworkBytes {
		return library.ErrInvalid
	}
	seen := map[string]bool{}
	for _, provider := range settings.Providers {
		if !strings.Contains("|MusicBrainz|Spotify|Deezer|Discogs|", "|"+provider+"|") || provider == "" || strings.ContainsRune(provider, '|') || seen[provider] {
			return library.ErrInvalid
		}
		seen[provider] = true
	}
	content, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var oldPattern string
	err = tx.QueryRowContext(ctx, "SELECT COALESCE((SELECT content->>'$.pattern' FROM settings WHERE slot=1), ?)", library.DefaultSettings.Pattern).Scan(&oldPattern)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO settings(slot,content) VALUES(1,?) ON CONFLICT(slot) DO UPDATE SET content=excluded.content", string(content)); err != nil {
		return err
	}
	if settings.Pattern != oldPattern {
		if err = advanceGeneration(ctx, tx); err != nil {
			return err
		}
	}
	return tx.Commit()
}
