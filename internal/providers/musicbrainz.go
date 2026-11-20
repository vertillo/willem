package providers

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type MusicBrainz struct {
	client *Client
	base   string
}

func NewMusicBrainz(client *Client) *MusicBrainz {
	client.interval = time.Second
	return &MusicBrainz{client: client, base: "https://musicbrainz.org/ws/2"}
}

type mbArtist struct {
	Name, Joinphrase string
	Artist           struct{ ID, Name string }
}
type mbRecording struct {
	ID, Title, Disambiguation string
	Length                    int64
	Artists                   []mbArtist `json:"artist-credit"`
	Releases                  []mbRelease
}
type mbRelease struct {
	ID, Title, Date, Country, Disambiguation string
	Artists                                  []mbArtist `json:"artist-credit"`
	Media                                    []struct {
		Position int
		Tracks   []struct {
			ID, Title string
			Position  int
			Length    int64
			Recording mbRecording
		}
	}
}

func credits(artists []mbArtist) string {
	var text strings.Builder
	for _, credit := range artists {
		name := credit.Name
		if name == "" {
			name = credit.Artist.Name
		}
		text.WriteString(name)
		text.WriteString(credit.Joinphrase)
	}
	return text.String()
}

func (r mbRecording) candidate(release mbRelease) Candidate {
	c := Candidate{Source: "MusicBrainz", RecordingID: r.ID, ReleaseID: release.ID, Tags: tags(r.Title, credits(r.Artists), release.Title), DurationMS: r.Length, SourceURL: "https://musicbrainz.org/recording/" + url.PathEscape(r.ID)}
	c.Tags["musicbrainz_recording_id"] = []string{r.ID}
	if r.Disambiguation != "" {
		c.Tags["disambiguation"] = []string{r.Disambiguation}
	}
	if release.ID != "" {
		c.Tags["musicbrainz_album_id"] = []string{release.ID}
		c.ArtworkURL = "https://coverartarchive.org/release/" + url.PathEscape(release.ID) + "/front"
	}
	if release.Date != "" {
		c.Tags["date"] = []string{release.Date}
		if len(release.Date) >= 4 {
			c.Tags["year"] = []string{release.Date[:4]}
		}
	}
	return c
}

func (p *MusicBrainz) Search(ctx context.Context, q Query) ([]Candidate, error) {
	var response struct{ Recordings []mbRecording }
	params := url.Values{"fmt": {"json"}, "limit": {"15"}, "query": {q.searchText()}}
	if err := p.client.JSON(ctx, http.MethodGet, endpoint(p.base, "/recording", params), nil, nil, &response); err != nil {
		return nil, err
	}
	result := make([]Candidate, 0, len(response.Recordings))
	for _, r := range response.Recordings {
		if len(r.Releases) == 0 {
			result = append(result, r.candidate(mbRelease{}))
			continue
		}
		for _, release := range r.Releases[:min(len(r.Releases), 3)] {
			result = append(result, r.candidate(release))
		}
	}
	return result, nil
}

func (p *MusicBrainz) Release(ctx context.Context, id string) (Release, error) {
	if err := emptyID(id); err != nil {
		return Release{}, err
	}
	var response mbRelease
	params := url.Values{"fmt": {"json"}, "inc": {"recordings+artist-credits"}}
	if err := p.client.JSON(ctx, http.MethodGet, endpoint(p.base, "/release/"+url.PathEscape(id), params), nil, nil, &response); err != nil {
		return Release{}, err
	}
	release := Release{Source: "MusicBrainz", ID: id, Tags: tags("", credits(response.Artists), response.Title), ArtworkURL: "https://coverartarchive.org/release/" + url.PathEscape(id) + "/front", SourceURL: "https://musicbrainz.org/release/" + url.PathEscape(id)}
	if response.Date != "" {
		release.Tags["date"] = []string{response.Date}
		if len(response.Date) >= 4 {
			release.Tags["year"] = []string{response.Date[:4]}
		}
	}
	if response.Country != "" {
		release.Tags["country"] = []string{response.Country}
	}
	if response.Disambiguation != "" {
		release.Tags["albumdisambig"] = []string{response.Disambiguation}
	}
	release.Tags["disctotal"] = []string{strconv.Itoa(len(response.Media))}
	for _, medium := range response.Media {
		for _, track := range medium.Tracks {
			item := track.Recording.candidate(response)
			item.ReleaseTrackID = track.ID
			item.TrackPosition = track.Position
			item.DiscPosition = medium.Position
			item.ReleasePosition = len(release.Tracks) + 1
			if track.Title != "" {
				item.Tags["title"] = []string{track.Title}
			}
			if track.Length > 0 {
				item.DurationMS = track.Length
			}
			release.Tracks = append(release.Tracks, item)
		}
	}
	return release, nil
}

func (p *MusicBrainz) Recording(ctx context.Context, id string) ([]Candidate, error) {
	var recording mbRecording
	params := url.Values{"fmt": {"json"}, "inc": {"releases+artist-credits"}}
	if err := p.client.JSON(ctx, http.MethodGet, endpoint(p.base, "/recording/"+url.PathEscape(id), params), nil, nil, &recording); err != nil {
		return nil, err
	}
	if recording.ID == "" || recording.Title == "" {
		return nil, ErrUnavailable
	}
	if len(recording.Releases) == 0 {
		return []Candidate{recording.candidate(mbRelease{})}, nil
	}
	rows := make([]Candidate, 0, len(recording.Releases))
	for _, release := range recording.Releases {
		rows = append(rows, recording.candidate(release))
	}
	return rows, nil
}
