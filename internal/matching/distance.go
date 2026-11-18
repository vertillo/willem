package matching

import (
	"math"
	"strconv"
	"strings"

	"willem/internal/library"
	"willem/internal/providers"
)

var weights = map[string]float64{
	"data_source": 2, "artist": 3, "album": 3, "media": 1, "mediums": 1, "year": 1, "country": 0.5, "label": 0.5, "catalognum": 0.5,
	"albumdisambig": 0.5, "album_id": 5, "tracks": 2, "missing_tracks": 0.9, "unmatched_tracks": 0.6, "track_title": 3,
	"track_artist": 2, "track_index": 1, "track_length": 2, "track_id": 5, "medium": 1,
}

type Distance struct {
	penalties      map[string]float64
	total, maximum float64
}

func (d *Distance) add(key string, value float64) {
	d.repeat(key, value, 1)
}

func (d *Distance) repeat(key string, value float64, count int) {
	if count == 0 {
		return
	}
	weighted := weights[key] * value * float64(count)
	d.total += weighted
	d.maximum += weights[key] * float64(count)
	if weighted != 0 {
		if d.penalties == nil {
			d.penalties = make(map[string]float64)
		}
		d.penalties[key] += weighted
	}
}

func (d Distance) Value() float64 {
	if d.maximum == 0 {
		return 0
	}
	return d.total / d.maximum
}

func (d Distance) Components() map[string]float64 {
	result := make(map[string]float64, len(d.penalties))
	for key, value := range d.penalties {
		result[key] = value / d.maximum
	}
	return result
}

func (d *Distance) flag(key string, different bool) {
	value := 0.0
	if different {
		value = 1
	}
	d.add(key, value)
}

func first(tags library.Tags, key string) string {
	if values := tags[key]; len(values) > 0 {
		return values[0]
	}
	return ""
}

func firstOptional(tags library.Tags, key string) *string {
	if values := tags[key]; len(values) > 0 {
		return &values[0]
	}
	return nil
}

func number(tags library.Tags, key string) int {
	result, _ := strconv.Atoi(first(tags, key))
	return result
}

func various(artist string) bool {
	switch strings.ToLower(artist) {
	case "", "various artists", "various", "va", "unknown":
		return true
	}
	return false
}

func (d *Distance) source(previous, next string) {
	if previous != next {
		d.add("data_source", 0.5)
	}
}

func TrackDistance(track library.Track, candidate providers.Candidate, includeArtist bool) Distance {
	var d Distance
	if candidate.DurationMS > 0 {
		diff := math.Abs(float64(track.DurationMS-candidate.DurationMS)) / 1000
		d.add("track_length", min(1, max(0, (diff-10)/30)))
	}
	title := first(track.Tags, "title")
	d.add("track_title", StringDistance(&title, firstOptional(candidate.Tags, "title")))
	artist := first(track.Tags, "artist")
	if next := firstOptional(candidate.Tags, "artist"); includeArtist && next != nil && *next != "" && !various(artist) {
		d.add("track_artist", StringDistance(&artist, next))
	}
	if index := number(track.Tags, "track"); index != 0 && candidate.ReleasePosition != 0 {
		d.flag("track_index", index != candidate.TrackPosition && index != candidate.ReleasePosition)
	}
	if local := first(track.Tags, "musicbrainz_recording_id"); local != "" {
		d.flag("track_id", local != candidate.RecordingID)
	}
	if disc := number(track.Tags, "disc"); disc != 0 && candidate.DiscPosition != 0 {
		d.flag("medium", disc != candidate.DiscPosition)
	}
	d.source(first(track.Tags, "data_source"), candidate.Source)
	return d
}

func AlbumDistance(original library.Tags, release providers.Release, items []library.Track, assignment Assignment, year int) Distance {
	var d Distance
	compilation := first(release.Tags, "compilation") == "true"
	if !compilation {
		d.add("artist", StringDistance(firstOptional(original, "artist"), firstOptional(release.Tags, "artist")))
	}
	d.add("album", StringDistance(firstOptional(original, "album"), firstOptional(release.Tags, "album")))
	if before, after := first(original, "media"), first(release.Tags, "media"); before != "" && after != "" {
		d.flag("media", before != after)
	}
	if before, after := number(original, "disctotal"), number(release.Tags, "disctotal"); before != 0 && after != 0 {
		count := int(math.Abs(float64(before - after)))
		if count == 0 {
			d.add("mediums", 0)
		} else {
			d.repeat("mediums", 1, count)
		}
	}
	if before, after := number(original, "year"), number(release.Tags, "year"); before != 0 && after != 0 {
		originalYear := number(release.Tags, "original_year")
		switch {
		case before == after || before == originalYear:
			d.add("year", 0)
		case originalYear == 0:
			d.add("year", 1)
		default:
			denom := math.Abs(float64(year - originalYear))
			penalty := 0.0
			if denom > 0 {
				penalty = min(1, math.Abs(float64(before-after))/denom)
			}
			d.add("year", penalty)
		}
	}
	for _, field := range []string{"country", "label", "catalognum", "albumdisambig"} {
		before, after := firstOptional(original, field), firstOptional(release.Tags, field)
		if before != nil && *before != "" && after != nil && *after != "" {
			d.add(field, StringDistance(before, after))
		}
	}
	if before := first(original, "musicbrainz_album_id"); before != "" {
		d.flag("album_id", before != release.ID)
	}
	for _, pair := range assignment.Pairs {
		d.add("tracks", TrackDistance(items[pair[0]], release.Tracks[pair[1]], compilation).Value())
	}
	d.repeat("missing_tracks", 1, len(assignment.ExtraTracks))
	d.repeat("unmatched_tracks", 1, len(assignment.ExtraItems))
	d.source(first(original, "data_source"), release.Source)
	return d
}
