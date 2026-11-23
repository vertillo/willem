package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"willem/internal/jobs"
	"willem/internal/library"
	"willem/internal/reset"
	"willem/internal/store"
)

func TestResetRoutes(t *testing.T) {
	ctx := t.Context()
	db, err := store.Open(filepath.Join(t.TempDir(), "reset.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	gate := make(chan struct{}, 1)
	scanner := jobs.New(ctx, db, func(_ context.Context, _ string, markRunning func() error) error { return markRunning() })
	manager, err := reset.New(ctx, db, scanner, gate, func() error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	hash, err := HashPassword("reset password")
	if err != nil {
		t.Fatal(err)
	}
	handler, err := New(Config{Origin: testOrigin, PasswordHash: hash, Library: db, Reset: manager})
	if err != nil {
		t.Fatal(err)
	}
	request := func(method, path, token, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, testOrigin+path, strings.NewReader(body))
		req.Header.Set("Origin", testOrigin)
		req.Header.Set("X-CSRF-Token", token)
		if cookie != nil {
			req.AddCookie(cookie)
		}
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		return res
	}
	login := func() (*http.Cookie, string) {
		res := sessionRequest(handler, "POST", testOrigin, "", "reset password", nil)
		var state struct{ CSRFToken string }
		if err := json.Unmarshal(res.Body.Bytes(), &state); err != nil || res.Code != 200 {
			t.Fatalf("login=%d %v", res.Code, err)
		}
		return res.Result().Cookies()[0], state.CSRFToken
	}
	first, token := login()
	other, _ := login()
	const phrase = `{"confirmation":"RESET","generation":0}`
	for _, caseData := range []struct {
		cookie      *http.Cookie
		token, body string
		code        int
	}{
		{nil, "", phrase, 401}, {first, "", phrase, 403}, {first, token, `{"confirmation":"erase","generation":0}`, 400}, {first, token, `{"confirmation":"RESET"}`, 400},
	} {
		if res := request("POST", "/api/reset", caseData.token, caseData.body, caseData.cookie); res.Code != caseData.code {
			t.Fatalf("reset=%d want %d %s", res.Code, caseData.code, res.Body.String())
		}
	}
	gate <- struct{}{}
	busy := request("POST", "/api/reset", token, phrase, first)
	<-gate
	if busy.Code != 409 {
		t.Fatalf("busy=%d %s", busy.Code, busy.Body.String())
	}
	if res := request("POST", "/api/reset", token, phrase, first); res.Code != 202 {
		t.Fatalf("reset=%d %s", res.Code, res.Body.String())
	}
	manager.Wait()
	scanner.Wait()
	if res := request("GET", "/api/reset", "", "", other); res.Code != 401 {
		t.Fatalf("old session=%d", res.Code)
	}
	if res := request("POST", "/api/settings/reset", token, "", first); res.Code != 403 {
		t.Fatalf("old CSRF=%d", res.Code)
	}
	session := request("GET", "/api/session", "", "", first)
	var state struct {
		CSRFToken       string
		ResetGeneration int64
	}
	if err := json.Unmarshal(session.Body.Bytes(), &state); err != nil || session.Code != 200 || state.CSRFToken == token || state.ResetGeneration != 1 {
		t.Fatalf("session=%+v status=%d %v", state, session.Code, err)
	}
	if res := request("POST", "/api/reset", state.CSRFToken, phrase, first); res.Code != 200 || !strings.Contains(res.Body.String(), `"generation":1`) {
		t.Fatalf("retry=%d %s", res.Code, res.Body.String())
	}
}

type resetDisconnectStore struct {
	*store.Store
	afterCommit func()
}

func (s resetDisconnectStore) BeginReset(ctx context.Context, generation int64) (library.ResetState, error) {
	state, err := s.Store.BeginReset(ctx, generation)
	if err == nil {
		s.afterCommit()
	}
	return state, err
}

func TestCommittedResetContinuesAfterRequestDisconnect(t *testing.T) {
	service := t.Context()
	db, err := store.Open(filepath.Join(t.TempDir(), "disconnect.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	requestCtx, disconnect := context.WithCancel(service)
	defer disconnect()
	gate := make(chan struct{}, 1)
	scanner := jobs.New(service, db, func(_ context.Context, _ string, markRunning func() error) error { return markRunning() })
	committed := make(chan struct{})
	release := make(chan struct{})
	manager, err := reset.New(service, resetDisconnectStore{db, func() {
		close(committed)
		<-release
		disconnect()
	}}, scanner, gate, func() error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	hash, err := HashPassword("reset password")
	if err != nil {
		t.Fatal(err)
	}
	handler, err := New(Config{Origin: testOrigin, PasswordHash: hash, Reset: manager})
	if err != nil {
		t.Fatal(err)
	}
	login := sessionRequest(handler, "POST", testOrigin, "", "reset password", nil)
	var info struct{ CSRFToken string }
	if err := json.Unmarshal(login.Body.Bytes(), &info); err != nil || login.Code != 200 {
		t.Fatalf("login=%d %v", login.Code, err)
	}
	req := httptest.NewRequestWithContext(requestCtx, "POST", testOrigin+"/api/reset", strings.NewReader(`{"confirmation":"RESET","generation":0}`))
	req.Header.Set("Origin", testOrigin)
	req.Header.Set("X-CSRF-Token", info.CSRFToken)
	req.AddCookie(login.Result().Cookies()[0])
	completed := make(chan struct{})
	go func() {
		handler.ServeHTTP(httptest.NewRecorder(), req)
		close(completed)
	}()
	select {
	case <-committed:
	case <-time.After(5 * time.Second):
		close(release)
		t.Fatal("reset did not commit")
	}
	sessionResponse := make(chan *httptest.ResponseRecorder, 1)
	go func() { sessionResponse <- sessionRequest(handler, "GET", "", "", "", login.Result().Cookies()[0]) }()
	select {
	case response := <-sessionResponse:
		close(release)
		<-completed
		manager.Wait()
		scanner.Wait()
		t.Fatalf("session refresh returned during reset: status %d", response.Code)
	case <-time.After(40 * time.Millisecond):
		close(release)
	}
	<-completed
	response := <-sessionResponse
	var refreshed struct {
		CSRFToken       string
		ResetGeneration int64
	}
	if err := json.Unmarshal(response.Body.Bytes(), &refreshed); err != nil || response.Code != 200 ||
		refreshed.ResetGeneration != 1 || refreshed.CSRFToken == info.CSRFToken {
		t.Fatalf("session refresh is stale: status %d, error %v", response.Code, err)
	}
	manager.Wait()
	scanner.Wait()
	state, err := manager.State(service)
	if err != nil || state.Phase != library.ResetComplete || state.Generation != 1 {
		t.Fatalf("reset after disconnect=%+v %v", state, err)
	}
	job, err := db.Job(service, state.ScanJobID)
	if err != nil || job.Status != "complete" {
		t.Fatalf("reset scan=%+v %v", job, err)
	}
}
