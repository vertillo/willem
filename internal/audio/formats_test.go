package audio

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	"github.com/tommyo123/mtag"
	"github.com/tommyo123/mtag/id3v2"
)

func openFixture(t *testing.T, name string) *os.File {
	t.Helper()
	f, err := os.Open(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	return f
}

func TestAudioRoundTrip(t *testing.T) {
	for _, ext := range []string{"mp3", "flac", "m4a"} {
		t.Run(ext, func(t *testing.T) {
			source := openFixture(t, "original."+ext)
			snapshot, err := ReadSnapshot(t.Context(), source)
			if err != nil {
				t.Fatal(err)
			}
			changed, err := os.CreateTemp(t.TempDir(), "edited-*."+ext)
			if err != nil {
				t.Fatal(err)
			}
			defer changed.Close()
			small := image.NewRGBA(image.Rect(0, 0, 8, 8))
			small.Set(1, 1, color.RGBA{R: 255, A: 255})
			var art bytes.Buffer
			if err = png.Encode(&art, small); err != nil {
				t.Fatal(err)
			}
			artwork, err := ValidateArtwork(art.Bytes())
			if err != nil {
				t.Fatal(err)
			}
			if err = Rewrite(t.Context(), source, changed, Edit{Set: map[string][]string{"title": {"Changed ✓"}, "artist": {"One", "Two"}},
				Clear: []string{"album"}, Cover: &artwork}); err != nil {
				t.Fatal(err)
			}
			metadata, err := Probe(t.Context(), changed)
			if err != nil || cell(metadata.Tags["title"]) != "Changed ✓" || len(metadata.Tags["album"]) != 0 ||
				!slices.Equal(metadata.Tags["artist"], []string{"One", "Two"}) || cell(metadata.Tags["comment"]) != "untouched" {
				t.Fatalf("unexpected write: %+v %v", metadata, err)
			}
			cover, err := EmbeddedArtwork(changed)
			if err != nil || !bytes.Equal(cover.Data, artwork.Data) {
				t.Fatalf("cover not embedded: %v", err)
			}
			kept, err := os.CreateTemp(t.TempDir(), "cover-kept-*."+ext)
			if err != nil {
				t.Fatal(err)
			}
			defer kept.Close()
			if err = Rewrite(t.Context(), changed, kept, Edit{Set: map[string][]string{"title": {"Another title"}}}); err != nil {
				t.Fatal(err)
			}
			if err = VerifyPreservedFrontArtwork(changed, kept); err != nil {
				t.Fatalf("tag edit changed the original cover: %v", err)
			}
			if err = VerifyPreservedFrontArtwork(changed, source); err == nil {
				t.Fatal("verification accepted a different original cover")
			}
			restored, err := os.CreateTemp(t.TempDir(), "restored-*."+ext)
			if err != nil {
				t.Fatal(err)
			}
			defer restored.Close()
			if err = Restore(t.Context(), changed, restored, snapshot); err != nil {
				t.Fatal(err)
			}
			before, err := os.ReadFile(source.Name())
			if err != nil {
				t.Fatal(err)
			}
			after, err := os.ReadFile(restored.Name())
			if err != nil || sha256.Sum256(after) != sha256.Sum256(before) {
				t.Fatalf("round-trip did not preserve payload and container metadata: %v", err)
			}
		})
	}
}

func TestWAVTagAndArtworkRoundTrip(t *testing.T) {
	original, err := os.ReadFile(openFixture(t, "original.wav").Name())
	if err != nil {
		t.Fatal(err)
	}
	const infoOffset = 36
	infoSize := binary.LittleEndian.Uint32(original[infoOffset+4:])
	infoYear := []byte{'I', 'C', 'R', 'D', 6, 0, 0, 0, '1', '9', '9', '8', 0, 0}
	original = slices.Insert(original, infoOffset+8+int(infoSize), infoYear...)
	binary.LittleEndian.PutUint32(original[infoOffset+4:], infoSize+uint32(len(infoYear)))
	original = append(original, []byte{'J', 'U', 'N', 'K', 1, 0, 0, 0, 17, 42}...)
	binary.LittleEndian.PutUint32(original[4:8], uint32(len(original)-8))
	source := newWAVFile(t)
	if _, err := source.Write(original); err != nil {
		t.Fatal(err)
	}
	metadata, err := Probe(t.Context(), source)
	if err != nil || !metadata.Writable || metadata.DurationMS != 1000 || cell(metadata.Tags["album"]) == "" || cell(metadata.Tags["year"]) != "1998" {
		t.Fatalf("unexpected original WAV metadata: %+v %v", metadata, err)
	}
	snapshot, err := ReadSnapshot(t.Context(), source)
	if err != nil {
		t.Fatal(err)
	}
	var picture bytes.Buffer
	if err := png.Encode(&picture, image.NewRGBA(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}
	cover, err := ValidateArtwork(picture.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	edited := newWAVFile(t)
	edit := Edit{
		Set:   map[string][]string{"title": {"Edited ✓"}, "artist": {"One", "Two"}, "date": {"2026-11-29"}, "track": {"2"}, "tracktotal": {"9"}},
		Clear: []string{"album", "comment"}, Cover: &cover,
	}
	if err := Rewrite(t.Context(), source, edited, edit); err != nil {
		t.Fatal(err)
	}
	metadata, err = Probe(t.Context(), edited)
	if err != nil || !metadata.Writable || !metadata.HasCover || cell(metadata.Tags["title"]) != "Edited ✓" ||
		!slices.Equal(metadata.Tags["artist"], []string{"One", "Two"}) || cell(metadata.Tags["date"]) != "2026-11-29" ||
		cell(metadata.Tags["year"]) != "2026" || cell(metadata.Tags["track"]) != "2" || cell(metadata.Tags["tracktotal"]) != "9" ||
		len(metadata.Tags["album"]) != 0 || len(metadata.Tags["comment"]) != 0 {
		t.Fatalf("unexpected edited WAV metadata: %+v %v", metadata, err)
	}
	if art, err := EmbeddedArtwork(edited); err != nil || !bytes.Equal(art.Data, cover.Data) {
		t.Fatalf("cover not embedded: %v", err)
	}
	editedBytes, err := os.ReadFile(edited.Name())
	if err != nil || len(editedBytes) <= len(original) || !bytes.Equal(editedBytes[8:len(original)], original[8:]) {
		t.Fatalf("WAV changed a non-ID3 chunk or its padding: %v", err)
	}
	updated := newWAVFile(t)
	if err := Rewrite(t.Context(), edited, updated, Edit{Clear: []string{"year", "date", "track"}}); err != nil {
		t.Fatal(err)
	}
	metadata, err = Probe(t.Context(), updated)
	if err != nil || !metadata.HasCover || len(metadata.Tags["year"]) != 0 || len(metadata.Tags["date"]) != 0 ||
		len(metadata.Tags["track"]) != 0 || cell(metadata.Tags["tracktotal"]) != "9" || len(metadata.Tags["album"]) != 0 {
		t.Fatalf("unexpected second edit: %+v %v", metadata, err)
	}
	removed := newWAVFile(t)
	if err := Rewrite(t.Context(), updated, removed, Edit{CoverID: new("")}); err != nil {
		t.Fatal(err)
	}
	if metadata, err := Probe(t.Context(), removed); err != nil || metadata.HasCover {
		t.Fatalf("unexpected cover after removal: %+v %v", metadata, err)
	}
	restored := newWAVFile(t)
	if err := Restore(t.Context(), removed, restored, snapshot); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(restored.Name()); err != nil || !bytes.Equal(data, original) {
		t.Fatalf("WAV undo did not restore the source bytes: %v", err)
	}
}

func TestWAVKeepsImportedYearFallbackFramesWhenClearingYear(t *testing.T) {
	for _, item := range []struct {
		frame   string
		version byte
	}{{id3v2.FrameReleaseTime, 4}, {id3v2.FrameOriginalTime, 4}, {id3v2.FrameOriginalYear, 3}} {
		t.Run(item.frame, func(t *testing.T) {
			original, err := os.ReadFile(openFixture(t, "original.wav").Name())
			if err != nil {
				t.Fatal(err)
			}
			tag := id3v2.NewTag(item.version)
			tag.SetText(item.frame, "2020")
			data, err := tag.Encode(0)
			if err != nil {
				t.Fatal(err)
			}
			binary.LittleEndian.PutUint32(original[4:8], uint32(len(original)+len(data)+len(data)%2))
			source := newWAVFile(t)
			if _, err := source.Write(original); err != nil {
				t.Fatal(err)
			}
			if err := writeWAVTag(source, "id3 ", data); err != nil {
				t.Fatal(err)
			}
			if metadata, err := Probe(t.Context(), source); err != nil || cell(metadata.Tags["year"]) != "2020" {
				t.Fatalf("did not expose imported year: %+v %v", metadata, err)
			}
			cleared := newWAVFile(t)
			if err := Rewrite(t.Context(), source, cleared, Edit{Clear: []string{"year"}}); err != nil {
				t.Fatal(err)
			}
			if metadata, err := Probe(t.Context(), cleared); err != nil || len(metadata.Tags["year"]) != 0 {
				t.Fatalf("explicit year clear was lost: %+v %v", metadata, err)
			}
			updated := newWAVFile(t)
			if err := Rewrite(t.Context(), cleared, updated, Edit{Set: map[string][]string{"year": {"2026"}}}); err != nil {
				t.Fatal(err)
			}
			if metadata, err := Probe(t.Context(), updated); err != nil || cell(metadata.Tags["year"]) != "2026" {
				t.Fatalf("explicit year was not restored: %+v %v", metadata, err)
			}
			for _, file := range []*os.File{cleared, updated} {
				parsed, err := openArtworkSource(file)
				if err != nil {
					t.Fatal(err)
				}
				value := parsed.ID3v2().Text(item.frame)
				parsed.Close()
				if value != "2020" {
					t.Fatalf("imported %s frame was changed: %q", item.frame, value)
				}
			}
		})
	}
}

func TestWAVRejectsTruncatedChunk(t *testing.T) {
	data, err := os.ReadFile(openFixture(t, "original.wav").Name())
	if err != nil {
		t.Fatal(err)
	}
	source := newWAVFile(t)
	if _, err := source.Write(data[:len(data)-1]); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadSnapshot(t.Context(), source); !errors.Is(err, ErrPayloadChanged) {
		t.Fatalf("truncated WAV snapshot error = %v", err)
	}
	if err := Rewrite(t.Context(), source, newWAVFile(t), Edit{}); !errors.Is(err, ErrPayloadChanged) {
		t.Fatalf("truncated WAV rewrite error = %v", err)
	}
}

func TestWAVChecksUndoBudgetBeforeWriting(t *testing.T) {
	oversized := wavWithMetadataSize(t, maxSnapshotMetadata+2)
	metadata, err := Probe(t.Context(), oversized)
	if err != nil || metadata.Writable {
		t.Fatalf("unexpected metadata above the undo limit: %+v %v", metadata, err)
	}
	atLimit := wavWithMetadataSize(t, maxSnapshotMetadata)
	metadata, err = Probe(t.Context(), atLimit)
	if err != nil || !metadata.Writable {
		t.Fatalf("unexpected metadata at the undo limit: %+v %v", metadata, err)
	}
	staged := newWAVFile(t)
	edit := Edit{Set: map[string][]string{"title": {"Would exceed the limit"}}}
	if err := Rewrite(t.Context(), atLimit, staged, edit); !errors.Is(err, ErrReadOnly) {
		t.Fatalf("WAV oversized rewrite error = %v", err)
	}
	if info, err := staged.Stat(); err != nil || info.Size() != 0 {
		t.Fatalf("oversized edit wrote to staging: %v, %v", info, err)
	}
}

func wavWithMetadataSize(t *testing.T, size int64) *os.File {
	t.Helper()
	original, err := os.ReadFile(openFixture(t, "original.wav").Name())
	if err != nil {
		t.Fatal(err)
	}
	data := bytes.Index(original, []byte("data"))
	audioSize := int64(binary.LittleEndian.Uint32(original[data+4 : data+8]))
	junkSize := size - int64(len(original)) + audioSize - 8
	header := [8]byte{'J', 'U', 'N', 'K'}
	binary.LittleEndian.PutUint32(header[4:], uint32(junkSize))
	binary.LittleEndian.PutUint32(original[4:8], uint32(size+audioSize-8))
	source := newWAVFile(t)
	if _, err := source.Write(append(original, header[:]...)); err != nil {
		t.Fatal(err)
	}
	if err := source.Truncate(size + audioSize); err != nil {
		t.Fatal(err)
	}
	return source
}

func newWAVFile(t *testing.T) *os.File {
	t.Helper()
	file, err := os.CreateTemp(t.TempDir(), "*.wav")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { file.Close() })
	return file
}

func TestRewritePreservesOpaqueNativeValues(t *testing.T) {
	source := openFixture(t, "original.flac")
	data, err := os.ReadFile(source.Name())
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.CreateTemp(t.TempDir(), "opaque-*.flac")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err = f.Write(data); err != nil {
		t.Fatal(err)
	}
	opened, err := mtag.OpenWritableSource(f, int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	opened.SetCustomValues("WILLEM_UNEXPOSED", "first", "second")
	if err = opened.SaveContext(t.Context()); err != nil {
		t.Fatal(err)
	}
	opened.Close()
	dst, err := os.CreateTemp(t.TempDir(), "opaque-result-*.flac")
	if err != nil {
		t.Fatal(err)
	}
	defer dst.Close()
	if err = Rewrite(t.Context(), f, dst, Edit{Set: map[string][]string{"title": {"new title"}}}); err != nil {
		t.Fatal(err)
	}
	info, err := dst.Stat()
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := mtag.OpenSource(dst, info.Size())
	if err != nil {
		t.Fatal(err)
	}
	defer parsed.Close()
	if got := parsed.CustomValues("WILLEM_UNEXPOSED"); !slices.Equal(got, []string{"first", "second"}) {
		t.Fatalf("opaque values changed: %v", got)
	}
}

func TestLocalSampleRoundTrip(t *testing.T) {
	root := os.Getenv("WILLEM_AUDIO_SAMPLES")
	if root == "" {
		t.Skip("local sample checks are opt-in")
	}
	checked := map[string]int{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		format := FormatForPath(path)
		if entry.IsDir() || entry.Type()&fs.ModeSymlink != 0 || !Writable(format) || checked[format] >= 2 {
			return nil
		}
		checked[format]++
		t.Run(format+"-"+strconv.Itoa(checked[format]), func(t *testing.T) {
			f, err := os.Open(path)
			if err != nil {
				t.Fatal("could not open sample")
			}
			defer f.Close()
			snapshot, err := ReadSnapshot(t.Context(), f)
			if err != nil {
				t.Fatal("sample snapshot failed:", err)
			}
			ext := filepath.Ext(path)
			temp, err := os.CreateTemp(t.TempDir(), "edited-*"+ext)
			if err != nil {
				t.Fatal(err)
			}
			defer temp.Close()
			if err = Rewrite(t.Context(), f, temp, Edit{Set: map[string][]string{"title": {"Willem sample check"}}}); err != nil {
				t.Fatal("sample rewrite failed:", err)
			}
			restore, err := os.CreateTemp(t.TempDir(), "restored-*"+ext)
			if err != nil {
				t.Fatal(err)
			}
			defer restore.Close()
			if err = Restore(t.Context(), temp, restore, snapshot); err != nil {
				t.Fatal("sample restore failed:", err)
			}
			m, err := Probe(t.Context(), temp)
			if err != nil || cell(m.Tags["title"]) != "Willem sample check" {
				t.Fatal("sample title was not written")
			}
		})
		return nil
	})
	if err != nil {
		t.Fatal("could not scan local samples")
	}
}

func TestRejectTruncatedArtwork(t *testing.T) {
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, image.NewRGBA(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}
	if _, err := ValidateArtwork(buffer.Bytes()[:33]); err == nil {
		t.Fatal("accepted artwork with no pixel data")
	}
}

func TestClearNativeMP3DateRetainsYear(t *testing.T) {
	source, err := os.CreateTemp(t.TempDir(), "native-*.mp3")
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	payload, err := os.ReadFile("testdata/original.mp3")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = source.Write(payload); err != nil {
		t.Fatal(err)
	}
	tags, err := mtag.OpenWritableSource(source, int64(len(payload)))
	if err != nil {
		t.Fatal(err)
	}
	tags.ID3v2().SetText(id3v2.FrameRecordingTime, "2012-10-23")
	if err := tags.SaveContext(t.Context()); err != nil {
		t.Fatal(err)
	}
	before, err := Probe(t.Context(), source)
	if err != nil || cell(before.Tags["date"]) != "2012-10-23" {
		t.Fatalf("native date fixture missing: %+v %v", before.Tags, err)
	}
	changed, err := os.CreateTemp(t.TempDir(), "edited-*.mp3")
	if err != nil {
		t.Fatal(err)
	}
	defer changed.Close()
	if err := Rewrite(t.Context(), source, changed, Edit{Clear: []string{"date"}}); err != nil {
		t.Fatal(err)
	}
	after, err := Probe(t.Context(), changed)
	if err != nil || len(after.Tags["date"]) != 0 || cell(after.Tags["year"]) != "2012" {
		t.Fatalf("clear date failed: %+v %v", after.Tags, err)
	}
}

func TestProbeMP3WithoutDurationSummary(t *testing.T) {
	data, err := os.ReadFile("testdata/original.mp3")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte("Info")) {
		t.Fatal("fixture is missing the MPEG duration summary")
	}
	path := filepath.Join(t.TempDir(), "without-summary.mp3")
	if err = os.WriteFile(path, bytes.Replace(data, []byte("Info"), []byte("None"), 1), 0o600); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	metadata, err := Probe(t.Context(), file)
	if err != nil || metadata.DurationMS < 900 || metadata.DurationMS > 1100 {
		t.Fatalf("unexpected duration %d: %v", metadata.DurationMS, err)
	}
}

func TestLimitDownloadedArtworkPreservesOriginalAndFitsSettings(t *testing.T) {
	var original bytes.Buffer
	source := image.NewRGBA(image.Rect(0, 0, 1600, 800))
	for y := range 800 {
		for x := range 1600 {
			source.SetRGBA(x, y, color.RGBA{uint8(x), uint8(y), uint8(x * y), 255})
		}
	}
	if err := png.Encode(&original, source); err != nil {
		t.Fatal(err)
	}
	art, err := DisplayArtwork(original.Bytes())
	if err != nil || art.Width != 1600 || art.Height != 800 || !bytes.Equal(art.Data, original.Bytes()) {
		t.Fatalf("original was changed: %dx%d %v", art.Width, art.Height, err)
	}
	unchanged, err := LimitDownloadedArtwork(original.Bytes(), 1600)
	if err != nil || !bytes.Equal(unchanged, original.Bytes()) {
		t.Fatalf("artwork within the limit was changed: %v", err)
	}
	limited, err := LimitDownloadedArtwork(original.Bytes(), 600)
	if err != nil {
		t.Fatal(err)
	}
	art, err = ValidateArtwork(limited)
	if err != nil || art.Width != 600 || art.Height != 300 {
		t.Fatalf("limits not enforced: %dx%d %d bytes %v", art.Width, art.Height, len(art.Data), err)
	}
}

func TestRewriteReleaseDateAndNumberPairs(t *testing.T) {
	for _, ext := range []string{"mp3", "flac", "m4a"} {
		t.Run(ext, func(t *testing.T) {
			source := openFixture(t, "original."+ext)
			rewrite := func(source *os.File, edit Edit) *os.File {
				t.Helper()
				next, err := os.CreateTemp(t.TempDir(), "edited-*."+ext)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { next.Close() })
				if err := Rewrite(t.Context(), source, next, edit); err != nil {
					t.Fatal(err)
				}
				return next
			}
			first := rewrite(source, Edit{Set: map[string][]string{
				"date": {"2012-10-23"}, "year": {"2012"}, "track": {"2"}, "tracktotal": {"13"},
			}})
			got, err := Probe(t.Context(), first)
			if err != nil || cell(got.Tags["date"]) != "2012-10-23" || cell(got.Tags["year"]) != "2012" {
				t.Fatalf("date and year: %+v, %v", got.Tags, err)
			}
			second := rewrite(first, Edit{Clear: []string{"date", "tracktotal"}})
			got, err = Probe(t.Context(), second)
			if err != nil || len(got.Tags["date"]) != 0 || cell(got.Tags["year"]) != "2012" ||
				len(got.Tags["tracktotal"]) != 0 || cell(got.Tags["track"]) != "2" {
				t.Fatalf("paired fields: %+v, %v", got.Tags, err)
			}
		})
	}
}

func TestFLACReleaseYearPreservesOriginalReleaseTags(t *testing.T) {
	source, err := os.CreateTemp(t.TempDir(), "source-*.flac")
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	payload, err := os.ReadFile("testdata/original.flac")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = source.Write(payload); err != nil {
		t.Fatal(err)
	}
	file, err := mtag.OpenWritableSource(source, int64(len(payload)))
	if err != nil {
		t.Fatal(err)
	}
	file.SetCustomValues("DATE", "2021-12-31")
	file.SetCustomValues("ORIGINALDATE", "1999-03-04")
	file.SetCustomValues("ORIGINALYEAR", "1999")
	if err := file.SaveContext(t.Context()); err != nil {
		t.Fatal(err)
	}
	file.Close()
	updated, err := os.CreateTemp(t.TempDir(), "updated-*.flac")
	if err != nil {
		t.Fatal(err)
	}
	defer updated.Close()
	if err = Rewrite(t.Context(), source, updated, Edit{Clear: []string{"date", "year"}}); err != nil {
		t.Fatal(err)
	}
	result, err := openArtworkSource(updated)
	if err != nil {
		t.Fatal(err)
	}
	defer result.Close()
	if got := result.CustomValue("ORIGINALDATE"); got != "1999-03-04" || result.CustomValue("ORIGINALYEAR") != "1999" {
		t.Fatalf("the original release fields were removed: %q", got)
	}
	if got := releaseYear(result); got != 0 {
		t.Fatalf("original year carried into managed year: %d", got)
	}
}

func TestCoverStoreSaveFailureReturnsNoCoverID(t *testing.T) {
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	store := CoverStore{Dir: t.TempDir()}
	id, err := store.Save(buffer.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(store.Dir, id)
	if err = os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err = os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	if id, err := store.Save(buffer.Bytes()); err == nil || id != "" {
		t.Fatalf("failed save returned a cover ID: %q, %v", id, err)
	}
}
