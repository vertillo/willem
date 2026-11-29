package providers

import (
	"context"
	"errors"
	"net/http"
	"strings"
)

var ErrUnavailable = errors.New("metadata source unavailable")

type Provider interface {
	Search(context.Context, Query) ([]Candidate, error)
	Release(context.Context, string) (Release, error)
}

type Query struct {
	Text        string
	Track       string
	Album       string
	Artist      string
	ExternalIDs map[string]string
}

func (q Query) searchText() string {
	if q.Text != "" {
		return q.Text
	}
	return strings.TrimSpace(strings.Join([]string{q.Artist, q.Track, q.Album}, " "))
}

type Candidate struct {
	HasArtwork      bool                `json:"hasArtwork"`
	Source          string              `json:"source"`
	RecordingID     string              `json:"recordingId"`
	ReleaseID       string              `json:"releaseId"`
	ReleaseTrackID  string              `json:"releaseTrackId,omitempty"`
	TrackPosition   int                 `json:"trackPosition"`
	DiscPosition    int                 `json:"discPosition"`
	ReleasePosition int                 `json:"releasePosition"`
	Tags            map[string][]string `json:"tags"`
	DurationMS      int64               `json:"durationMs"`
	ArtworkURL      string              `json:"-"`
	SourceURL       string              `json:"sourceUrl,omitempty"`
}

func (c Candidate) Key() string {
	key := strings.Join([]string{c.Source, c.RecordingID, c.ReleaseID}, "/")
	if c.ReleaseTrackID != "" {
		key += "/" + c.ReleaseTrackID
	}
	return key
}

type Release struct {
	Source     string
	ID         string
	Tags       map[string][]string
	Tracks     []Candidate
	ArtworkURL string
	SourceURL  string
}

func tags(title, artist, album string) map[string][]string {
	result := map[string][]string{}
	for key, value := range map[string]string{"title": title, "artist": artist, "album": album} {
		if value != "" {
			result[key] = []string{value}
		}
	}
	return result
}

func Configured(getenv func(string) string) map[string]Provider {
	defaultHTTP := &http.Client{}
	configured := map[string]Provider{
		"MusicBrainz":  NewMusicBrainz(NewClient(defaultHTTP)),
		"Deezer":       NewDeezer(NewClient(defaultHTTP)),
		BandcampSource: NewBandcamp(),
	}
	if id, secret := getenv("SPOTIFY_CLIENT_ID"), getenv("SPOTIFY_CLIENT_SECRET"); id != "" && secret != "" {
		configured["Spotify"] = NewSpotify(NewClient(defaultHTTP), id, secret, getenv("WILLEM_SPOTIFY_MARKET"))
	}
	if token := getenv("DISCOGS_TOKEN"); token != "" {
		configured["Discogs"] = NewDiscogs(NewClient(defaultHTTP), token)
	}
	return configured
}
