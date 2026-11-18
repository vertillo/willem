package matching

import (
	"encoding/json"
	"math"
	"os"
	"reflect"
	"strconv"
	"testing"

	"willem/internal/library"
	"willem/internal/providers"
)

type trackFixture struct {
	Title                                        *string
	Artist, Source                               string
	DurationMS                                   int64
	TrackPosition, ReleasePosition, DiscPosition int
}

func (f trackFixture) tags() library.Tags {
	values := library.Tags{"artist": {f.Artist}}
	if f.Title != nil {
		values["title"] = []string{*f.Title}
	}
	if f.TrackPosition > 0 {
		values["track"] = []string{strconv.Itoa(f.TrackPosition)}
	}
	if f.DiscPosition > 0 {
		values["disc"] = []string{strconv.Itoa(f.DiscPosition)}
	}
	if f.Source != "" {
		values["data_source"] = []string{f.Source}
	}
	return values
}
func (f trackFixture) track() library.Track {
	return library.Track{Tags: f.tags(), DurationMS: f.DurationMS}
}
func (f trackFixture) candidate(id string) providers.Candidate {
	return providers.Candidate{RecordingID: id, Source: f.Source, Tags: f.tags(), DurationMS: f.DurationMS, TrackPosition: f.TrackPosition, DiscPosition: f.DiscPosition, ReleasePosition: f.ReleasePosition}
}

type distanceFixture struct {
	Value      float64
	Components map[string]float64
}
type reference struct {
	Year    int
	Strings []struct {
		A, B     *string
		Expected float64
	}
	Rank []struct {
		Original       trackFixture
		Candidates     []trackFixture
		Expected       []distanceFixture
		Order          []int
		Recommendation string
	}
	Assignments []struct {
		Items, Tracks           []trackFixture
		Pairs                   [][2]int
		Cost                    float64
		ExtraItems, ExtraTracks int
		Album                   distanceFixture
		Recommendation          string
	}
}

func fixture(t *testing.T) reference {
	t.Helper()
	data, err := os.ReadFile("testdata/beets.json")
	if err != nil {
		t.Fatal(err)
	}
	var result reference
	if err = json.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func near(t *testing.T, actual, wanted float64) {
	t.Helper()
	if math.Abs(actual-wanted) > 1e-9 {
		t.Fatalf("distance %.12f, want %.12f", actual, wanted)
	}
}

func compareDistance(t *testing.T, actual Distance, expected distanceFixture) {
	t.Helper()
	near(t, actual.Value(), expected.Value)
	components := actual.Components()
	if len(components) != len(expected.Components) {
		t.Fatalf("components: %v want %v", components, expected.Components)
	}
	for key, value := range expected.Components {
		near(t, components[key], value)
	}
}

func TestBeetsDistanceParity(t *testing.T) {
	f := fixture(t)
	for i, item := range f.Strings {
		t.Run("strings-"+strconv.Itoa(i), func(t *testing.T) { near(t, StringDistance(item.A, item.B), item.Expected) })
	}
	for i, item := range f.Rank {
		t.Run("track-"+strconv.Itoa(i), func(t *testing.T) {
			for j, candidate := range item.Candidates {
				compareDistance(t, TrackDistance(item.Original.track(), candidate.candidate(""), true), item.Expected[j])
			}
		})
	}
}

func TestBeetsRecommendationParity(t *testing.T) {
	for i, item := range fixture(t).Rank {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			list := []providers.Candidate{}
			for j, c := range item.Candidates {
				list = append(list, c.candidate(strconv.Itoa(j)))
			}
			ranked := Rank(Input{Track: item.Original.track()}, list)
			order := []int{}
			level := "none"
			for _, row := range ranked {
				n, _ := strconv.Atoi(row.Candidate.RecordingID)
				order = append(order, n)
			}
			if len(ranked) > 0 {
				level = ranked[0].Recommendation
			}
			if !reflect.DeepEqual(order, item.Order) || level != item.Recommendation {
				t.Fatalf("got %v / %s want %v / %s", order, level, item.Order, item.Recommendation)
			}
		})
	}
}

func TestBeetsAssignmentParity(t *testing.T) {
	f := fixture(t)
	for i, item := range f.Assignments {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			var files []library.Track
			var tracks []providers.Candidate
			for _, file := range item.Items {
				files = append(files, file.track())
			}
			for j, track := range item.Tracks {
				tracks = append(tracks, track.candidate(strconv.Itoa(j)))
			}
			assignment := Assign(files, tracks)
			if len(assignment.ExtraItems) != item.ExtraItems || len(assignment.ExtraTracks) != item.ExtraTracks {
				t.Fatalf("different unassigned counts: %+v", assignment)
			}
			near(t, assignment.Cost, item.Cost)
			if i < 2 && !reflect.DeepEqual(assignment.Pairs, item.Pairs) {
				t.Fatalf("pair mapping: %v want %v", assignment.Pairs, item.Pairs)
			}
			album := providers.Release{Tags: library.Tags{"artist": {"Various Artists"}, "album": {"Album"}, "year": {"2001"}, "original_year": {"1999"}, "country": {"US"}, "disctotal": {"1"}, "compilation": {"true"}}, Tracks: tracks}
			input := library.Tags{"artist": {"Original Artist"}, "album": {"Album"}, "disctotal": {"1"}, "year": {"2000"}, "country": {"GB"}}
			distance := AlbumDistance(input, album, files, assignment, f.Year)
			compareDistance(t, distance, item.Album)
			if got := recommendation(distance, nil); got != item.Recommendation {
				t.Fatalf("got %s want %s", got, item.Recommendation)
			}
		})
	}
}
