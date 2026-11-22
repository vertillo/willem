package library

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"willem/internal/audio"
)

const MaxTrackUploadBytes = 512 << 20

var (
	ErrUploadDuplicate = errors.New("an Inbox entry already has this name")
	ErrUploadSize      = errors.New("audio upload exceeds the size limit")
)

type TrackUpdater interface {
	UpdateTrack(context.Context, func(ScanWriter) error) error
}

func UploadInbox(ctx context.Context, inbox, name string, source io.Reader, index TrackUpdater, gate chan struct{}) (published bool, err error) {
	if !filepath.IsLocal(name) || strings.ContainsAny(name, "/\\") ||
		len(name) > 255 || strings.HasPrefix(name, ".willem-") ||
		strings.IndexFunc(name, unicode.IsControl) >= 0 || audio.FormatForPath(name) == "" {
		return false, ErrInvalid
	}
	root, err := os.OpenRoot(inbox)
	if err != nil {
		return false, err
	}
	defer root.Close()
	if _, err = root.Lstat(name); !errors.Is(err, fs.ErrNotExist) {
		if err == nil {
			return false, ErrUploadDuplicate
		}
		return false, err
	}

	var random [16]byte
	rand.Read(random[:])
	temp := fmt.Sprintf(".willem-upload-%x%s", random, filepath.Ext(name))
	file, err := root.OpenFile(temp, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return false, err
	}
	defer root.Remove(temp)
	defer file.Close()
	size, err := io.Copy(file, io.LimitReader(source, MaxTrackUploadBytes+1))
	if err != nil {
		return false, err
	}
	if size > MaxTrackUploadBytes {
		return false, ErrUploadSize
	}
	metadata, err := audio.Probe(ctx, file)
	if err != nil {
		return false, ErrInvalid
	}
	if err = file.Sync(); err != nil {
		return false, err
	}
	info, err := file.Stat()
	if err != nil {
		return false, err
	}
	parent, err := root.Open(".")
	if err != nil {
		return false, err
	}
	defer parent.Close()

	// Serialize publication and indexing with scans and changes, after receiving the file.
	if gate != nil {
		select {
		case gate <- struct{}{}:
			defer func() { <-gate }()
		case <-ctx.Done():
			return false, ctx.Err()
		}
	}
	if err = ctx.Err(); err != nil {
		return false, err
	}
	if err = root.Link(temp, name); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return false, ErrUploadDuplicate
		}
		return false, err
	}

	indexCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	durabilityErr := parent.Sync()
	err = index.UpdateTrack(indexCtx, func(writer ScanWriter) error {
		visible, err := root.Lstat(name)
		if err != nil {
			return err
		}
		if !os.SameFile(info, visible) || Stamp(info) != Stamp(visible) {
			return ErrStale
		}
		return scanFile(indexCtx, root, "inbox", name, visible, time.Now().UTC(), writer, func(context.Context, *os.File) (audio.Metadata, error) {
			return metadata, nil
		})
	})
	return true, errors.Join(err, durabilityErr)
}
