package providers

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Discogs struct {
	client      *Client
	base, token string
}

func NewDiscogs(client *Client, token string) *Discogs {
	client.interval = time.Second
	return &Discogs{client: client, base: "https://api.discogs.com", token: token}
}

func (p *Discogs) headers() http.Header {
	return http.Header{"Authorization": {"Discogs token=" + p.token}}
}

func (p *Discogs) Search(ctx context.Context, q Query) ([]Candidate, error) {
	var decoded struct {
		Results []struct {
			ID         int64
			Title, URI string
			Cover      string `json:"cover_image"`
		}
	}
	params := url.Values{"q": {q.searchText()}, "type": {"release"}, "per_page": {"15"}}
	if err := p.client.JSON(ctx, http.MethodGet, endpoint(p.base, "/database/search", params), nil, p.headers(), &decoded); err != nil {
		return nil, err
	}
	items := make([]Candidate, 0, len(decoded.Results))
	for _, row := range decoded.Results {
		id := strconv.FormatInt(row.ID, 10)
		artist, album, ok := strings.Cut(row.Title, " - ")
		if !ok {
			artist, album = "", row.Title
		}
		items = append(items, Candidate{Source: "Discogs", ReleaseID: id, Tags: tags("", artist, album), ArtworkURL: row.Cover, SourceURL: "https://www.discogs.com/release/" + id})
	}
	return items, nil
}

func (p *Discogs) Release(ctx context.Context, id string) (Release, error) {
	if err := emptyID(id); err != nil {
		return Release{}, err
	}
	var response struct {
		Title, URI, Country string
		Year                int
		Artists             []struct{ Name string }
		Images              []struct{ URI string }
		Tracklist           []struct {
			Title, Position, Duration string
			Type                      string `json:"type_"`
			Artists                   []struct{ Name string }
		}
	}
	if err := p.client.JSON(ctx, http.MethodGet, p.base+"/releases/"+url.PathEscape(id), nil, p.headers(), &response); err != nil {
		return Release{}, err
	}
	artist := ""
	if len(response.Artists) > 0 {
		artist = response.Artists[0].Name
	}
	release := Release{Source: "Discogs", ID: id, Tags: tags("", artist, response.Title), SourceURL: response.URI}
	if len(response.Images) > 0 {
		release.ArtworkURL = response.Images[0].URI
	}
	if response.Year > 0 {
		release.Tags["year"] = []string{strconv.Itoa(response.Year)}
	}
	if response.Country != "" {
		release.Tags["country"] = []string{response.Country}
	}
	for _, item := range response.Tracklist {
		if item.Type != "track" || item.Title == "" {
			continue
		}
		name := artist
		if len(item.Artists) > 0 {
			name = item.Artists[0].Name
		}
		position := len(release.Tracks) + 1
		release.Tracks = append(release.Tracks, Candidate{Source: "Discogs", RecordingID: id + ":" + item.Position + ":" + strconv.Itoa(position), ReleaseID: id,
			TrackPosition: position, ReleasePosition: position, Tags: tags(item.Title, name, response.Title), DurationMS: discogsDuration(item.Duration),
			ArtworkURL: release.ArtworkURL, SourceURL: release.SourceURL})
	}
	return release, nil
}

func discogsDuration(input string) int64 {
	var seconds int64
	for _, field := range strings.Split(input, ":") {
		value, err := strconv.ParseInt(field, 10, 32)
		if err != nil || value < 0 {
			return 0
		}
		seconds = seconds*60 + value
	}
	return seconds * 1000
}
