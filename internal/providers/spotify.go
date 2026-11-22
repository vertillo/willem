package providers

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"
)

type Spotify struct {
	client             *Client
	base, tokenURL     string
	id, secret, market string
	mu                 sync.Mutex
	token              string
	expiry             time.Time
}

func NewSpotify(client *Client, id, secret, market string) *Spotify {
	if market == "" {
		market = "IT"
	}
	return &Spotify{client: client, base: "https://api.spotify.com/v1", tokenURL: "https://accounts.spotify.com/api/token", id: id, secret: secret, market: market}
}

func (p *Spotify) auth(ctx context.Context) (http.Header, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.token == "" || !time.Now().Before(p.expiry) {
		var response struct {
			Token   string `json:"access_token"`
			Expires int    `json:"expires_in"`
		}
		h := http.Header{"Authorization": {"Basic " + base64.StdEncoding.EncodeToString([]byte(p.id+":"+p.secret))}}
		err := p.client.JSON(ctx, http.MethodPost, p.tokenURL, url.Values{"grant_type": {"client_credentials"}}, h, &response)
		if err != nil {
			return nil, err
		}
		if response.Token == "" {
			return nil, ErrUnavailable
		}
		p.token = response.Token
		p.expiry = time.Now().Add(time.Duration(max(1, response.Expires-60)) * time.Second)
	}
	return http.Header{"Authorization": {"Bearer " + p.token}}, nil
}

type spotifyName struct{ Name string }
type spotifyImage struct{ URL string }
type spotifyAlbum struct {
	ID, Name    string
	ReleaseDate string `json:"release_date"`
	AlbumType   string `json:"album_type"`
	TotalTracks int    `json:"total_tracks"`
	Images      []spotifyImage
	Artists     []spotifyName
	Tracks      struct {
		Items []spotifyTrack
		Next  string
	}
	ExternalURLs struct{ Spotify string } `json:"external_urls"`
}
type spotifyTrack struct {
	ID, Name     string
	Artists      []spotifyName
	Album        *spotifyAlbum
	DurationMS   int64                    `json:"duration_ms"`
	TrackNumber  int                      `json:"track_number"`
	DiscNumber   int                      `json:"disc_number"`
	ExternalURLs struct{ Spotify string } `json:"external_urls"`
}

func (t spotifyTrack) candidate() Candidate {
	c := Candidate{Source: "Spotify", RecordingID: t.ID, TrackPosition: t.TrackNumber, DiscPosition: t.DiscNumber, DurationMS: t.DurationMS, SourceURL: t.ExternalURLs.Spotify}
	if c.SourceURL == "" && t.ID != "" {
		c.SourceURL = "https://open.spotify.com/track/" + url.PathEscape(t.ID)
	}
	c.Tags = tags(t.Name, "", "")
	if t.TrackNumber > 0 {
		c.Tags["track"] = []string{strconv.Itoa(t.TrackNumber)}
	}
	if t.DiscNumber > 0 {
		c.Tags["disc"] = []string{strconv.Itoa(t.DiscNumber)}
	}
	for _, artist := range t.Artists {
		c.Tags["artist"] = append(c.Tags["artist"], artist.Name)
	}
	if t.Album != nil {
		c.ReleaseID = t.Album.ID
		c.Tags["album"] = []string{t.Album.Name}
		if t.Album.TotalTracks > 0 {
			c.Tags["tracktotal"] = []string{strconv.Itoa(t.Album.TotalTracks)}
		}
		if t.Album.AlbumType == "compilation" {
			c.Tags["compilation"] = []string{"true"}
		}
		if len(t.Album.Artists) > 0 {
			c.Tags["albumartist"] = []string{t.Album.Artists[0].Name}
		}
		if len(t.Album.ReleaseDate) >= 4 {
			c.Tags["year"] = []string{t.Album.ReleaseDate[:4]}
			if len(t.Album.ReleaseDate) > 4 {
				c.Tags["date"] = []string{t.Album.ReleaseDate}
			}
		}
		if len(t.Album.Images) > 0 {
			c.ArtworkURL = t.Album.Images[0].URL
		}
	}
	return c
}

func (p *Spotify) Search(ctx context.Context, q Query) ([]Candidate, error) {
	h, err := p.auth(ctx)
	if err != nil {
		return nil, err
	}
	var response struct {
		Tracks struct{ Items []spotifyTrack }
	}
	params := url.Values{"q": {q.searchText()}, "type": {"track"}, "limit": {"10"}, "market": {p.market}}
	if err = p.client.JSON(ctx, http.MethodGet, endpoint(p.base, "/search", params), nil, h, &response); err != nil {
		return nil, err
	}
	candidates := make([]Candidate, 0, len(response.Tracks.Items))
	for _, item := range response.Tracks.Items {
		candidates = append(candidates, item.candidate())
	}
	return candidates, nil
}

func (p *Spotify) Release(ctx context.Context, id string) (Release, error) {
	if err := emptyID(id); err != nil {
		return Release{}, err
	}
	h, err := p.auth(ctx)
	if err != nil {
		return Release{}, err
	}
	var album spotifyAlbum
	if err = p.client.JSON(ctx, http.MethodGet, endpoint(p.base, "/albums/"+url.PathEscape(id), url.Values{"market": {p.market}}), nil, h, &album); err != nil {
		return Release{}, err
	}
	release := Release{Source: "Spotify", ID: id, Tags: tags("", "", album.Name), SourceURL: album.ExternalURLs.Spotify}
	if len(album.Images) > 0 {
		release.ArtworkURL = album.Images[0].URL
	}
	for _, artist := range album.Artists {
		release.Tags["artist"] = append(release.Tags["artist"], artist.Name)
	}
	items := album.Tracks.Items
	for offset, next := len(items), album.Tracks.Next; next != "" && offset < 500; offset = len(items) {
		params := url.Values{"market": {p.market}, "limit": {"50"}, "offset": {strconv.Itoa(offset)}}
		var page struct {
			Items []spotifyTrack
			Next  string
		}
		err = p.client.JSON(ctx, http.MethodGet, endpoint(p.base, "/albums/"+url.PathEscape(id)+"/tracks", params), nil, h, &page)
		if err != nil {
			return Release{}, err
		}
		items = append(items, page.Items...)
		next = page.Next
		if len(page.Items) == 0 {
			break
		}
	}
	for index, track := range items {
		track.Album = &album
		item := track.candidate()
		item.ReleasePosition = index + 1
		release.Tracks = append(release.Tracks, item)
	}
	return release, nil
}

func (p *Spotify) Recording(ctx context.Context, id string) ([]Candidate, error) {
	headers, err := p.auth(ctx)
	if err != nil {
		return nil, err
	}
	var track spotifyTrack
	target := endpoint(p.base, "/tracks/"+url.PathEscape(id), url.Values{"market": {p.market}})
	if err = p.client.JSON(ctx, http.MethodGet, target, nil, headers, &track); err != nil {
		return nil, err
	}
	if track.ID == "" || track.Name == "" {
		return nil, ErrUnavailable
	}
	return []Candidate{track.candidate()}, nil
}
