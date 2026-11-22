package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"willem/internal/library"
	"willem/internal/store"
)

func TestUploadPublishesOnlyCompleteAudio(t *testing.T) {
	inbox := t.TempDir()
	db, err := store.Open(filepath.Join(t.TempDir(), "willem.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	hash, err := HashPassword("music password")
	if err != nil {
		t.Fatal(err)
	}
	handler, err := New(Config{Origin: testOrigin, PasswordHash: hash, Library: db, Roots: library.Roots{Inbox: inbox}})
	if err != nil {
		t.Fatal(err)
	}
	login := sessionRequest(handler, "POST", testOrigin, "", "music password", nil)
	var state struct{ CSRFToken string }
	if err := json.Unmarshal(login.Body.Bytes(), &state); err != nil || state.CSRFToken == "" {
		t.Fatalf("login failed: %d %v", login.Code, err)
	}
	cookie := login.Result().Cookies()[0]
	audio, err := os.ReadFile("../audio/testdata/original.flac")
	if err != nil {
		t.Fatal(err)
	}

	request := func(name string, data []byte, authenticated bool, token string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, testOrigin+"/api/uploads?name="+url.QueryEscape(name), bytes.NewReader(data))
		r.Header.Set("Origin", testOrigin)
		r.Header.Set("X-CSRF-Token", token)
		if authenticated {
			r.AddCookie(cookie)
		}
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, r)
		return response
	}
	for _, example := range []struct {
		name    string
		body    []byte
		session bool
		token   string
		code    int
	}{
		{"track.flac", audio, false, "", 401},
		{"track.flac", audio, true, "", 403},
		{"../track.flac", audio, true, state.CSRFToken, 400},
		{"nested\\track.flac", audio, true, state.CSRFToken, 400},
		{"bad.flac", []byte("not audio"), true, state.CSRFToken, 400},
		{"track.flac", audio, true, state.CSRFToken, 200},
		{"track.flac", audio, true, state.CSRFToken, 409},
	} {
		got := request(example.name, example.body, example.session, example.token)
		if got.Code != example.code {
			t.Fatalf("%q: status %d, want %d, body %s", example.name, got.Code, example.code, got.Body.String())
		}
	}
	if err := os.Symlink("track.flac", filepath.Join(inbox, "link.flac")); err != nil {
		t.Fatal(err)
	}
	if got := request("link.flac", audio, true, state.CSRFToken); got.Code != 409 {
		t.Fatalf("symlink status %d", got.Code)
	}
	if data, err := os.ReadFile(filepath.Join(inbox, "track.flac")); err != nil || !bytes.Equal(data, audio) {
		t.Fatalf("published bytes differ: %v", err)
	}
	if files, err := os.ReadDir(inbox); err != nil || len(files) != 2 {
		t.Fatalf("unexpected files: %v %v", files, err)
	}
	page, err := db.ListTracks(t.Context(), library.Query{View: "inbox"}, 0, 5)
	if err != nil || page.Total != 1 || page.Items[0].RelativePath != "track.flac" || page.Items[0].ArrivedAt.IsZero() {
		t.Fatalf("missing indexed upload: %+v %v", page, err)
	}
}
