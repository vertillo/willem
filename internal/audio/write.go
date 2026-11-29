package audio

import (
	"context"
	"errors"
	"os"
	"strconv"
	"strings"

	"github.com/tommyo123/mtag"
	"github.com/tommyo123/mtag/id3v2"
)

const wavClearedYear = "WILLEM_YEAR_CLEARED"

type Edit struct {
	Set     map[string][]string `json:"set"`
	Clear   []string            `json:"clear"`
	CoverID *string             `json:"coverId,omitempty"`
	Cover   *Artwork            `json:"-"`
}

func Rewrite(ctx context.Context, source, temp *os.File, edit Edit) error {
	format := FormatForPath(source.Name())
	if format == "WAV" {
		return rewriteWAV(ctx, source, temp, edit)
	}
	segments, err := layout(source, format)
	if err != nil {
		return err
	}
	before, err := encodedDigest(ctx, source, segments)
	if err != nil {
		return err
	}
	size, err := source.Stat()
	if err != nil {
		return err
	}
	if err = resetFile(temp); err != nil {
		return err
	}
	if err = copySection(ctx, temp, source, 0, size.Size()); err != nil {
		return err
	}
	parsed, err := mtag.OpenWritableSource(temp, size.Size())
	if err != nil {
		return err
	}
	defer parsed.Close()
	if err = applyEdit(parsed, edit); err != nil {
		return err
	}
	if err = parsed.SaveContext(ctx); err != nil {
		return err
	}
	return verifyPayload(ctx, temp, format, before)
}

func applyEdit(parsed *mtag.File, edit Edit) error {
	values := make(map[string][]string, len(edit.Set)+len(edit.Clear))
	for field, value := range edit.Set {
		values[field] = value
	}
	for _, field := range edit.Clear {
		values[field] = nil
	}
	if err := applyFields(parsed, values); err != nil {
		return err
	}
	if edit.Cover != nil {
		var current []mtag.Picture
		for _, picture := range parsed.Images() {
			if picture.Type != mtag.PictureCoverFront {
				current = append(current, picture)
			}
		}
		parsed.RemoveImages()
		for _, picture := range current {
			parsed.AddImage(picture)
		}
		parsed.AddImage(mtag.Picture{Type: mtag.PictureCoverFront, MIME: edit.Cover.MIME, Data: edit.Cover.Data})
	} else if edit.CoverID != nil && *edit.CoverID == "" {
		var other []mtag.Picture
		for _, picture := range parsed.Images() {
			if picture.Type != mtag.PictureCoverFront {
				other = append(other, picture)
			}
		}
		parsed.RemoveImages()
		for _, picture := range other {
			parsed.AddImage(picture)
		}
	}
	return nil
}

func verifyPayload(ctx context.Context, temp *os.File, format string, before [32]byte) error {
	updated, err := layout(temp, format)
	if err != nil {
		return err
	}
	after, err := encodedDigest(ctx, temp, updated)
	if err == nil && before != after {
		return ErrPayloadChanged
	}
	return err
}

func cell(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

func applyFields(file *mtag.File, fields map[string][]string) error {
	for field, set := range fields {
		value := cell(set)
		switch field {
		case "title":
			file.SetTitle(value)
		case "artist":
			file.SetArtist(strings.Join(set, "; "))
			switch file.Container() {
			case mtag.ContainerMP3, mtag.ContainerWAV:
				if tag := file.ID3v2(); tag != nil {
					tag.SetText(id3v2.FrameArtist, set...)
				}
			case mtag.ContainerFLAC:
				file.SetCustomValues("ARTIST", set...)
			case mtag.ContainerMP4:
				if len(set) > 1 {
					file.SetCustomValues("ARTISTS", set...)
				} else {
					file.RemoveCustom("ARTISTS")
				}
			}
		case "albumartist":
			file.SetAlbumArtist(value)
		case "album":
			file.SetAlbum(value)
		case "genre":
			file.SetGenre(value)
		case "composer":
			file.SetComposer(value)
		case "comment":
			if file.Container() == mtag.ContainerMP3 || file.Container() == mtag.ContainerWAV {
				file.RemoveCustom("comment")
				file.RemoveCustom("COMMENT")
			}
			file.SetComment(value)
		case "date", "year":
		case "compilation":
			if len(set) == 0 {
				if err := file.RemoveField(mtag.FieldCompilation); err != nil {
					return err
				}
			} else {
				file.SetCompilation(value == "true")
			}
		case "track", "tracktotal", "disc", "disctotal":
		case "musicbrainz_recording_id":
			file.SetMusicBrainzID(mtag.MusicBrainzRecordingID, value)
		case "musicbrainz_album_id":
			file.SetMusicBrainzID(mtag.MusicBrainzReleaseID, value)
		default:
			return errors.New("unsupported tag field")
		}
	}
	applyReleaseDate(file, fields)
	track, trackTotal := trackNumbers(file)
	if err := setNumberPair(file.SetTrack, track, trackTotal, fields, "track", "tracktotal"); err != nil {
		return err
	}
	if err := setNumberPair(file.SetDisc, file.Disc(), file.DiscTotal(), fields, "disc", "disctotal"); err != nil {
		return err
	}
	return file.Err()
}

func applyReleaseDate(file *mtag.File, fields map[string][]string) {
	dateValues, changeDate := fields["date"]
	yearValues, changeYear := fields["year"]
	if !changeDate && !changeYear {
		return
	}
	date, year := file.CustomValue("DATE"), releaseYear(file)
	if !changeDate && (file.Container() == mtag.ContainerMP3 || file.Container() == mtag.ContainerWAV) && date == "" {
		if tag := file.ID3v2(); tag != nil && len(tag.Text(id3v2.FrameRecordingTime)) > 4 {
			date = tag.Text(id3v2.FrameRecordingTime)
		}
	}
	if changeDate {
		date = cell(dateValues)
		if len(date) >= 4 && !changeYear {
			year, _ = strconv.Atoi(date[:4])
		}
	}
	if changeYear {
		year, _ = strconv.Atoi(cell(yearValues))
	}
	if file.Container() == mtag.ContainerFLAC {
		file.RemoveCustom("YEAR")
		switch {
		case len(date) > 4:
			file.SetCustomValues("DATE", date)
			nativeYear, _ := strconv.Atoi(date[:4])
			if year != nativeYear {
				file.SetCustomValues("YEAR", strconv.Itoa(year))
			}
		case year > 0:
			file.SetCustomValues("DATE", strconv.Itoa(year))
		default:
			file.RemoveCustom("DATE")
		}
		return
	}
	file.SetYear(year)
	if tag := file.ID3v2(); file.Container() == mtag.ContainerWAV && tag != nil {
		if tag.Version == 4 {
			tag.Remove(id3v2.FrameYear)
		} else {
			tag.Remove(id3v2.FrameRecordingTime)
		}
		// Keep release and original date frames intact when Willem's Year is cleared.
		if year == 0 && wavHasAlternateYear(tag) {
			file.SetCustomValues(wavClearedYear, "1")
		} else {
			file.RemoveCustom(wavClearedYear)
		}
	}
	if date == "" {
		file.RemoveCustom("DATE")
	} else {
		file.SetCustomValues("DATE", date)
	}
}

func releaseYear(file *mtag.File) int {
	if file.Container() == mtag.ContainerFLAC {
		if year, err := strconv.Atoi(file.CustomValue("YEAR")); err == nil {
			return year
		}
		date := file.CustomValue("DATE")
		year, _ := strconv.Atoi(date[:min(4, len(date))])
		return year
	}
	if tag := file.ID3v2(); file.Container() == mtag.ContainerWAV && tag != nil &&
		tag.Text(id3v2.FrameRecordingTime) == "" && tag.Text(id3v2.FrameYear) == "" &&
		(!wavHasAlternateYear(tag) || file.CustomValue(wavClearedYear) == "1") {
		return 0
	}
	return file.Year()
}

func wavHasAlternateYear(tag *id3v2.Tag) bool {
	return tag.Text(id3v2.FrameReleaseTime) != "" ||
		tag.Text(id3v2.FrameOriginalTime) != "" ||
		tag.Text(id3v2.FrameOriginalYear) != ""
}

func trackNumbers(file *mtag.File) (int, int) {
	if tag := file.ID3v2(); file.Container() == mtag.ContainerWAV && tag != nil && tag.Text(id3v2.FrameTrack) == "" {
		return 0, 0
	}
	return file.Track(), file.TrackTotal()
}

func setNumberPair(set func(int, int), index, total int, fields map[string][]string, key, totalKey string) error {
	a, hasIndex := fields[key]
	b, hasTotal := fields[totalKey]
	if !hasIndex && !hasTotal {
		return nil
	}
	for _, field := range []struct {
		value   []string
		present bool
		target  *int
	}{{a, hasIndex, &index}, {b, hasTotal, &total}} {
		if !field.present {
			continue
		}
		value := 0
		if input := cell(field.value); input != "" {
			parsed, err := strconv.Atoi(input)
			if err != nil || parsed < 0 || parsed > 65535 {
				return errors.New("invalid track or disc number")
			}
			value = parsed
		}
		*field.target = value
	}
	set(index, total)
	return nil
}
