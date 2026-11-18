package matching

import (
	"errors"

	lap "github.com/PloyBox/go-lap"

	"willem/internal/library"
	"willem/internal/providers"
)

type Assignment struct {
	Pairs                   [][2]int
	ExtraItems, ExtraTracks []int
	Cost                    float64
	Err                     error
}

func Assign(items []library.Track, tracks []providers.Candidate) Assignment {
	result := Assignment{}
	if len(items) == 0 {
		for i := range tracks {
			result.ExtraTracks = append(result.ExtraTracks, i)
		}
		return result
	}
	if len(tracks) == 0 {
		for i := range items {
			result.ExtraItems = append(result.ExtraItems, i)
		}
		return result
	}
	if len(items) > 500 || len(tracks) > 500 {
		result.Err = errors.New("album contains over 500 items")
		return result
	}
	costs := make([][]float64, len(items))
	for i, item := range items {
		costs[i] = make([]float64, len(tracks))
		for j, track := range tracks {
			costs[i][j] = TrackDistance(item, track, false).Value()
		}
	}
	computed, err := lap.Lapjv(costs, lap.WithExtendCost(true))
	if err != nil {
		result.Err = err
		return result
	}
	result.Cost = computed.Cost
	for i, j := range computed.X {
		if j < 0 {
			result.ExtraItems = append(result.ExtraItems, i)
		} else {
			result.Pairs = append(result.Pairs, [2]int{i, j})
		}
	}
	for j, i := range computed.Y {
		if i < 0 {
			result.ExtraTracks = append(result.ExtraTracks, j)
		}
	}
	return result
}
