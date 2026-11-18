package audio

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/tommyo123/mtag"
)

type Metadata struct {
	Format     string
	Tags       map[string][]string
	DurationMS int64
	HasCover   bool
	Writable   bool
}

func FormatForPath(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".mp3":
		return "MP3"
	case ".flac":
		return "FLAC"
	case ".mp4", ".m4a":
		return "M4A"
	case ".wav":
		return "WAV"
	case ".ogg":
		return "OGG"
	case ".opus":
		return "OPUS"
	case ".aiff", ".aif":
		return "AIFF"
	}
	return ""
}

func Probe(ctx context.Context, file *os.File) (Metadata, error) {
	if err := ctx.Err(); err != nil {
		return Metadata{}, err
	}
	info, err := file.Stat()
	if err != nil {
		return Metadata{}, err
	}
	parsed, err := mtag.OpenSource(file, info.Size(), mtag.WithAudioPropertiesStyle(mtag.AudioPropertiesFast))
	if err != nil {
		return Metadata{}, fmt.Errorf("read audio metadata: %w", err)
	}
	defer parsed.Close()
	tags := make(map[string][]string)
	for key, value := range map[string]string{
		"title": parsed.Title(), "artist": parsed.Artist(), "albumartist": parsed.AlbumArtist(),
		"album": parsed.Album(), "genre": parsed.Genre(), "composer": parsed.Composer(), "comment": parsed.Comment(),
	} {
		if value != "" {
			tags[key] = []string{value}
		}
	}
	for key, value := range map[string]int{"track": parsed.Track(), "tracktotal": parsed.TrackTotal(), "disc": parsed.Disc(), "disctotal": parsed.DiscTotal(), "year": parsed.Year()} {
		if value > 0 {
			tags[key] = []string{strconv.Itoa(value)}
		}
	}
	if parsed.IsCompilation() {
		tags["compilation"] = []string{"true"}
	}
	if date, ok := parsed.RecordingTime(); ok {
		tags["date"] = []string{date.Format("2006-01-02")}
	}
	return Metadata{
		Format: FormatForPath(file.Name()), Tags: tags,
		DurationMS: parsed.AudioProperties().Duration.Milliseconds(),
		HasCover:   len(parsed.ImageSummaries()) > 0,
	}, nil
}
