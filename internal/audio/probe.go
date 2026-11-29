package audio

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/tommyo123/mtag"
	"github.com/tommyo123/mtag/id3v2"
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
	format := FormatForPath(file.Name())
	writable := Writable(format)
	if format == "WAV" {
		chunks, err := readWAVChunks(file, info.Size())
		writable = err == nil
		for _, chunk := range chunks {
			if chunk.isID3() && parsed.ID3v2() == nil {
				writable = false
				break
			}
		}
	}
	duration := parsed.AudioProperties().Duration
	if duration == 0 && parsed.Container() == mtag.ContainerMP3 {
		full, err := mtag.OpenSource(file, info.Size(), mtag.WithAudioPropertiesStyle(mtag.AudioPropertiesAccurate))
		if err == nil {
			duration = full.AudioProperties().Duration
			full.Close()
		}
	}
	return Metadata{
		Format: format, Tags: metadataTags(parsed),
		DurationMS: duration.Milliseconds(),
		HasCover:   len(parsed.ImageSummaries()) > 0,
		Writable:   writable,
	}, nil
}

func metadataTags(parsed *mtag.File) map[string][]string {
	tags := make(map[string][]string)
	for key, value := range map[string]string{
		"title": parsed.Title(), "artist": parsed.Artist(), "albumartist": parsed.AlbumArtist(),
		"album": parsed.Album(), "genre": parsed.Genre(), "composer": parsed.Composer(), "comment": parsed.Comment(),
	} {
		if value != "" {
			tags[key] = []string{value}
		}
	}
	if len(tags["comment"]) == 0 {
		for _, name := range []string{"COMMENT", "comment"} {
			if value := parsed.CustomValue(name); value != "" {
				tags["comment"] = []string{value}
				break
			}
		}
	}
	for field, kind := range map[string]mtag.MusicBrainzField{"musicbrainz_recording_id": mtag.MusicBrainzRecordingID, "musicbrainz_album_id": mtag.MusicBrainzReleaseID} {
		if id := parsed.MusicBrainzID(kind); id != "" {
			tags[field] = []string{id}
		}
	}
	switch parsed.Container() {
	case mtag.ContainerMP3, mtag.ContainerWAV:
		if tag := parsed.ID3v2(); tag != nil {
			if value, ok := tag.Find(id3v2.FrameArtist).(*id3v2.TextFrame); ok && len(value.Values) > 0 {
				tags["artist"] = value.Values
			}
		}
	case mtag.ContainerFLAC:
		if values := parsed.CustomValues("ARTIST"); len(values) > 0 {
			tags["artist"] = values
		}
	case mtag.ContainerMP4:
		if values := parsed.CustomValues("ARTISTS"); len(values) > 0 {
			tags["artist"] = values
		}
	}
	track, trackTotal := trackNumbers(parsed)
	for key, value := range map[string]int{"track": track, "tracktotal": trackTotal, "disc": parsed.Disc(), "disctotal": parsed.DiscTotal(), "year": releaseYear(parsed)} {
		if value > 0 {
			tags[key] = []string{strconv.Itoa(value)}
		}
	}
	if parsed.IsCompilation() {
		tags["compilation"] = []string{"true"}
	}
	if date := parsed.CustomValue("DATE"); date != "" && (parsed.Container() != mtag.ContainerFLAC || len(date) > 4) {
		tags["date"] = []string{date}
	} else if tag := parsed.ID3v2(); tag != nil {
		if date := tag.Text(id3v2.FrameRecordingTime); len(date) > 4 {
			tags["date"] = []string{date}
		}
	}
	return tags
}
