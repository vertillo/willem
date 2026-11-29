package changes

import (
	"errors"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"unicode"

	"willem/internal/audio"
	"willem/internal/library"
)

type Occupied func(string) (bool, error)

type Issue struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type Item struct {
	ID           string            `json:"id"`
	Before       library.Track     `json:"before"`
	After        library.Track     `json:"after"`
	Stamp        library.FileStamp `json:"stamp"`
	SourceDigest string            `json:"sourceDigest,omitempty"`
	Draft        library.Draft     `json:"draft"`
	Edit         audio.Edit        `json:"edit"`
	Filename     string            `json:"filename"`
	Errors       []Issue           `json:"errors"`
	Warnings     []Issue           `json:"warnings"`
}

type PreviewRequest struct {
	ScopeID   string `json:"scopeId"`
	Operation string `json:"operation"`
}

type Preview struct {
	ID             string `json:"id"`
	Operation      string `json:"operation"`
	Version        int64  `json:"version"`
	Total          int    `json:"total"`
	Ready          int    `json:"ready"`
	NeedsApproval  int    `json:"needsApproval"`
	Blocked        int    `json:"blocked"`
	BulkApprovable int    `json:"bulkApprovable"`
	Items          []Item `json:"items"`
}

const (
	Move             = "move"
	LibraryEdit      = "library-edit"
	ApprovalRequired = "APPROVAL_REQUIRED"
)

var patternFields = regexp.MustCompile(`\{([^{}]+)\}`)

func ValidatePattern(pattern string) error {
	if !library.ValidPattern(pattern) || strings.Contains(pattern, "..") || strings.IndexFunc(pattern, unicode.IsControl) >= 0 {
		return library.ErrInvalid
	}
	return nil
}

func (i *Item) issue(code, message string) { i.Errors = append(i.Errors, Issue{code, message}) }

func (i *Item) AddCollision() {
	i.issue("NAME_CONFLICT", "This destination is already used by another file. Choose a different filename.")
}

func (i Item) Ready() bool         { return len(i.Errors) == 0 }
func (i Item) NeedsApproval() bool { return len(i.Errors) == 1 && i.Errors[0].Code == ApprovalRequired }
func (i Item) BulkApprovable() bool {
	return i.NeedsApproval() && i.Draft.CandidateID != "" && len(i.Warnings) == 0
}

const (
	readAccess           = 4
	writeAndSearchAccess = 3
)

func BuildPreviewItem(track library.Track, draft library.Draft, operation, pattern, filename string, occupied Occupied, inboxRoot string) Item {
	item := BuildItem(track, draft, operation, pattern, filename)
	if item.Ready() || item.NeedsApproval() {
		if operation == Move && inboxRoot != "" {
			if issue := moveSourceIssue(inboxRoot, track); issue != "" {
				item.issue("SOURCE_UNAVAILABLE", issue)
				return item
			}
		}
		if occupied != nil && (item.After.Root != track.Root || item.After.RelativePath != track.RelativePath) {
			exists, err := occupied(item.After.RelativePath)
			if err != nil {
				item.issue("DESTINATION_UNAVAILABLE", "Music library is unavailable or not writable.")
			} else if exists {
				item.AddCollision()
			}
		}
	}
	return item
}

func moveSourceIssue(inboxRoot string, track library.Track) string {
	dir, err := os.OpenRoot(inboxRoot)
	if err != nil {
		return "Could not access Inbox."
	}
	defer dir.Close()
	info, err := dir.Lstat(track.RelativePath)
	if err != nil || !info.Mode().IsRegular() {
		return "Source file is missing or unreadable. Rescan Inbox."
	}
	if track.Stamp != (library.FileStamp{}) && track.Stamp != library.Stamp(info) {
		return "Source file changed. Rescan Inbox before moving."
	}
	path := filepath.Join(inboxRoot, track.RelativePath)
	if syscall.Access(path, readAccess) != nil {
		return "Source file is unreadable."
	}
	if syscall.Access(filepath.Dir(path), writeAndSearchAccess) != nil {
		return "Source folder is not writable."
	}
	return ""
}

func DestinationOccupied(root, path string) (bool, error) {
	if err := syscall.Access(root, writeAndSearchAccess); err != nil {
		return false, err
	}
	dir, err := os.OpenRoot(root)
	if err != nil {
		return false, err
	}
	defer dir.Close()
	_, err = dir.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

func BuildItem(before library.Track, draft library.Draft, operation, pattern, filename string) Item {
	after := before
	after.Tags = maps.Clone(before.Tags)
	if after.Tags == nil {
		after.Tags = library.Tags{}
	}
	set, clear := draft.TagChanges(before.Tags)
	edit := audio.Edit{Set: set, Clear: clear, CoverID: draft.EffectiveCoverID()}
	item := Item{ID: before.ID, Before: before, Stamp: before.Stamp, SourceDigest: before.FileDigest, Draft: draft, Filename: filename, Errors: []Issue{}, Warnings: []Issue{}}
	for field, values := range edit.Set {
		after.Tags[field] = values
	}
	for _, field := range edit.Clear {
		delete(after.Tags, field)
	}
	if edit.CoverID != nil {
		after.CoverID = *edit.CoverID
	}
	item.Edit = edit
	if operation == Move {
		if before.Root != "inbox" {
			item.issue("LOCATION_CHANGED", "File is outside Inbox.")
		}
		after.Root = "library"
		if draft.ApprovedRevision != before.Revision {
			item.issue(ApprovalRequired, "Approve the current metadata before moving.")
		}
	} else if operation == LibraryEdit {
		if before.Root != "library" {
			item.issue("LOCATION_CHANGED", "File is outside Music library.")
		}
	} else {
		item.issue("INVALID_OPERATION", "Choose a supported operation.")
	}
	if before.ProbeError != "" {
		item.issue("UNREADABLE_FILE", before.ProbeError)
	} else if !before.Writable {
		if audio.FormatForPath(before.RelativePath) == "WAV" {
			item.issue("UNSUPPORTED_FORMAT", "This WAV file could not be opened for safe RIFF/WAVE tagging.")
		} else {
			item.issue("UNSUPPORTED_FORMAT", "This file is read-only.")
		}
	}
	if cover := draft.CatalogCover; cover != nil && cover.ID == "" {
		if cover.Error != "" {
			item.issue("COVER_DOWNLOAD_FAILED", cover.Error)
		} else {
			item.issue("COVER_PENDING", "Prepare the cover or choose to keep the original.")
		}
	}
	if operation == Move || filename != "" {
		if filename == "" {
			if ValidatePattern(pattern) != nil {
				item.issue("INVALID_PATTERN", "Choose a valid filename pattern.")
			}
			filename = patternFields.ReplaceAllStringFunc(pattern, func(token string) string {
				field := token[1 : len(token)-1]
				value := first(after.Tags[field])
				if strings.TrimSpace(value) == "" {
					item.issue("MISSING_FIELD", "Missing "+field+" for the filename. Edit the tag or enter a custom filename.")
				}
				return cleanComponent(value)
			})
		}
		filename = strings.TrimSpace(filename)
		if !validFilename(filename) {
			item.issue("INVALID_NAME", "Choose a filename up to 220 bytes, without paths or the reserved .willem- prefix.")
		}
		after.RelativePath = filename + filepath.Ext(before.RelativePath)
	}
	for _, field := range []string{"track", "tracktotal", "disc", "disctotal"} {
		if value := first(after.Tags[field]); value != "" {
			n, err := strconv.Atoi(value)
			if err != nil || n < 1 || n > 65535 {
				item.issue("INVALID_NUMBER", field+" must be a positive whole number or cleared.")
			}
		}
	}
	if draft.CandidateDurationMS > 0 && before.DurationMS > 0 && math.Abs(float64(draft.CandidateDurationMS-before.DurationMS)) > 15000 {
		item.Warnings = append(item.Warnings, Issue{"VERSION_DIFFERENCE", "The selected version has a different duration. Review before applying."})
	}
	item.After = after
	return item
}

func validFilename(s string) bool {
	return s != "" && s != "." && !strings.HasPrefix(strings.ToLower(s), ".willem-") && !strings.Contains(s, "..") && len(s) <= 220 &&
		!strings.ContainsAny(s, "/\\") && strings.IndexFunc(s, unicode.IsControl) < 0
}

func cleanComponent(s string) string {
	return strings.TrimSpace(strings.Map(func(ch rune) rune {
		if ch == '/' || ch == '\\' {
			return '–'
		}
		if unicode.IsControl(ch) {
			return -1
		}
		return ch
	}, s))
}

func first(values []string) string {
	if len(values) > 0 {
		return values[0]
	}
	return ""
}
