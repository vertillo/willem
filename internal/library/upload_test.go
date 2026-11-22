package library

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type uploadTestIndex func(context.Context, func(ScanWriter) error) error

func (f uploadTestIndex) UpdateTrack(ctx context.Context, update func(ScanWriter) error) error {
	return f(ctx, update)
}

type uploadTestReader func([]byte) (int, error)

func (f uploadTestReader) Read(data []byte) (int, error) { return f(data) }

func TestUploadPublicationOutcomes(t *testing.T) {
	audio, err := os.ReadFile("../audio/testdata/original.flac")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"collision", "interrupted", "index failure"} {
		t.Run(name, func(t *testing.T) {
			inbox := t.TempDir()
			path := filepath.Join(inbox, "track.flac")
			indexErr := errors.New("index unavailable")
			indexCalls := 0
			index := uploadTestIndex(func(context.Context, func(ScanWriter) error) error {
				indexCalls++
				return indexErr
			})
			var source io.Reader = bytes.NewReader(audio)
			wantPublished, wantErr, wantCalls, wantBytes := true, indexErr, 1, audio
			switch name {
			case "collision":
				source = io.MultiReader(source, uploadTestReader(func([]byte) (int, error) {
					if err := os.WriteFile(path, []byte("existing"), 0o600); err != nil {
						return 0, err
					}
					return 0, io.EOF
				}))
				wantPublished, wantErr, wantCalls, wantBytes = false, ErrUploadDuplicate, 0, []byte("existing")
			case "interrupted":
				source = io.MultiReader(bytes.NewReader(audio[:64]), uploadTestReader(func([]byte) (int, error) {
					return 0, io.ErrUnexpectedEOF
				}))
				wantPublished, wantErr, wantCalls, wantBytes = false, io.ErrUnexpectedEOF, 0, nil
			}
			published, err := UploadInbox(t.Context(), inbox, "track.flac", source, index, nil)
			if published != wantPublished || !errors.Is(err, wantErr) || indexCalls != wantCalls {
				t.Fatalf("published %t, index calls %d, error %v", published, indexCalls, err)
			}
			data, err := os.ReadFile(path)
			if wantBytes == nil {
				if !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("an interrupted transfer left a destination: %v", err)
				}
			} else if err != nil || !bytes.Equal(data, wantBytes) {
				t.Fatalf("destination bytes differ: %v", err)
			}
			if staging, err := filepath.Glob(filepath.Join(inbox, uploadStagingPrefix+"*")); err != nil || len(staging) != 0 {
				t.Fatalf("leftover staging %v %v", staging, err)
			}
		})
	}
}

func TestCleanupInterruptedUploads(t *testing.T) {
	inbox := t.TempDir()
	old := ".willem-upload-1234567890abcdef1234567890abcdef.flac"
	published := "track.flac"
	unrelated := ".willem-other-staging.flac"
	imitation := ".willem-upload-readme.flac"
	linked := ".willem-upload-abcdef1234567890abcdef1234567890.flac"
	for _, name := range []string{old, published, unrelated, imitation} {
		if err := os.WriteFile(filepath.Join(inbox, name), []byte("audio"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Link(filepath.Join(inbox, published), filepath.Join(inbox, linked)); err != nil {
		t.Fatal(err)
	}
	if err := CleanupUploads(inbox); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(inbox)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	if expected := []string{unrelated, imitation, published}; !slices.Equal(names, expected) {
		t.Fatalf("remaining files %v, want %v", names, expected)
	}
}
