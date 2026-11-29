package providers

import (
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

func TestLiveBandcampLinks(t *testing.T) {
	if os.Getenv("WILLEM_LIVE") != "1" {
		t.Skip("live checks are opt-in")
	}
	bandcamp := NewBandcamp()
	for _, tc := range []struct {
		url   string
		count int
	}{
		{"https://kinggizzard.bandcamp.com/album/polygondwanaland", 10},
		{"https://kinggizzard.bandcamp.com/track/crumbling-castle", 1},
	} {
		link, err := ParseCatalogLink(tc.url)
		if err != nil {
			t.Fatal(err)
		}
		rows, err := link.Lookup(t.Context(), bandcamp)
		if err != nil || len(rows) != tc.count || len(rows[0].Tags["artist"]) == 0 || rows[0].DurationMS == 0 || rows[0].ArtworkURL == "" {
			t.Fatalf("%s: got %d candidates and error %v", tc.url, len(rows), err)
		}
		if link.Release {
			cover, err := DownloadArtwork(t.Context(), rows[0].ArtworkURL)
			if err != nil || len(cover) == 0 {
				t.Fatalf("could not download Bandcamp cover: %v", err)
			}
		}
	}
}

type bandcampTestTransport func(*http.Request) (*http.Response, error)

func (f bandcampTestTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestBandcampLookups(t *testing.T) {
	bandcamp := NewBandcamp()
	bandcamp.http.Transport = bandcampTestTransport(func(req *http.Request) (*http.Response, error) {
		var metadata string
		switch req.URL.Path {
		case "/album/collection":
			metadata = `{"@type":"MusicAlbum","name":"Collection","byArtist":{"name":"Label"},"datePublished":"17 Nov 2017 00:00:00 GMT","track":{"itemListElement":[{"position":1,"item":{"@id":"https://demo.bandcamp.com/track/first","name":"First","duration":"P00H03M14S","byArtist":{"name":"Guest"}}},{"position":2,"item":{"@id":"https://demo.bandcamp.com/track/second","name":"Second"}}]},"image":"https://f4.bcbits.com/img/a123.jpg"}`
		case "/track/first":
			metadata = `{"@type":"MusicRecording","name":"First","duration":"PT3M14.5S","byArtist":{"name":"Guest"},"additionalProperty":[{"name":"tracknum","value":1}],"inAlbum":{"name":"Collection","@id":"https://demo.bandcamp.com/album/collection"},"image":"https://f4.bcbits.com/img/a123.jpg"}`
		default:
			t.Fatalf("unexpected URL %s", req.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("<script type=\"application/ld+json\">" + metadata + "</script>"))}, nil
	})
	for _, path := range []string{"album/collection", "track/first"} {
		link, err := ParseCatalogLink("https://demo.bandcamp.com/" + path)
		if err != nil {
			t.Fatal(err)
		}
		rows, err := link.Lookup(t.Context(), bandcamp)
		if err != nil || len(rows) == 0 {
			t.Fatalf("%s: rows=%+v err=%v", path, rows, err)
		}
		first := rows[0]
		if first.Source != "Bandcamp" || first.Tags["title"][0] != "First" || first.Tags["album"][0] != "Collection" ||
			first.Tags["artist"][0] != "Guest" || first.TrackPosition != 1 || first.SourceURL != "https://demo.bandcamp.com/track/first" ||
			first.ReleaseID != "https://demo.bandcamp.com/album/collection" || first.ArtworkURL != "https://f4.bcbits.com/img/a123.jpg" {
			t.Fatalf("%s: unexpected candidate %+v", path, first)
		}
		if link.Release {
			if len(rows) != 2 || first.DurationMS != 194000 || first.Tags["date"][0] != "2017-11-17" || rows[1].TrackPosition != 2 || rows[1].Tags["artist"][0] != "Label" {
				t.Fatalf("%s: unexpected album %+v", path, rows)
			}
		} else if len(rows) != 1 || first.DurationMS != 194500 {
			t.Fatalf("%s: unexpected track %+v", path, rows)
		}
	}
}

func TestBandcampLookupFailures(t *testing.T) {
	for _, tc := range []struct {
		name           string
		status         int
		body, redirect string
		want           error
	}{
		{name: "not found", status: 404, want: HTTPError{404}},
		{name: "upstream unavailable", status: 503, want: HTTPError{503}},
		{name: "missing track", status: 200, body: `<script type="application/ld+json">{"@type":"MusicRecording"}</script>`, want: ErrBandcampMetadata},
		{name: "redirect outside Bandcamp", status: 302, redirect: "https://127.0.0.1/track/test", want: ErrCatalogLink},
		{name: "redirect to wrong content", status: 302, redirect: "https://demo.bandcamp.com/album/test", want: ErrCatalogLink},
		{name: "oversized response", status: 200, body: strings.Repeat("x", maxResponseSize+1), want: ErrUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bandcamp := NewBandcamp()
			requests := 0
			bandcamp.http.Transport = bandcampTestTransport(func(req *http.Request) (*http.Response, error) {
				requests++
				header := make(http.Header)
				header.Set("Location", tc.redirect)
				return &http.Response{StatusCode: tc.status, Header: header, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
			})
			_, err := bandcamp.Recording(t.Context(), "https://demo.bandcamp.com/track/test")
			if !errors.Is(err, tc.want) || requests != 1 {
				t.Fatalf("requests=%d err=%v, want %v", requests, err, tc.want)
			}
		})
	}
}
