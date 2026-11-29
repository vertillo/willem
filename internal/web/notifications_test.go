package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"willem/internal/store"
)

func TestNotificationRoutes(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "willem.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	job, err := db.CreateJob(t.Context(), "scan", "inbox", false)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.SetJobStatus(t.Context(), job.ID, "complete", "Scan finished."); err != nil {
		t.Fatal(err)
	}
	hash, err := HashPassword("music password")
	if err != nil {
		t.Fatal(err)
	}
	handler, err := New(Config{Origin: testOrigin, PasswordHash: hash, Notifications: db})
	if err != nil {
		t.Fatal(err)
	}
	var cookie *http.Cookie
	request := func(method, path, token, body string, want int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, testOrigin+path, strings.NewReader(body))
		req.Header.Set("Origin", testOrigin)
		req.Header.Set("X-CSRF-Token", token)
		if cookie != nil {
			req.AddCookie(cookie)
		}
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != want {
			t.Fatalf("%s %s: %d, want %d, body: %s", method, path, res.Code, want, res.Body)
		}
		return res
	}
	request("GET", "/api/notifications", "", "", 401)
	login := sessionRequest(handler, "POST", testOrigin, "", "music password", nil)
	var state struct{ CSRFToken string }
	if login.Code != 200 || json.Unmarshal(login.Body.Bytes(), &state) != nil || state.CSRFToken == "" {
		t.Fatalf("login failed: %d", login.Code)
	}
	cookie = login.Result().Cookies()[0]
	res := request("GET", "/api/notifications", "", "", 200)
	var page store.NotificationPage
	if err := json.Unmarshal(res.Body.Bytes(), &page); err != nil || page.Unread != 1 ||
		len(page.Items) != 1 || page.Items[0].JobID != job.ID {
		t.Fatalf("list response: %s", res.Body)
	}
	request("GET", "/api/notifications?before=-1", "", "", 400)
	request("GET", "/api/notifications?limit=101", "", "", 400)
	request("POST", "/api/notifications/read", "", `{"through":1}`, 403)
	request("POST", "/api/notifications/read", state.CSRFToken, `{"through":"1"}`, 400)
	request("POST", "/api/notifications/read", state.CSRFToken, `{}`, 400)
	res = request("POST", "/api/notifications/read", state.CSRFToken, `{"through":1}`, 200)
	var status struct{ Unread int }
	if err := json.Unmarshal(res.Body.Bytes(), &status); err != nil || status.Unread != 0 {
		t.Fatalf("read response: %s", res.Body)
	}
}
