package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"willem/internal/audio"
)

func TestProviderThrottle(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls < 3 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		fmt.Fprint(w, `{"data":[]}`)
	}))
	defer server.Close()
	client := NewClient(server.Client())
	var response map[string]any
	if err := client.JSON(t.Context(), http.MethodGet, server.URL, nil, nil, &response); err != nil || calls != 3 {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	never := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "20")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer never.Close()
	if err := client.JSON(ctx, http.MethodGet, never.URL, nil, nil, &response); err == nil {
		t.Fatal("expected throttled result")
	}
}

func TestDistinctEditions(t *testing.T) {
	response := `{"tracks":{"items":[
		{"id":"track-1","name":"Same","artists":[{"name":"Artist"}],"track_number":2,"disc_number":1,"album":{"id":"release-1","name":"Album","album_type":"compilation","total_tracks":8,"release_date":"2024-04-05","artists":[{"name":"Various Artists"}]}},
		{"id":"track-2","name":"Same","artists":[{"name":"Artist"}],"album":{"id":"release-2","name":"Album"}}
	]}}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/token" {
			fmt.Fprint(w, `{"access_token":"test-token","expires_in":3600}`)
			return
		}
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("missing bearer credential")
		}
		fmt.Fprint(w, response)
	}))
	defer server.Close()
	provider := NewSpotify(NewClient(server.Client()), "id", "secret", "IT")
	provider.base, provider.tokenURL = server.URL, server.URL+"/token"
	items, err := provider.Search(t.Context(), Query{Text: "Same Artist"})
	if err != nil || len(items) != 2 || items[0].Key() == items[1].Key() {
		t.Fatalf("edition identity lost: %+v, %v", items, err)
	}
	for key, want := range map[string]string{"albumartist": "Various Artists", "date": "2024-04-05", "year": "2024", "track": "2", "disc": "1", "tracktotal": "8", "compilation": "true"} {
		got := items[0].Tags[key]
		if len(got) != 1 || got[0] != want {
			t.Errorf("Spotify %s = %v, want %q", key, got, want)
		}
	}
}

func TestProviderNormalization(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search" || r.URL.Query().Get("q") != "Björk Jóga" {
			t.Errorf("unexpected catalog request")
		}
		fmt.Fprint(w, `{"data":[{"id":123,"title":"Jóga","duration":305,"artist":{"name":"Björk"},"album":{"id":456,"title":"Homogenic"}}]}`)
	}))
	defer server.Close()
	provider := NewDeezer(NewClient(server.Client()))
	provider.base = server.URL
	items, err := provider.Search(t.Context(), Query{Text: "Björk Jóga"})
	if err != nil || len(items) != 1 || items[0].RecordingID != "123" || items[0].ReleaseID != "456" || items[0].DurationMS != 305000 || items[0].Tags["artist"][0] != "Björk" {
		t.Fatalf("unexpected normalization: %+v, %v", items, err)
	}
	if _, err := json.Marshal(items); err != nil {
		t.Fatal(err)
	}
}

func TestLiveProviders(t *testing.T) {
	if os.Getenv("WILLEM_LIVE") != "1" {
		t.Skip("live checks are opt-in")
	}
	for name, provider := range Configured(os.Getenv) {
		if name == BandcampSource {
			continue
		}
		t.Run(name, func(t *testing.T) {
			items, err := provider.Search(t.Context(), Query{Text: "Daft Punk One More Time"})
			if err != nil || len(items) == 0 {
				t.Fatalf("search unavailable: %v", err)
			}
			for _, candidate := range items {
				if candidate.ReleaseID == "" {
					continue
				}
				release, err := provider.Release(t.Context(), candidate.ReleaseID)
				if err != nil || len(release.Tracks) == 0 {
					t.Fatalf("release lookup unavailable: %v", err)
				}
				t.Logf("search and release succeeded, artwork reference present: %v", release.ArtworkURL != "")
				return
			}
			t.Fatal("search never returned a release reference")
		})
	}
}

func TestDiscogsReleaseTracksSkipHeadings(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"title":"Release","tracklist":[{"type_":"heading","title":"Side A"},{"type_":"track","position":"A1","title":"Song","duration":"3:45"}]}`)
	}))
	defer server.Close()
	p := NewDiscogs(NewClient(server.Client()), "fixture-token")
	p.base = server.URL
	release, err := p.Release(t.Context(), "123")
	if err != nil || len(release.Tracks) != 1 || release.Tracks[0].Tags["title"][0] != "Song" || release.Tracks[0].DurationMS != 225000 {
		t.Fatalf("release tracks missing: %+v, %v", release.Tracks, err)
	}
}

func TestLiveAcoustID(t *testing.T) {
	if os.Getenv("WILLEM_LIVE") != "1" || os.Getenv("WILLEM_FINGERPRINT_FIXTURE") == "" {
		t.Skip("live fingerprint lookup is opt-in")
	}
	payload, err := os.ReadFile(os.Getenv("WILLEM_FINGERPRINT_FIXTURE"))
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Duration    float64
		Fingerprint string
	}
	if err = json.Unmarshal(payload, &fixture); err != nil {
		t.Fatal(err)
	}
	client := NewAcoustID(NewClient(&http.Client{}), os.Getenv("ACOUSTID_APP_KEY"))
	matches, err := client.Lookup(t.Context(), audio.Fingerprint{Duration: int(math.Round(fixture.Duration)), Value: fixture.Fingerprint})
	if err != nil {
		t.Fatalf("lookup was not accepted: %v", err)
	}
	t.Logf("lookup accepted by AcoustID with %d candidates", len(matches))
}

func TestDeezerAlbumFallbackEndpoint(t *testing.T) {
	query := "project one love is not enough"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search/album" || r.URL.Query().Get("q") != query {
			t.Errorf("unexpected request: %s", r.URL)
		}
		fmt.Fprint(w, `{"data":[{"id":1121323762,"title":"Love Is Not Enough","artist":{"name":"Project One"}}]}`)
	}))
	defer server.Close()
	provider := NewDeezer(NewClient(server.Client()))
	provider.base = server.URL
	rows, err := provider.SearchAlbums(t.Context(), Query{Text: query})
	if err != nil || len(rows) != 1 || rows[0].ReleaseID != "1121323762" || rows[0].Source != "Deezer" {
		t.Fatalf("unexpected album results: %+v, %v", rows, err)
	}
}
