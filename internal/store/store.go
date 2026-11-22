package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"

	_ "modernc.org/sqlite"

	"willem/internal/library"
)

//go:embed migrations/*.sql
var migrations embed.FS

type Store struct {
	db    *sql.DB
	roots library.Roots
}

func Open(path string) (*Store, error) {
	return OpenWithRoots(path, library.Roots{})
}

func OpenWithRoots(path string, roots library.Roots) (*Store, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	dsn := url.URL{Scheme: "file", Path: absolute}
	dsn.RawQuery = "_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=cache_size(-8192)"
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(2)
	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		db.Close()
		return nil, err
	}
	store := &Store{db: db, roots: roots}
	if err := store.migrate(context.Background()); err != nil {
		db.Close()
		return nil, err
	}
	return store, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrate(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var version int
	if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	files, err := fs.ReadDir(migrations, "migrations")
	if err != nil {
		return err
	}
	if version > len(files) {
		return errors.New("database version is newer than this application")
	}
	for i, file := range files {
		number, _, _ := strings.Cut(file.Name(), "_")
		id, err := strconv.Atoi(number)
		if err != nil || id != i+1 {
			return fmt.Errorf("invalid migration sequence at %s", file.Name())
		}
		if id <= version {
			continue
		}
		migration, err := migrations.ReadFile("migrations/" + file.Name())
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, string(migration)); err != nil {
			return fmt.Errorf("migration %s: %w", file.Name(), err)
		}
		if _, err := tx.ExecContext(ctx, "PRAGMA user_version="+strconv.Itoa(id)); err != nil {
			return err
		}
	}
	return tx.Commit()
}
