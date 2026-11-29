package library

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"willem/internal/audio"
)

type ScanIndex interface {
	UpdateScanRoot(context.Context, string, func(ScanWriter) error) error
}

type ScanWriter interface {
	Existing(root, path string) (Track, bool, error)
	Mark(Track) error
	Keep(id string) error
}

type Prober func(context.Context, *os.File) (audio.Metadata, error)

func ValidateRoots(roots Roots) error {
	return validateRootPaths([]string{roots.Inbox, roots.Library, roots.Data}, "")
}

func validateRootPaths(paths []string, optional string) error {
	var resolved []string
	for _, path := range paths {
		if !filepath.IsAbs(path) {
			return errors.New("library roots must use absolute paths")
		}
		actual, err := filepath.EvalSymlinks(path)
		if path == optional && errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return fmt.Errorf("resolve library root: %w", err)
		}
		info, err := os.Stat(actual)
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return errors.New("library roots must be directories")
		}
		for _, previous := range resolved {
			if contains(previous, actual) || contains(actual, previous) {
				return errors.New("library roots must not overlap")
			}
		}
		resolved = append(resolved, actual)
	}
	return nil
}

func contains(root, path string) bool {
	relative, err := filepath.Rel(root, path)
	return err == nil && filepath.IsLocal(relative)
}

func Scan(ctx context.Context, roots Roots, index ScanIndex, probe Prober) error {
	return ScanRoot(ctx, roots, index, probe, "")
}

func ScanRoot(ctx context.Context, roots Roots, index ScanIndex, probe Prober, kind string) error {
	if kind != "" && kind != "inbox" && kind != "library" {
		return ErrInvalid
	}
	optional := ""
	if kind == "inbox" {
		optional = roots.Library
	} else if kind == "library" {
		optional = roots.Inbox
	}
	if err := validateRootPaths([]string{roots.Inbox, roots.Library, roots.Data}, optional); err != nil {
		return err
	}
	scannedAt := time.Now().UTC()
	return index.UpdateScanRoot(ctx, kind, func(writer ScanWriter) error {
		for _, location := range []struct {
			kind      string
			path      string
			recursive bool
		}{{"inbox", roots.Inbox, true}, {"library", roots.Library, false}} {
			if kind != "" && location.kind != kind {
				continue
			}
			root, err := os.OpenRoot(location.path)
			if err != nil {
				return err
			}
			err = scanDir(ctx, root, ".", location.recursive, func(path string, info fs.FileInfo) error {
				return scanFile(ctx, root, location.kind, path, info, scannedAt, writer, probe)
			})
			root.Close()
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func scanDir(ctx context.Context, root *os.Root, path string, recursive bool, visit func(string, fs.FileInfo) error) error {
	dir, err := root.Open(path)
	if err != nil {
		return err
	}
	defer dir.Close()
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		entries, readErr := dir.ReadDir(128)
		for _, entry := range entries {
			if entry.Type()&fs.ModeSymlink != 0 || strings.HasPrefix(entry.Name(), ".willem-") {
				continue
			}
			name := filepath.Join(path, entry.Name())
			if entry.IsDir() {
				if recursive {
					if err := scanDir(ctx, root, name, true, visit); err != nil {
						return err
					}
				}
				continue
			}
			if audio.FormatForPath(name) == "" {
				continue
			}
			info, err := root.Lstat(name)
			if err != nil {
				return err
			}
			if info.Mode().IsRegular() {
				if err := visit(name, info); err != nil {
					return err
				}
			}
		}
		if errors.Is(readErr, io.EOF) {
			return nil
		}
		if readErr != nil {
			return readErr
		}
	}
}

func Stamp(info fs.FileInfo) FileStamp {
	stamp := FileStamp{Size: info.Size(), ModifiedNS: info.ModTime().UnixNano()}
	if stat, ok := info.Sys().(*syscall.Stat_t); ok {
		stamp.Device, stamp.Inode = uint64(stat.Dev), stat.Ino
	}
	return stamp
}

func scanFile(ctx context.Context, root *os.Root, kind, path string, info fs.FileInfo, scannedAt time.Time, writer ScanWriter, probe Prober) error {
	track, found, err := writer.Existing(kind, path)
	if err != nil {
		return err
	}
	stamp := Stamp(info)
	sameStamp := found && track.Stamp == stamp && track.ProbeError == ""
	unchanged := sameStamp && track.Writable == audio.Writable(track.Format)
	if unchanged && track.DurationMS > 0 {
		return writer.Keep(track.ID)
	}
	file, err := root.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil {
		return err
	}
	if !os.SameFile(info, opened) || Stamp(opened) != stamp {
		return errors.New("audio file changed while scanning")
	}
	var metadata audio.Metadata
	var probeErr error
	remapped := false
	if found && !unchanged && track.FileDigest != "" && track.Writable == audio.Writable(track.Format) &&
		track.ProbeError == "" && track.DurationMS > 0 && sameFileMetadata(stamp, track.Stamp) {
		digest, err := FileDigest(ctx, file)
		remapped = err == nil && digest == track.FileDigest
	}
	if !remapped {
		metadata, probeErr = probe(ctx, file)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	after, err := file.Stat()
	if err != nil {
		return err
	}
	visible, err := root.Lstat(path)
	if err != nil {
		return err
	}
	if Stamp(after) != stamp || !os.SameFile(info, visible) || Stamp(visible) != stamp {
		return errors.New("audio file changed while scanning")
	}
	if remapped {
		track.Stamp = stamp
		return writer.Mark(track)
	}
	if unchanged {
		if probeErr != nil || metadata.DurationMS <= 0 {
			return writer.Keep(track.ID)
		}
		track.DurationMS = metadata.DurationMS
		return writer.Mark(track)
	}
	// A new WAV writer can make an indexed file editable without invalidating its draft.
	if sameStamp && track.Format == "WAV" && probeErr == nil &&
		maps.EqualFunc(track.Tags, metadata.Tags, slices.Equal[[]string]) && (track.CoverID != "") == metadata.HasCover {
		if track.Writable == metadata.Writable && metadata.DurationMS <= track.DurationMS {
			return writer.Keep(track.ID)
		}
		track.Writable = metadata.Writable
		track.DurationMS = max(track.DurationMS, metadata.DurationMS)
		return writer.Mark(track)
	}
	if !found {
		id := make([]byte, 16)
		rand.Read(id)
		track = Track{ID: hex.EncodeToString(id), Root: kind, RelativePath: path, ArrivedAt: scannedAt}
	}
	track.Revision++
	track.Stamp = stamp
	track.FileDigest = ""
	track.Format = audio.FormatForPath(path)
	track.Tags = metadata.Tags
	if track.Tags == nil {
		track.Tags = Tags{}
	}
	track.DurationMS = metadata.DurationMS
	track.Writable = metadata.Writable && probeErr == nil
	track.CoverID = ""
	if metadata.HasCover {
		track.CoverID = track.ID
	}
	track.ProbeError = ""
	if probeErr != nil {
		track.ProbeError = "Could not read this audio file."
	}
	return writer.Mark(track)
}

func OpenAudio(ctx context.Context, roots Roots, track Track) (*os.File, error) {
	var path string
	switch track.Root {
	case "inbox":
		path = roots.Inbox
	case "library":
		path = roots.Library
	default:
		return nil, ErrInvalid
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	visible, err := root.Lstat(track.RelativePath)
	if err != nil {
		return nil, err
	}
	observed := Stamp(visible)
	movedInode := observed != track.Stamp
	if !visible.Mode().IsRegular() || (movedInode && (track.FileDigest == "" || !sameFileMetadata(observed, track.Stamp))) {
		return nil, ErrStale
	}
	file, err := root.Open(track.RelativePath)
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err != nil || !os.SameFile(visible, info) || Stamp(info) != observed {
		file.Close()
		if err != nil {
			return nil, err
		}
		return nil, ErrStale
	}
	// Some mounted filesystems remap the inode after a rename. Accept only the bytes Willem published.
	if movedInode {
		digest, err := FileDigest(ctx, file)
		if err != nil || digest != track.FileDigest {
			file.Close()
			if err != nil {
				return nil, err
			}
			return nil, ErrStale
		}
	}
	return file, nil
}

func sameFileMetadata(a, b FileStamp) bool {
	return a.Device == b.Device && a.Size == b.Size && a.ModifiedNS == b.ModifiedNS
}

func FileDigest(ctx context.Context, file *os.File) (string, error) {
	info, err := file.Stat()
	if err != nil {
		return "", err
	}
	hash := sha256.New()
	_, err = io.Copy(hash, digestReader{ctx, io.NewSectionReader(file, 0, info.Size())})
	if err != nil {
		return "", err
	}
	after, err := file.Stat()
	if err != nil {
		return "", err
	}
	if Stamp(after) != Stamp(info) {
		return "", ErrStale
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

type digestReader struct {
	ctx context.Context
	io.Reader
}

func (r digestReader) Read(data []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.Reader.Read(data)
}
