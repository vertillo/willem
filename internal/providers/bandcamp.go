package providers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const BandcampSource = "Bandcamp"

var ErrBandcampMetadata = errors.New("Bandcamp page has no usable public track metadata")

var (
	bandcampHost     = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.bandcamp\.com$`)
	bandcampSlug     = regexp.MustCompile(`^[a-zA-Z0-9-]+$`)
	bandcampCDN      = regexp.MustCompile(`^[a-z][0-9]+\.bcbits\.com$`)
	bandcampJSONLD   = regexp.MustCompile(`(?is)<script\b[^>]*\s+type\s*=\s*["']application/ld\+json["'][^>]*>(.*?)</script\s*>`)
	bandcampDuration = regexp.MustCompile(`^PT?(?:([0-9]+)H)?(?:([0-9]+)M)?(?:([0-9]+(?:\.[0-9]+)?)S)?$`)
)

type Bandcamp struct {
	http *http.Client
}

func NewBandcamp() *Bandcamp {
	return &Bandcamp{http: &http.Client{
		Transport: &http.Transport{DialContext: dialPublicIP},
		Timeout:   10 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			target, ok := bandcampCatalogLink(req.URL)
			original, _ := bandcampCatalogLink(via[0].URL)
			if len(via) > 4 || !ok || target.Release != original.Release {
				return ErrCatalogLink
			}
			return nil
		},
	}}
}

func bandcampCatalogLink(u *url.URL) (CatalogLink, bool) {
	host := strings.ToLower(u.Hostname())
	if u.Scheme != "https" || u.User != nil || (u.Port() != "" && u.Port() != "443") || !bandcampHost.MatchString(host) {
		return CatalogLink{}, false
	}
	kind, slug, ok := strings.Cut(strings.TrimSuffix(strings.TrimPrefix(u.Path, "/"), "/"), "/")
	if !ok || (kind != "track" && kind != "album") || !bandcampSlug.MatchString(slug) {
		return CatalogLink{}, false
	}
	return CatalogLink{Source: BandcampSource, ID: "https://" + host + "/" + kind + "/" + slug, Release: kind == "album"}, true
}

func isBandcampArtwork(u *url.URL) bool {
	return u.Scheme == "https" && u.User == nil && (u.Port() == "" || u.Port() == "443") &&
		bandcampCDN.MatchString(strings.ToLower(u.Hostname())) && strings.HasPrefix(u.Path, "/img/")
}

type bandcampMetadata struct {
	ID       string `json:"@id"`
	Type     string `json:"@type"`
	Name     string
	Image    string
	ByArtist struct{ Name string }
	InAlbum  struct {
		ID   string `json:"@id"`
		Name string
	}
	Duration, DatePublished string
	AdditionalProperty      []struct {
		Name  string
		Value json.RawMessage
	}
	Track struct {
		ItemListElement []struct {
			Position int
			Item     bandcampMetadata
		}
	}
}

func (p *Bandcamp) Search(context.Context, Query) ([]Candidate, error) {
	return nil, ErrUnavailable
}

func (p *Bandcamp) page(ctx context.Context, rawURL string, release bool) (bandcampMetadata, string, error) {
	var metadata bandcampMetadata
	link, err := ParseCatalogLink(rawURL)
	if err != nil || link.Source != BandcampSource || link.Release != release {
		return metadata, "", ErrCatalogLink
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link.ID, nil)
	if err != nil {
		return metadata, "", err
	}
	req.Header.Set("Accept", "text/html")
	response, err := p.http.Do(req)
	if err != nil {
		return metadata, "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return metadata, "", HTTPError{response.StatusCode}
	}
	payload, err := io.ReadAll(io.LimitReader(response.Body, maxResponseSize+1))
	if err != nil || len(payload) > maxResponseSize {
		return metadata, "", ErrUnavailable
	}
	wantType := "MusicRecording"
	if release {
		wantType = "MusicAlbum"
	}
	// shortcut: public JSON-LD is the only page format supported, add a fallback if Bandcamp changes its schema.
	for _, match := range bandcampJSONLD.FindAllSubmatch(payload, -1) {
		var found bandcampMetadata
		if json.Unmarshal(match[1], &found) == nil && found.Type == wantType && strings.TrimSpace(found.Name) != "" {
			metadata = found
			if response.Request != nil {
				if final, ok := bandcampCatalogLink(response.Request.URL); ok {
					link = final
				}
			}
			return metadata, link.ID, nil
		}
	}
	return metadata, "", ErrBandcampMetadata
}

func bandcampEntity(raw string, release bool) string {
	link, err := ParseCatalogLink(raw)
	if err == nil && link.Source == BandcampSource && link.Release == release {
		return link.ID
	}
	return ""
}

func bandcampDate(value string) string {
	for _, layout := range []string{"02 Jan 2006 15:04:05 MST", time.DateOnly, time.RFC3339} {
		if date, err := time.Parse(layout, value); err == nil {
			return date.Format(time.DateOnly)
		}
	}
	return ""
}

func (m bandcampMetadata) candidate(c Candidate, artist, album, date string) Candidate {
	c.Source = BandcampSource
	c.Tags = tags(strings.TrimSpace(m.Name), strings.TrimSpace(artist), strings.TrimSpace(album))
	if date != "" {
		c.Tags["date"] = []string{date}
		c.Tags["year"] = []string{date[:4]}
	}
	if parts := bandcampDuration.FindStringSubmatch(m.Duration); parts != nil {
		duration, _ := time.ParseDuration("0" + parts[1] + "h0" + parts[2] + "m0" + parts[3] + "s")
		c.DurationMS = duration.Milliseconds()
	}
	return c
}

func bandcampArtwork(raw string) string {
	if parsed, err := url.Parse(raw); err == nil && isBandcampArtwork(parsed) {
		return parsed.String()
	}
	return ""
}

func (p *Bandcamp) Recording(ctx context.Context, rawURL string) ([]Candidate, error) {
	track, trackURL, err := p.page(ctx, rawURL, false)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(track.ByArtist.Name) == "" {
		return nil, ErrBandcampMetadata
	}
	var position int
	for _, property := range track.AdditionalProperty {
		if property.Name == "tracknum" {
			_ = json.Unmarshal(property.Value, &position)
			break
		}
	}
	candidate := track.candidate(Candidate{
		RecordingID: trackURL, ReleaseID: bandcampEntity(track.InAlbum.ID, true), SourceURL: trackURL,
		ArtworkURL: bandcampArtwork(track.Image), TrackPosition: max(position, 0),
	}, track.ByArtist.Name, track.InAlbum.Name, bandcampDate(track.DatePublished))
	return []Candidate{candidate}, nil
}

func (p *Bandcamp) Release(ctx context.Context, rawURL string) (Release, error) {
	album, albumURL, err := p.page(ctx, rawURL, true)
	if err != nil {
		return Release{}, err
	}
	artwork, date := bandcampArtwork(album.Image), bandcampDate(album.DatePublished)
	release := Release{Source: BandcampSource, ID: albumURL, SourceURL: albumURL,
		Tags: tags("", album.ByArtist.Name, album.Name), ArtworkURL: artwork}
	for index, item := range album.Track.ItemListElement {
		track := item.Item
		artist := strings.TrimSpace(track.ByArtist.Name)
		if artist == "" {
			artist = strings.TrimSpace(album.ByArtist.Name)
		}
		if strings.TrimSpace(track.Name) == "" || artist == "" {
			continue
		}
		trackURL := bandcampEntity(track.ID, false)
		trackID, sourceURL := trackURL, trackURL
		if trackURL == "" {
			trackID, sourceURL = albumURL+"#track-"+strconv.Itoa(index+1), albumURL
		}
		position := item.Position
		if position <= 0 {
			position = index + 1
		}
		candidate := track.candidate(Candidate{
			RecordingID: trackID, ReleaseID: albumURL, SourceURL: sourceURL, ArtworkURL: artwork,
			TrackPosition: position, ReleasePosition: index + 1, ReleaseTrackID: strconv.Itoa(index + 1),
		}, artist, album.Name, date)
		release.Tracks = append(release.Tracks, candidate)
	}
	if len(release.Tracks) == 0 {
		return Release{}, ErrBandcampMetadata
	}
	return release, nil
}
