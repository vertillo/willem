package matching

import (
	"sort"

	"willem/internal/library"
	"willem/internal/providers"
)

type Input struct {
	Track        library.Track
	IncludeAlbum bool
}

type RankedCandidate struct {
	Candidate      providers.Candidate `json:"candidate"`
	Distance       float64             `json:"distance"`
	Recommendation string              `json:"recommendation,omitempty"`
}

func Rank(input Input, candidates []providers.Candidate) []RankedCandidate {
	distance := func(candidate providers.Candidate) Distance {
		d := TrackDistance(input.Track, candidate, true)
		if album := firstOptional(input.Track.Tags, "album"); input.IncludeAlbum && album != nil && *album != "" {
			d.add("album", StringDistance(album, firstOptional(candidate.Tags, "album")))
		}
		return d
	}
	results := make([]RankedCandidate, 0, len(candidates))
	for _, candidate := range candidates {
		results = append(results, RankedCandidate{Candidate: candidate, Distance: distance(candidate).Value()})
	}
	sort.SliceStable(results, func(i, j int) bool { return results[i].Distance < results[j].Distance })
	if len(results) > 0 {
		var second *float64
		if len(results) > 1 {
			second = &results[1].Distance
		}
		results[0].Recommendation = recommendation(distance(results[0].Candidate), second)
	}
	return results
}

func recommendation(distance Distance, second *float64) string {
	level := "none"
	switch score := distance.Value(); {
	case score < 0.04:
		level = "strong"
	case score <= 0.25:
		level = "medium"
	case second == nil || *second-score >= 0.25:
		level = "low"
	}
	if level == "strong" && (distance.penalties["missing_tracks"] > 0 || distance.penalties["unmatched_tracks"] > 0) {
		level = "medium"
	}
	return level
}
