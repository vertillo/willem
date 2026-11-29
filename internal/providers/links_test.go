package providers

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCatalogLinkAcceptsOnlySupportedEntities(t *testing.T) {
	for _, tc := range []struct {
		raw, source, id string
		release         bool
	}{
		{"https://open.spotify.com/intl-it/track/4WKGd7naDX5LV3YhNA57e9?si=abc", "Spotify", "4WKGd7naDX5LV3YhNA57e9", false},
		{"https://www.deezer.com/it/track/123", "Deezer", "123", false},
		{"https://musicbrainz.org/recording/3bd76d40-7f0e-36b7-9348-91a33afee20e", "MusicBrainz", "3bd76d40-7f0e-36b7-9348-91a33afee20e", false},
		{"https://www.discogs.com/it/release/24857960-Badflite-Blue", "Discogs", "24857960", true},
		{"https://www.discogs.com/release/123-Some-Release", "Discogs", "123", true},
		{"https://Artist.bandcamp.com/track/a-track?from=search#purchase", "Bandcamp", "https://artist.bandcamp.com/track/a-track", false},
		{"https://artist.bandcamp.com/album/a-release/", "Bandcamp", "https://artist.bandcamp.com/album/a-release", true},
	} {
		link, err := ParseCatalogLink(tc.raw)
		if err != nil || link.Source != tc.source || link.ID != tc.id || link.Release != tc.release {
			t.Errorf("%q: %+v %v", tc.raw, link, err)
		}
	}
	for _, raw := range []string{"https://127.0.0.1/track/123", "https://www.deezer.com@host.test/track/123", "https://www.deezer.com/track/123%2f456", "https://www.deezer.com:123/track/12", "https://musicbrainz.org/artist/1234", "https://www.discogs.com/it/master/123", "https://www.discogs.com/it/release/a-test"} {
		if _, err := ParseCatalogLink(raw); err == nil {
			t.Errorf("accepted %q", raw)
		}
	}
	for _, raw := range []string{
		"https://bandcamp.com/album/test", "https://artist.bandcamp.com.evil.example/album/test",
		"https://artist.bandcamp.com:8080/track/test", "https://artist.bandcamp.com/track/test%2fhidden",
		"https://artist.bandcamp.com/album/..", "http://artist.bandcamp.com/track/test",
	} {
		if _, err := ParseCatalogLink(raw); err == nil {
			t.Errorf("accepted Bandcamp URL %q", raw)
		}
	}
}

func TestCatalogLinkLookups(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload string
		switch r.URL.Path {
		case "/token":
			payload = `{"access_token":"test-token","expires_in":3600}`
		case "/tracks/4WKGd7naDX5LV3YhNA57e9":
			payload = `{"id":"4WKGd7naDX5LV3YhNA57e9","name":"Spotify match","external_urls":{"spotify":"https://open.spotify.com/track/4WKGd7naDX5LV3YhNA57e9"}}`
		case "/track/123":
			payload = `{"id":123,"title":"Deezer match","album":{"id":456,"cover_xl":"https://cdn-images.dzcdn.net/cover.jpg"}}`
		case "/recording/3bd76d40-7f0e-36b7-9348-91a33afee20e":
			payload = `{"id":"3bd76d40-7f0e-36b7-9348-91a33afee20e","title":"Recording match"}`
		case "/release/3bd76d40-7f0e-36b7-9348-91a33afee20e":
			payload = `{"id":"3bd76d40-7f0e-36b7-9348-91a33afee20e","media":[{"position":1,"tracks":[
				{"id":"first-position","title":"First edit","position":1,"recording":{"id":"shared","title":"Original"}},
				{"id":"second-position","title":"Second edit","position":2,"recording":{"id":"shared","title":"Original"}}]}]}`
		case "/releases/123":
			payload = `{"title":"Release","tracklist":[{"type_":"track","position":"A1","title":"First track"},{"type_":"track","position":"B1","title":"Second track"}]}`
		default:
			http.NotFound(w, r)
			return
		}
		_, _ = io.WriteString(w, payload)
	}))
	defer server.Close()
	spotify := NewSpotify(NewClient(server.Client()), "test", "test", "IT")
	spotify.base, spotify.tokenURL = server.URL, server.URL+"/token"
	deezer := NewDeezer(NewClient(server.Client()))
	deezer.base = server.URL
	mb := NewMusicBrainz(NewClient(server.Client()))
	mb.base, mb.client.interval = server.URL, 0
	discogs := NewDiscogs(NewClient(server.Client()), "test")
	discogs.base, discogs.client.interval = server.URL, 0
	for _, tc := range []struct {
		raw      string
		provider Provider
		titles   []string
	}{
		{"https://open.spotify.com/track/4WKGd7naDX5LV3YhNA57e9", spotify, []string{"Spotify match"}},
		{"https://www.deezer.com/track/123", deezer, []string{"Deezer match"}},
		{"https://musicbrainz.org/recording/3bd76d40-7f0e-36b7-9348-91a33afee20e", mb, []string{"Recording match"}},
		{"https://musicbrainz.org/release/3bd76d40-7f0e-36b7-9348-91a33afee20e", mb, []string{"First edit", "Second edit"}},
		{"https://www.discogs.com/release/123", discogs, []string{"First track", "Second track"}},
	} {
		link, err := ParseCatalogLink(tc.raw)
		if err != nil {
			t.Fatal(err)
		}
		items, err := link.Lookup(t.Context(), tc.provider)
		if err != nil || len(items) != len(tc.titles) {
			t.Fatalf("%s returned %+v, %v", tc.raw, items, err)
		}
		seen := map[string]bool{}
		for i, item := range items {
			if seen[item.Key()] || item.Source != link.Source || item.Tags["title"][0] != tc.titles[i] {
				t.Fatalf("%s returned ambiguous or incorrect item %+v", tc.raw, item)
			}
			seen[item.Key()] = true
		}
	}
	link, _ := ParseCatalogLink("https://www.deezer.com/track/124")
	if _, err := link.Lookup(t.Context(), deezer); err == nil {
		t.Fatal("missing track was treated as a match")
	}
}
