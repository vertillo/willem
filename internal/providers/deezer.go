package providers

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

type Deezer struct {
	client *Client
	base   string
}

func NewDeezer(client *Client) *Deezer {
	return &Deezer{client: client, base: "https://api.deezer.com"}
}

type deezerRelease struct {
	ID          int64
	Title, Link string
	Cover       string `json:"cover_xl"`
	Artist      struct{ Name string }
	Tracks      struct{ Data []deezerTrack }
	Error       any
}

type deezerTrack struct {
	ID, Duration  int64
	Title, Link   string
	TrackPosition int `json:"track_position"`
	DiskNumber    int `json:"disk_number"`
	Artist        struct{ Name string }
	Album         deezerRelease
}

func (t deezerTrack) candidate() Candidate {
	releaseID := ""
	if t.Album.ID != 0 {
		releaseID = strconv.FormatInt(t.Album.ID, 10)
	}
	link := t.Link
	if link == "" && t.ID > 0 {
		link = "https://www.deezer.com/track/" + strconv.FormatInt(t.ID, 10)
	}
	return Candidate{Source: "Deezer", RecordingID: strconv.FormatInt(t.ID, 10), ReleaseID: releaseID,
		TrackPosition: t.TrackPosition, DiscPosition: t.DiskNumber, Tags: tags(t.Title, t.Artist.Name, t.Album.Title),
		DurationMS: t.Duration * 1000, ArtworkURL: t.Album.Cover, SourceURL: link}
}

func (p *Deezer) Search(ctx context.Context, q Query) ([]Candidate, error) {
	var response struct {
		Data  []deezerTrack
		Error any
	}
	if err := p.client.JSON(ctx, http.MethodGet, endpoint(p.base, "/search", url.Values{"q": {q.searchText()}, "limit": {"25"}}), nil, nil, &response); err != nil {
		return nil, err
	}
	if response.Error != nil {
		return nil, ErrUnavailable
	}
	result := make([]Candidate, 0, len(response.Data))
	for _, item := range response.Data {
		result = append(result, item.candidate())
	}
	return result, nil
}

func (p *Deezer) SearchAlbums(ctx context.Context, q Query) ([]Candidate, error) {
	var response struct {
		Data  []deezerRelease
		Error any
	}
	params := url.Values{"q": {q.searchText()}, "limit": {"3"}}
	if err := p.client.JSON(ctx, http.MethodGet, endpoint(p.base, "/search/album", params), nil, nil, &response); err != nil {
		return nil, err
	}
	if response.Error != nil {
		return nil, ErrUnavailable
	}
	var rows []Candidate
	for _, release := range response.Data {
		if release.ID > 0 {
			rows = append(rows, Candidate{Source: "Deezer", ReleaseID: strconv.FormatInt(release.ID, 10)})
		}
	}
	return rows, nil
}

func (p *Deezer) Release(ctx context.Context, id string) (Release, error) {
	if err := emptyID(id); err != nil {
		return Release{}, err
	}
	var album deezerRelease
	if err := p.client.JSON(ctx, http.MethodGet, p.base+"/album/"+url.PathEscape(id), nil, nil, &album); err != nil {
		return Release{}, err
	}
	if album.Error != nil {
		return Release{}, ErrUnavailable
	}
	r := Release{Source: "Deezer", ID: id, Tags: tags("", album.Artist.Name, album.Title), ArtworkURL: album.Cover, SourceURL: album.Link}
	tracks := album.Tracks.Data
	if len(tracks) >= 25 {
		for offset := 0; offset < 500; {
			var page struct {
				Data  []deezerTrack
				Next  string
				Error any
			}
			params := url.Values{"limit": {"100"}, "index": {strconv.Itoa(offset)}}
			if err := p.client.JSON(ctx, http.MethodGet, endpoint(p.base, "/album/"+url.PathEscape(id)+"/tracks", params), nil, nil, &page); err != nil {
				return Release{}, err
			}
			if page.Error != nil {
				return Release{}, ErrUnavailable
			}
			if offset == 0 {
				tracks = nil
			}
			tracks = append(tracks, page.Data...)
			offset += len(page.Data)
			if len(page.Data) == 0 || strings.TrimSpace(page.Next) == "" {
				break
			}
		}
	}
	for i, item := range tracks {
		item.Album = album
		candidate := item.candidate()
		candidate.ReleasePosition = i + 1
		r.Tracks = append(r.Tracks, candidate)
	}
	return r, nil
}

func (p *Deezer) Recording(ctx context.Context, id string) ([]Candidate, error) {
	var track deezerTrack
	if err := p.client.JSON(ctx, http.MethodGet, p.base+"/track/"+url.PathEscape(id), nil, nil, &track); err != nil {
		return nil, err
	}
	if track.ID == 0 || track.Title == "" {
		return nil, ErrUnavailable
	}
	return []Candidate{track.candidate()}, nil
}
