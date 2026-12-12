package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"willem/internal/library"
	"willem/internal/store"
)

const testOrigin = "https://willem.example"

func TestSessionAndOrigin(t *testing.T) {
	hash, err := HashPassword("music password")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC)
	handler, err := New(Config{Origin: testOrigin, PasswordHash: hash, now: func() time.Time { return now }})
	if err != nil {
		t.Fatal(err)
	}
	if res := sessionRequest(handler, "GET", "", "", "", nil); res.Code != 401 {
		t.Fatalf("anonymous status: %d", res.Code)
	}
	if res := sessionRequest(handler, "POST", "https://other.example", "", "music password", nil); res.Code != 403 {
		t.Fatalf("foreign origin status: %d", res.Code)
	}
	if res := sessionRequest(handler, "POST", testOrigin, "", "wrong password", nil); res.Code != 401 {
		t.Fatalf("wrong password status: %d", res.Code)
	}
	login := sessionRequest(handler, "POST", testOrigin, "", "music password", nil)
	cookies := login.Result().Cookies()
	if login.Code != 200 || len(cookies) != 1 || !cookies[0].HttpOnly || !cookies[0].Secure || cookies[0].Path != "/" {
		t.Fatalf("secure session not established, status %d", login.Code)
	}
	session := sessionRequest(handler, "GET", "", "", "", cookies[0])
	var state struct{ CSRFToken string }
	if session.Code != 200 || json.Unmarshal(session.Body.Bytes(), &state) != nil || state.CSRFToken == "" {
		t.Fatalf("session did not expose CSRF token, status %d", session.Code)
	}
	if res := sessionRequest(handler, "DELETE", testOrigin, "", "", cookies[0]); res.Code != 403 {
		t.Fatalf("logout without CSRF token: %d", res.Code)
	}
	if res := sessionRequest(handler, "DELETE", testOrigin, state.CSRFToken, "", cookies[0]); res.Code != 204 {
		t.Fatalf("logout status: %d", res.Code)
	}
	if res := sessionRequest(handler, "GET", "", "", "", cookies[0]); res.Code != 401 {
		t.Fatalf("session usable after logout: %d", res.Code)
	}
	login = sessionRequest(handler, "POST", testOrigin, "", "music password", nil)
	now = now.Add(25 * time.Hour)
	if res := sessionRequest(handler, "GET", "", "", "", login.Result().Cookies()[0]); res.Code != 401 {
		t.Fatalf("expired session status: %d", res.Code)
	}
}

func sessionRequest(handler http.Handler, method, origin, csrfToken, password string, cookie *http.Cookie) *httptest.ResponseRecorder {
	return sessionRequestAt(handler, method, testOrigin, origin, csrfToken, password, cookie)
}

func sessionRequestAt(handler http.Handler, method, address, origin, csrfToken, password string, cookie *http.Cookie) *httptest.ResponseRecorder {
	body, _ := json.Marshal(map[string]string{"password": password})
	req := httptest.NewRequest(method, address+"/api/session", strings.NewReader(string(body)))
	req.Header.Set("Origin", origin)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-CSRF-Token", csrfToken)
	if cookie != nil {
		req.AddCookie(cookie)
	}
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	return res
}

func TestLocalAndRemoteSessions(t *testing.T) {
	const local = "http://127.0.0.1:1846"
	const alias = "http://localhost:1846"
	const password = "music password"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	cfg := Config{Origin: local, RemoteOrigin: testOrigin, AllowInsecureLoopback: true, PasswordHash: hash}
	handler, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	for _, origin := range []string{local, alias, testOrigin} {
		t.Run(origin, func(t *testing.T) {
			login := sessionRequestAt(handler, "POST", origin, origin, "", password, nil)
			cookies := login.Result().Cookies()
			if login.Code != 200 || len(cookies) != 1 || cookies[0].Secure != (origin == testOrigin) {
				t.Fatalf("unexpected login or cookie: %d, %v", login.Code, cookies)
			}
			cookie := cookies[0]
			read := sessionRequestAt(handler, "GET", origin, "", "", "", cookie)
			var state struct{ CSRFToken string }
			if read.Code != 200 || json.Unmarshal(read.Body.Bytes(), &state) != nil || state.CSRFToken == "" {
				t.Fatalf("session read: %d", read.Code)
			}
			other := testOrigin
			if origin == testOrigin {
				other = local
			}
			if res := sessionRequestAt(handler, "DELETE", origin, other, state.CSRFToken, "", cookie); res.Code != 403 {
				t.Fatalf("cross-origin logout: %d", res.Code)
			}
			if res := sessionRequestAt(handler, "DELETE", origin, origin, state.CSRFToken, "", cookie); res.Code != 204 {
				t.Fatalf("logout: %d", res.Code)
			}
		})
	}
	if res := sessionRequestAt(handler, "POST", local, testOrigin, "", password, nil); res.Code != 403 {
		t.Fatalf("remote login on local host: %d", res.Code)
	}
	for _, invalid := range []string{"http://willem.example", testOrigin + "/", testOrigin + "?query"} {
		cfg.RemoteOrigin = invalid
		if _, err := New(cfg); err == nil {
			t.Errorf("accepted invalid remote origin %q", invalid)
		}
	}
}

func TestLANSessions(t *testing.T) {
	const password = "music password"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	server, err := New(Config{Origin: "http://127.0.0.1:1846", RemoteOrigin: testOrigin, AllowInsecureLoopback: true, PasswordHash: hash})
	if err != nil {
		t.Fatal(err)
	}
	handler := lanClient("192.168.1.50:40000")(server)
	for _, origin := range []string{"http://192.168.1.20:1846", "http://10.0.0.7:1846", "http://[fd00::5]:1846"} {
		login := sessionRequestAt(handler, "POST", origin, origin, "", password, nil)
		cookies := login.Result().Cookies()
		if login.Code != 200 || len(cookies) != 1 || cookies[0].Secure {
			t.Errorf("LAN login %s: %d, %v", origin, login.Code, cookies)
		}
	}
	if res := sessionRequestAt(handler, "POST", "http://192.168.1.20:1846", "http://192.168.1.30:1846", "", password, nil); res.Code != 403 {
		t.Errorf("cross-device origin: %d", res.Code)
	}
	tailnet := lanClient("100.101.102.103:40000")(server)
	if res := sessionRequestAt(tailnet, "POST", "http://100.115.70.56:1846", "http://100.115.70.56:1846", "", password, nil); res.Code != 200 {
		t.Errorf("Tailscale login: %d", res.Code)
	}
	for _, origin := range []string{"http://minipc:1846", "http://minipc.tail1234.ts.net:1846", "http://MiniPC:1846"} {
		if res := sessionRequestAt(tailnet, "POST", origin, origin, "", password, nil); res.Code != 200 {
			t.Errorf("Tailscale name %s: %d", origin, res.Code)
		}
	}
	for _, origin := range []string{"http://minipc.example.com:1846", "http://ts.net.example.com:1846", "http://evilts.net:1846", "http://minipc.lan:1846", "http://:1846"} {
		if res := sessionRequestAt(tailnet, "POST", origin, origin, "", password, nil); res.Code != 403 {
			t.Errorf("accepted domain %s: %d", origin, res.Code)
		}
	}
	if res := sessionRequestAt(lanClient("203.0.113.5:40000")(server), "POST", "http://minipc:1846", "http://minipc:1846", "", password, nil); res.Code != 403 {
		t.Errorf("public client with Tailscale name: %d", res.Code)
	}
	spoofed := lanClient("203.0.113.5:40000")
	if res := sessionRequestAt(spoofed(server), "POST", "http://192.168.1.20:1846", "http://192.168.1.20:1846", "", password, nil); res.Code != 403 {
		t.Errorf("public client with LAN Host header: %d", res.Code)
	}
	for _, origin := range []string{"http://203.0.113.9:1846", "http://willem.lan:1846", "http://192.168.1.20:8080"} {
		if res := sessionRequestAt(handler, "POST", origin, origin, "", password, nil); res.Code != 403 {
			t.Errorf("accepted %s: %d", origin, res.Code)
		}
	}
	secure, err := New(Config{Origin: testOrigin, PasswordHash: hash})
	if err != nil {
		t.Fatal(err)
	}
	if res := sessionRequestAt(secure, "POST", "http://192.168.1.20:1846", "http://192.168.1.20:1846", "", password, nil); res.Code != 403 {
		t.Errorf("HTTPS-only mode accepted LAN origin: %d", res.Code)
	}
}

// lanClient makes requests appear to come from the given client address.
func lanClient(remote string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.RemoteAddr = remote
			next.ServeHTTP(w, r)
		})
	}
}

func TestPlainPassword(t *testing.T) {
	handler, err := New(Config{Origin: testOrigin, Password: "music password"})
	if err != nil {
		t.Fatal(err)
	}
	if res := sessionRequest(handler, "POST", testOrigin, "", "music password", nil); res.Code != 200 {
		t.Errorf("plain password login: %d", res.Code)
	}
	if res := sessionRequest(handler, "POST", testOrigin, "", "wrong password", nil); res.Code != 401 {
		t.Errorf("wrong password: %d", res.Code)
	}
	hash, err := HashPassword("music password")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := New(Config{Origin: testOrigin, Password: "music password", PasswordHash: hash}); err == nil {
		t.Error("accepted both password and hash")
	}
	if _, err := New(Config{Origin: testOrigin, Password: "short"}); err == nil {
		t.Error("accepted short password")
	}
}

func TestMissingPasswordHash(t *testing.T) {
	if _, err := New(Config{Origin: testOrigin}); err == nil {
		t.Fatal("accepted missing password hash")
	}
}

func TestHealthDoesNotExposeConfig(t *testing.T) {
	hash, err := HashPassword("health password")
	if err != nil {
		t.Fatal(err)
	}
	handler, err := New(Config{Origin: testOrigin, PasswordHash: hash})
	if err != nil {
		t.Fatal(err)
	}
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, httptest.NewRequest("GET", testOrigin+"/healthz", nil))
	if res.Code != 200 || res.Body.String() != "{\"status\":\"ok\"}\n" {
		t.Fatalf("unexpected public health response, status %d", res.Code)
	}
	res = httptest.NewRecorder()
	handler.ServeHTTP(res, httptest.NewRequest("GET", testOrigin+"/api/tracks", nil))
	if res.Code != 401 {
		t.Fatalf("unprotected API, status %d", res.Code)
	}
}

func TestTrackRouteUsesIndexAndRequiresSession(t *testing.T) {
	hash, err := HashPassword("music password")
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(filepath.Join(t.TempDir(), "willem.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	err = db.UpdateScan(t.Context(), func(index library.ScanWriter) error {
		return index.Mark(library.Track{ID: "track-1", Root: "inbox", RelativePath: "album/track.wav", Revision: 1, Format: "WAV"})
	})
	if err != nil {
		t.Fatal(err)
	}
	handler, err := New(Config{Origin: testOrigin, PasswordHash: hash, Library: db})
	if err != nil {
		t.Fatal(err)
	}
	request := func(id string, cookie *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", testOrigin+"/api/tracks/"+id, nil)
		if cookie != nil {
			r.AddCookie(cookie)
		}
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, r)
		return response
	}
	if res := request("track-1", nil); res.Code != 401 {
		t.Fatalf("anonymous track request: %d", res.Code)
	}
	cookie := sessionRequest(handler, "POST", testOrigin, "", "music password", nil).Result().Cookies()[0]
	response := request("track-1", cookie)
	if response.Code != 200 || !strings.Contains(response.Body.String(), "album/track.wav") {
		t.Fatalf("indexed track not found: %d", response.Code)
	}
	if res := request("unknown", cookie); res.Code != 404 {
		t.Fatalf("unknown track status: %d", res.Code)
	}
}

func TestWorkspaceDeepLinksServeApp(t *testing.T) {
	hash, err := HashPassword("music password")
	if err != nil {
		t.Fatal(err)
	}
	handler, err := New(Config{Origin: testOrigin, PasswordHash: hash})
	if err != nil {
		t.Fatal(err)
	}
	root := httptest.NewRecorder()
	handler.ServeHTTP(root, httptest.NewRequest("GET", testOrigin+"/", nil))
	if root.Code != http.StatusOK && root.Code != http.StatusServiceUnavailable {
		t.Fatalf("unexpected app entry status: %d", root.Code)
	}
	for _, path := range []string{"/inbox", "/library", "/upload", "/settings", "/history", "/notifications", "/inbox/tracks/t1/edit", "/library/tracks/t1/edit", "/inbox/review-move/p1", "/library/review-changes/p2", "/inbox/review-move", "/library/review-changes/"} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest("GET", testOrigin+path, nil))
		if rec.Code != root.Code {
			t.Errorf("%s returned %d: %s", path, rec.Code, rec.Body.String())
		}
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", testOrigin+"/api/nonexistent", nil))
	if rec.Code != 401 {
		t.Errorf("anonymous API returned %d", rec.Code)
	}
}

func TestCoverRemovalRequestIsRejected(t *testing.T) {
	hash, err := HashPassword("cover password")
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(filepath.Join(t.TempDir(), "cover.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	handler, err := New(Config{Origin: testOrigin, PasswordHash: hash, Library: db})
	if err != nil {
		t.Fatal(err)
	}
	login := sessionRequest(handler, "POST", testOrigin, "", "cover password", nil)
	var state struct{ CSRFToken string }
	if err := json.Unmarshal(login.Body.Bytes(), &state); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/api/drafts/track", "/api/scopes/scope/drafts"} {
		req := httptest.NewRequest("PATCH", testOrigin+path, strings.NewReader(`{"coverId":""}`))
		req.Header.Set("Origin", testOrigin)
		req.Header.Set("X-CSRF-Token", state.CSRFToken)
		req.AddCookie(login.Result().Cookies()[0])
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != 400 || !strings.Contains(res.Body.String(), "COVER_REMOVAL_UNAVAILABLE") {
			t.Fatalf("%s: %d %s", path, res.Code, res.Body.String())
		}
	}
}
