package library

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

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
