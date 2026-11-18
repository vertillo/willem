package providers

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"willem/internal/audio"
)

type AcoustID struct {
	client *Client
	key    string
}

func NewAcoustID(client *Client, key string) *AcoustID {
	client.interval = 350 * time.Millisecond
	return &AcoustID{client: client, key: key}
}

func (p *AcoustID) Lookup(ctx context.Context, f audio.Fingerprint) ([]Candidate, error) {
	var response struct {
		Status  string
		Results []struct {
			Recordings []struct {
				ID, Title string
				Duration  int64
				Artists   []struct{ Name string }
			}
		}
	}
	params := url.Values{"client": {p.key}, "duration": {strconv.Itoa(f.Duration)}, "fingerprint": {f.Value}, "meta": {"recordings"}}
	if err := p.client.JSON(ctx, http.MethodPost, "https://api.acoustid.org/v2/lookup", params, nil, &response); err != nil {
		return nil, err
	}
	if response.Status != "ok" {
		return nil, ErrUnavailable
	}
	result := []Candidate{}
	for _, item := range response.Results {
		for _, recording := range item.Recordings {
			c := Candidate{Source: "AcoustID", RecordingID: recording.ID, DurationMS: recording.Duration * 1000,
				Tags: tags(recording.Title, "", ""), SourceURL: "https://musicbrainz.org/recording/" + url.PathEscape(recording.ID)}
			c.Tags["musicbrainz_recording_id"] = []string{recording.ID}
			for _, artist := range recording.Artists {
				c.Tags["artist"] = append(c.Tags["artist"], artist.Name)
			}
			result = append(result, c)
		}
	}
	return result, nil
}
