package providers

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"strings"
)

var ErrCatalogLink = errors.New("paste a supported track or release link")
var spotifyID = regexp.MustCompile(`^[A-Za-z0-9]{22}$`)
var catalogLocale = regexp.MustCompile(`^[a-z]{2}$`)
var numericID = regexp.MustCompile(`^[1-9][0-9]{0,17}$`)
var musicBrainzID = regexp.MustCompile(`(?i)^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)

type CatalogLink struct {
	Source  string
	ID      string
	Release bool
}

func ParseCatalogLink(raw string) (CatalogLink, error) {
	if len(raw) > 2048 {
		return CatalogLink{}, ErrCatalogLink
	}
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.User != nil || (u.Port() != "" && u.Port() != "443") {
		return CatalogLink{}, ErrCatalogLink
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	host := strings.ToLower(u.Hostname())
	if len(parts) == 3 && ((host == "open.spotify.com" && strings.HasPrefix(parts[0], "intl-")) ||
		((host == "www.deezer.com" || host == "deezer.com" || host == "www.discogs.com" || host == "discogs.com") && catalogLocale.MatchString(parts[0]))) {
		parts = parts[1:]
	}
	if len(parts) != 2 {
		return CatalogLink{}, ErrCatalogLink
	}
	kind, id := parts[0], parts[1]
	switch host {
	case "open.spotify.com":
		if (kind == "track" || kind == "album") && spotifyID.MatchString(id) {
			return CatalogLink{"Spotify", id, kind == "album"}, nil
		}
	case "deezer.com", "www.deezer.com":
		if (kind == "track" || kind == "album") && numericID.MatchString(id) {
			return CatalogLink{"Deezer", id, kind == "album"}, nil
		}
	case "musicbrainz.org", "www.musicbrainz.org":
		if (kind == "recording" || kind == "release") && musicBrainzID.MatchString(id) {
			return CatalogLink{"MusicBrainz", strings.ToLower(id), kind == "release"}, nil
		}
	case "discogs.com", "www.discogs.com":
		id, _, _ = strings.Cut(id, "-")
		if kind == "release" && numericID.MatchString(id) {
			return CatalogLink{"Discogs", id, true}, nil
		}
	default:
		if link, ok := bandcampCatalogLink(u); ok {
			return link, nil
		}
	}
	return CatalogLink{}, ErrCatalogLink
}

func (link CatalogLink) Lookup(ctx context.Context, provider Provider) ([]Candidate, error) {
	if link.Release {
		release, err := provider.Release(ctx, link.ID)
		return release.Tracks, err
	}
	lookup, ok := provider.(interface {
		Recording(context.Context, string) ([]Candidate, error)
	})
	if !ok {
		return nil, ErrUnavailable
	}
	return lookup.Recording(ctx, link.ID)
}
