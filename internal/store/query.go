package store

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/hex"
	"encoding/json"
	"path"
	"strings"

	"modernc.org/sqlite"

	"willem/internal/changes"
	"willem/internal/library"
)

func init() {
	for name, transform := range map[string]func(string) string{
		"willem_lower":         strings.ToLower,
		"willem_duplicate_key": library.DuplicateKey,
		"willem_folder":        path.Dir,
		"willem_basename":      path.Base,
	} {
		sqlite.MustRegisterDeterministicScalarFunction(name, 1, func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
			text, _ := args[0].(string)
			return transform(text), nil
		})
	}
	sqlite.MustRegisterScalarFunction("willem_move_issue", 13, moveIssue)
}

func moveIssue(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
	path, _ := args[0].(string)
	tags, _ := args[1].(string)
	revision, _ := args[2].(int64)
	writable, _ := args[3].(int64)
	probeError, _ := args[4].(string)
	draftJSON, _ := args[5].(string)
	pattern, _ := args[6].(string)
	libraryRoot, _ := args[7].(string)
	inboxRoot, _ := args[8].(string)
	size, _ := args[9].(int64)
	mtime, _ := args[10].(int64)
	device, _ := args[11].(int64)
	inode, _ := args[12].(int64)

	track := library.Track{Root: "inbox", RelativePath: path, Revision: revision, Writable: writable != 0, ProbeError: probeError,
		Stamp: library.FileStamp{Size: size, ModifiedNS: mtime, Device: uint64(device), Inode: uint64(inode)}}
	if err := json.Unmarshal([]byte(tags), &track.Tags); err != nil {
		return nil, err
	}
	var draft library.Draft
	if draftJSON != "" {
		if err := json.Unmarshal([]byte(draftJSON), &draft); err != nil {
			return nil, err
		}
		draft.Rebase(revision)
	}
	var occupied changes.Occupied
	if libraryRoot != "" {
		occupied = func(path string) (bool, error) { return changes.DestinationOccupied(libraryRoot, path) }
	}
	item := changes.BuildPreviewItem(track, draft, changes.Move, pattern, "", occupied, inboxRoot)
	for _, issue := range item.Errors {
		if issue.Code != changes.ApprovalRequired {
			return issue.Message, nil
		}
	}
	return "", nil
}

func sqlText(value string) string {
	return "CAST(X'" + hex.EncodeToString([]byte(value)) + "' AS TEXT)"
}

func (s *Store) reviewIssueSQL() string {
	return "CASE WHEN root='inbox' THEN willem_move_issue(relative_path,tags,revision,writable,probe_error," +
		"(SELECT content FROM drafts WHERE track_id=tracks.id)," +
		"COALESCE((SELECT content->>'$.pattern' FROM settings WHERE slot=1)," + sqlText(library.DefaultSettings.Pattern) + ")," +
		sqlText(s.roots.Library) + "," + sqlText(s.roots.Inbox) + ",size,modified_ns,device,inode) ELSE '' END"
}

func (s *Store) reviewStatusSQL() string {
	return "CASE WHEN " + s.reviewIssueSQL() + "<>'' THEN 'blocked' ELSE " + approvalStatus + " END"
}

func (s *Store) sqlFilter(q library.Query) (string, []any) {
	clauses := []string{"root=?"}
	values := []any{q.View}
	add := func(clause string, value any) {
		clauses = append(clauses, clause)
		values = append(values, value)
	}
	if q.Format != "" && q.Format != "all" {
		add("format=?", q.Format)
	}
	if term := strings.ToLower(strings.TrimSpace(q.Search)); term != "" {
		add("instr(willem_lower(relative_path || ' ' || COALESCE(tags->>'$.title','') || ' ' || COALESCE(tags->>'$.artist','') || ' ' || COALESCE(tags->>'$.album','')),?)>0", term)
	}
	if q.MissingCover {
		clauses = append(clauses, "cover_id=''")
	}
	if q.View == "inbox" {
		status := s.reviewStatusSQL()
		if q.Status != "" && q.Status != "all" {
			add(status+"=?", q.Status)
		}
		if q.MoveIssues {
			clauses = append(clauses, "("+status+")='blocked'")
		}
		if q.MissingTags {
			clauses = append(clauses, "(trim(COALESCE(tags->>'$.title[0]',''))='' OR trim(COALESCE(tags->>'$.artist[0]',''))='' OR trim(COALESCE(tags->>'$.album[0]',''))='')")
		}
		if q.Folder != "" {
			add("instr(relative_path, ? || '/')=1", q.Folder)
		}
		if q.Provider != "" {
			add("(SELECT provider FROM drafts WHERE track_id=tracks.id AND base_revision=tracks.revision)=?", q.Provider)
		}
		if q.MinScore != nil {
			add("(SELECT score FROM drafts WHERE track_id=tracks.id AND base_revision=tracks.revision)>=?", *q.MinScore)
		}
		if q.MaxScore != nil {
			add("(SELECT score FROM drafts WHERE track_id=tracks.id AND base_revision=tracks.revision)<=?", *q.MaxScore)
		}
	} else {
		if q.Album != "" {
			add("tags->>'$.album[0]'=?", q.Album)
		}
		if q.Year != "" {
			add("tags->>'$.year[0]'=?", q.Year)
		}
		if q.Genre != "" {
			add("tags->>'$.genre[0]'=?", q.Genre)
		}
		if q.FinalizedFrom != "" {
			add("substr(finalized_at,1,10)>=?", q.FinalizedFrom)
		}
		if q.FinalizedTo != "" {
			add("substr(finalized_at,1,10)<=?", q.FinalizedTo)
		}
	}
	return strings.Join(clauses, " AND "), values
}

func (s *Store) sortTracks(q library.Query) string {
	key := q.Sort
	if key == "" {
		key = "title"
		if q.View == "inbox" {
			key = "arrival"
		}
	}
	column := "willem_lower(COALESCE(NULLIF(tags->>'$.title[0]', ''), willem_basename(relative_path)))"
	switch key {
	case "arrival":
		column = "arrived_at"
	case "review":
		return "CASE " + s.reviewStatusSQL() + " WHEN 'blocked' THEN 1 WHEN 'ready' THEN 2 ELSE 0 END, arrived_at DESC, id"
	case "status":
		column = s.reviewStatusSQL()
	case "artist", "album", "genre":
		column = "NULLIF(willem_lower(tags->>'$." + key + "[0]'), '')"
	case "year":
		column = "NULLIF(CAST(tags->>'$.year[0]' AS INTEGER), 0)"
	case "format":
		column = "NULLIF(format, '')"
	case "duration":
		column = "NULLIF(duration_ms, 0)"
	case "finalized":
		column = "finalized_at"
	}
	direction := " ASC"
	if q.Direction == "desc" || (q.Direction == "" && (key == "arrival" || key == "finalized")) {
		direction = " DESC"
	}
	return column + direction + " NULLS LAST, id"
}

func (s *Store) ListTracks(ctx context.Context, q library.Query, offset, limit int) (library.Page, error) {
	var page library.Page
	if !q.Valid() || offset < 0 {
		return page, library.ErrInvalid
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return page, err
	}
	defer tx.Rollback()
	filter, args := s.sqlFilter(q)
	if q.SelectedScope != "" {
		filter += " AND id IN (SELECT track_id FROM selection_tracks WHERE selection_id=?)"
		args = append(args, q.SelectedScope)
	}
	if page.Generation, err = generation(ctx, tx); err != nil {
		return page, err
	}
	if err = tx.QueryRowContext(ctx, "SELECT count(*) FROM tracks WHERE "+filter, args...).Scan(&page.Total); err != nil {
		return page, err
	}
	page.Items, err = tracksFromRows(tx.QueryContext(ctx, "SELECT "+s.trackSelection()+" FROM tracks WHERE "+filter+" ORDER BY "+s.sortTracks(q)+" LIMIT ? OFFSET ?", append(args, pageLimit(limit), offset)...))
	return page, err
}

func generation(ctx context.Context, tx *sql.Tx) (int64, error) {
	var value int64
	err := tx.QueryRowContext(ctx, "SELECT generation FROM library_state WHERE slot=1").Scan(&value)
	return value, err
}

func advanceGeneration(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, "UPDATE library_state SET generation=generation+1 WHERE slot=1")
	return err
}

func tracksFromRows(rows *sql.Rows, err error) ([]library.Track, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tracks := []library.Track{}
	for rows.Next() {
		track, _, err := readTrack(rows)
		if err != nil {
			return nil, err
		}
		tracks = append(tracks, track)
	}
	return tracks, rows.Err()
}

func pageLimit(limit int) int {
	if limit <= 0 {
		return 50
	}
	return min(limit, 100)
}

func (s *Store) Related(ctx context.Context, id, kind string, offset, limit int) ([]library.Track, error) {
	if offset < 0 {
		return nil, library.ErrInvalid
	}
	track, found, err := s.TrackByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, library.ErrNotFound
	}
	condition, args, err := relatedFilter(track, kind)
	if err != nil {
		return nil, err
	}
	return tracksFromRows(s.db.QueryContext(ctx, "SELECT "+s.trackSelection()+" FROM tracks WHERE "+condition+" ORDER BY id LIMIT ? OFFSET ?", append(args, pageLimit(limit), offset)...))
}

func relatedFilter(track library.Track, kind string) (string, []any, error) {
	var condition string
	var args []any
	first := func(key string) string {
		if values := track.Tags[key]; len(values) > 0 {
			return values[0]
		}
		return ""
	}
	switch kind {
	case "album":
		if first("album") == "" {
			return "0", nil, nil
		}
		artist := first("albumartist")
		if artist == "" {
			artist = first("artist")
		}
		condition = "root=? AND willem_lower(tags->>'$.album[0]')=? AND willem_lower(COALESCE(tags->>'$.albumartist[0]',tags->>'$.artist[0]'))=?"
		args = []any{track.Root, strings.ToLower(first("album")), strings.ToLower(artist)}
	case "folder":
		condition = "root=? AND willem_folder(relative_path)=?"
		args = []any{track.Root, path.Dir(track.RelativePath)}
	case "duplicates":
		title, artist := library.DuplicateKey(first("title")), library.DuplicateKey(first("artist"))
		if title == "" || artist == "" {
			return "0", nil, nil
		}
		condition = "id<>? AND willem_duplicate_key(tags->>'$.title[0]')=? AND willem_duplicate_key(tags->>'$.artist[0]')=?"
		args = []any{track.ID, title, artist}
	default:
		return "", nil, library.ErrInvalid
	}
	return condition, args, nil
}

func (s *Store) Facets(ctx context.Context, view string) (map[string][]string, error) {
	var fields map[string]string
	switch view {
	case "inbox":
		fields = map[string]string{"folder": "willem_folder(relative_path)"}
	case "library":
		fields = map[string]string{"album": "tags->>'$.album[0]'", "year": "tags->>'$.year[0]'", "genre": "tags->>'$.genre[0]'"}
	default:
		return nil, library.ErrInvalid
	}
	result := make(map[string][]string)
	for field, expression := range fields {
		rows, err := s.db.QueryContext(ctx, "SELECT DISTINCT "+expression+" AS value FROM tracks WHERE root=? AND value<>'' ORDER BY value LIMIT 100", view)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var value string
			if err = rows.Scan(&value); err != nil {
				rows.Close()
				return nil, err
			}
			if value != "." {
				result[field] = append(result[field], value)
			}
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return nil, err
		}
	}
	return result, nil
}
