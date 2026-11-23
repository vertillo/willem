package library

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"willem/internal/audio"
)

var (
	ErrInvalid  = errors.New("invalid library request")
	ErrNotFound = errors.New("library resource not found")
	ErrStale    = errors.New("library data changed")
)

type Query struct {
	SelectedScope string   `json:"selectedScope,omitempty"`
	View          string   `json:"view"`
	Sort          string   `json:"sort"`
	Direction     string   `json:"direction,omitempty"`
	Search        string   `json:"search"`
	Format        string   `json:"format"`
	Status        string   `json:"status"`
	Folder        string   `json:"folder"`
	MissingTags   bool     `json:"missingTags"`
	MissingCover  bool     `json:"missingCover"`
	Provider      string   `json:"provider"`
	MinScore      *float64 `json:"minScore"`
	MaxScore      *float64 `json:"maxScore"`
	MoveIssues    bool     `json:"moveIssues"`
	Album         string   `json:"album"`
	Year          string   `json:"year"`
	Genre         string   `json:"genre"`
	FinalizedFrom string   `json:"finalizedFrom"`
	FinalizedTo   string   `json:"finalizedTo"`
}

func (q Query) Valid() bool {
	if q.Direction != "" && q.Direction != "asc" && q.Direction != "desc" {
		return false
	}
	if len(q.Search) > 500 || len(q.Folder) > 4096 || (q.Folder != "" && !filepath.IsLocal(q.Folder)) {
		return false
	}
	for _, limit := range []*float64{q.MinScore, q.MaxScore} {
		if limit != nil && (*limit < 0 || *limit > 100) {
			return false
		}
	}
	if q.MinScore != nil && q.MaxScore != nil && *q.MinScore > *q.MaxScore {
		return false
	}
	switch q.View {
	case "inbox":
		return slices.Contains([]string{"", "arrival", "review", "title", "artist", "album", "format", "duration", "status"}, q.Sort) &&
			(q.Status == "" || q.Status == "all" || q.Status == "review" || q.Status == "ready" || q.Status == "blocked")
	case "library":
		return slices.Contains([]string{"", "title", "artist", "album", "year", "genre", "format", "duration", "finalized"}, q.Sort)
	default:
		return false
	}
}

type Page struct {
	Items      []Track `json:"items"`
	Total      int     `json:"total"`
	Generation int64   `json:"generation"`
}

type Selection struct {
	Query     Query    `json:"query"`
	All       bool     `json:"all"`
	IDs       []string `json:"ids"`
	FromScope string   `json:"fromScope,omitempty"`
}

type ScopeEdit struct {
	Include        []string `json:"include"`
	Exclude        []string `json:"exclude"`
	Filter         *Query   `json:"filter"`
	SelectMatching *bool    `json:"selectMatching"`
}

type Scope struct {
	ID            string `json:"id"`
	Selected      int    `json:"selected"`
	OutsideFilter int    `json:"outsideFilter"`
	Generation    int64  `json:"generation"`
}

type TrackRevision struct {
	ID       string `json:"trackId"`
	Revision int64  `json:"revision"`
}

type SavedView struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Query Query  `json:"query"`
}

type Draft struct {
	CandidateJobID      string        `json:"candidateJobId,omitempty"`
	CandidateDurationMS int64         `json:"candidateDurationMs,omitempty"`
	TrackID             string        `json:"trackId"`
	TrackRevision       int64         `json:"trackRevision"`
	Version             int64         `json:"version"`
	Set                 Tags          `json:"set"`
	Clear               []string      `json:"clear"`
	CoverID             *string       `json:"coverId"`
	KeepOriginalCover   bool          `json:"keepOriginalCover,omitempty"`
	CatalogCover        *CatalogCover `json:"catalogCover,omitempty"`
	CandidateTags       Tags          `json:"candidateTags,omitempty"`
	CandidateID         string        `json:"candidateId,omitempty"`
	Provider            string        `json:"provider,omitempty"`
	Score               *float64      `json:"score,omitempty"`
	ApprovedRevision    int64         `json:"approvedRevision,omitempty"`
}

func (d *Draft) Rebase(revision int64) {
	if d.TrackRevision == revision {
		return
	}
	d.TrackRevision = revision
	d.CandidateID = ""
	d.CandidateJobID = ""
	d.CandidateTags = nil
	d.CatalogCover = nil
	d.CandidateDurationMS = 0
	d.Provider = ""
	d.Score = nil
	d.ApprovedRevision = 0
}

type CatalogCover struct {
	URL   string `json:"url"`
	ID    string `json:"id,omitempty"`
	Error string `json:"error,omitempty"`
}

func (d Draft) EffectiveCoverID() *string {
	if d.CoverID != nil {
		return d.CoverID
	}
	if d.CatalogCover != nil && d.CatalogCover.ID != "" {
		return &d.CatalogCover.ID
	}
	return nil
}

// TagChanges returns the complete edit for the selected candidate and manual overrides.
func (d Draft) TagChanges(original Tags) (Tags, []string) {
	set := Tags{}
	clear := slices.Clone(d.Clear)
	if d.CandidateID != "" {
		for _, field := range strings.Split(managedTags, "|") {
			values := d.CandidateTags[field]
			if len(values) > 0 && strings.TrimSpace(values[0]) != "" {
				set[field] = values
			} else if len(original[field]) > 0 && d.Set[field] == nil && !slices.Contains(clear, field) {
				clear = append(clear, field)
			}
		}
	}
	for field, values := range d.Set {
		set[field] = values
	}
	for _, field := range clear {
		delete(set, field)
	}
	return set, clear
}

const editableTags = "title|artist|albumartist|album|genre|date|year|track|tracktotal|disc|disctotal|composer|comment|compilation"
const managedTags = editableTags + "|musicbrainz_recording_id|musicbrainz_album_id"

type DraftPatch struct {
	TrackRevision     int64    `json:"trackRevision"`
	Version           int64    `json:"version"`
	Generation        *int64   `json:"generation"`
	Set               Tags     `json:"set"`
	Clear             []string `json:"clear"`
	CoverID           *string  `json:"coverId"`
	KeepOriginalCover bool     `json:"keepOriginalCover"`
}

func (p DraftPatch) Valid() bool {
	validField := func(field string) bool {
		return field != "" && !strings.ContainsRune(field, '|') && strings.Contains("|"+editableTags+"|", "|"+field+"|")
	}
	for field, values := range p.Set {
		if !validField(field) || len(values) == 0 || len(values) > 32 {
			return false
		}
		for _, value := range values {
			if len(value) > 4096 || strings.ContainsRune(value, 0) {
				return false
			}
		}
	}
	for _, field := range p.Clear {
		if !validField(field) || p.Set[field] != nil {
			return false
		}
	}
	return p.CoverID == nil || (!p.KeepOriginalCover && len(*p.CoverID) > 0 && len(*p.CoverID) <= 128)
}

func (d *Draft) Apply(p DraftPatch) {
	if d.Set == nil {
		d.Set = Tags{}
	}
	for field, values := range p.Set {
		d.Set[field] = values
	}
	for _, field := range p.Clear {
		delete(d.Set, field)
	}
	for _, field := range d.Clear {
		if _, set := p.Set[field]; !set && !containsField(p.Clear, field) {
			p.Clear = append(p.Clear, field)
		}
	}
	d.Clear = p.Clear
	if p.CoverID != nil || p.KeepOriginalCover {
		d.CoverID = p.CoverID
		d.KeepOriginalCover = p.KeepOriginalCover
		d.CatalogCover = nil
	}
	d.ApprovedRevision = 0
	d.Version++
}

func containsField(fields []string, field string) bool {
	for _, existing := range fields {
		if existing == field {
			return true
		}
	}
	return false
}

func DuplicateKey(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, text)
}

type FieldSummary struct {
	Value []string `json:"value"`
	Mixed bool     `json:"mixed"`
}

type Settings struct {
	Pattern                  string   `json:"pattern"`
	Providers                []string `json:"providers"`
	DownloadedCoverMaxPixels int      `json:"downloadedCoverMaxPixels"`
}

var DefaultSettings = Settings{Pattern: "{artist} - {title}", Providers: []string{"MusicBrainz", "Spotify", "Deezer", "Discogs"},
	DownloadedCoverMaxPixels: audio.MaxArtworkSide}

func ValidPattern(pattern string) bool {
	if len(pattern) > 240 || strings.TrimSpace(pattern) == "" || strings.ContainsAny(pattern, "/\\\x00") {
		return false
	}
	for pattern != "" {
		start := strings.IndexAny(pattern, "{}")
		if start < 0 {
			return true
		}
		if pattern[start] == '}' {
			return false
		}
		token, rest, found := strings.Cut(pattern[start+1:], "}")
		if !found || !containsField([]string{"artist", "albumartist", "title", "album", "year", "track", "disc"}, token) {
			return false
		}
		pattern = rest
	}
	return true
}
