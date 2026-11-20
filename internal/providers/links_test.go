package providers

import "testing"

func TestCatalogLinkAcceptsOnlySupportedEntities(t *testing.T) {
	for _, tc := range []struct {
		raw, source, id string
		release         bool
	}{
		{"https://open.spotify.com/intl-it/track/4WKGd7naDX5LV3YhNA57e9?si=abc", "Spotify", "4WKGd7naDX5LV3YhNA57e9", false},
		{"https://www.deezer.com/it/track/123", "Deezer", "123", false},
		{"https://musicbrainz.org/recording/3bd76d40-7f0e-36b7-9348-91a33afee20e", "MusicBrainz", "3bd76d40-7f0e-36b7-9348-91a33afee20e", false},
		{"https://www.discogs.com/release/123-Some-Release", "Discogs", "123", true},
	} {
		link, err := ParseCatalogLink(tc.raw)
		if err != nil || link.Source != tc.source || link.ID != tc.id || link.Release != tc.release {
			t.Errorf("%q: %+v %v", tc.raw, link, err)
		}
	}
	for _, raw := range []string{"https://127.0.0.1/track/123", "https://www.deezer.com@host.test/track/123", "https://www.deezer.com/track/123%2f456", "https://www.deezer.com:123/track/12", "https://musicbrainz.org/artist/1234"} {
		if _, err := ParseCatalogLink(raw); err == nil {
			t.Errorf("accepted %q", raw)
		}
	}
}
