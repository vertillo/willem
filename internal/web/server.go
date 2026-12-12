package web

import (
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"willem/internal/audio"
	"willem/internal/jobs"
	"willem/internal/library"
	"willem/internal/reset"
)

//go:embed all:dist
var assets embed.FS

const sessionLifetime = 24 * time.Hour

type Config struct {
	Reset                 *reset.Manager
	History               HistoryStore
	ChangeIndex           ChangeIndex
	ChangeWorker          ChangeWorker
	Covers                audio.CoverStore
	Origin                string
	RemoteOrigin          string
	Password              string
	PasswordHash          string
	AllowInsecureLoopback bool
	Library               LibraryStore
	Jobs                  JobAPI
	Notifications         NotificationStore
	Scanner               *jobs.Manager
	Search                *jobs.Search
	SearchIndex           SearchAPI
	UploadGate            chan struct{}
	Roots                 library.Roots
	now                   func() time.Time
}

type session struct {
	expires time.Time
	csrf    string
	origin  string
}

type server struct {
	workspace    sync.RWMutex
	config       Config
	password     passwordHash
	secure       bool
	localAlias   string
	localPort    string
	remoteHost   string
	hashing      chan struct{}
	mu           sync.Mutex
	sessions     map[string]session
	loginWindow  time.Time
	failedLogins int
}

func New(cfg Config) (http.Handler, error) {
	origin := parseOrigin(cfg.Origin)
	if origin == nil {
		return nil, errors.New("set WILLEM_ORIGIN to the browser origin")
	}
	secure := origin.Scheme == "https"
	host := origin.Hostname()
	if !secure && !(origin.Scheme == "http" && cfg.AllowInsecureLoopback && (host == "localhost" || net.ParseIP(host).IsLoopback())) {
		return nil, errors.New("WILLEM_ORIGIN must use HTTPS or explicit loopback development mode")
	}
	if cfg.Password != "" {
		if cfg.PasswordHash != "" {
			return nil, errors.New("set either WILLEM_PASSWORD or WILLEM_PASSWORD_HASH, not both")
		}
		hash, err := HashPassword(cfg.Password)
		if err != nil {
			return nil, fmt.Errorf("WILLEM_PASSWORD: %w", err)
		}
		cfg.PasswordHash = hash
	}
	password, err := parsePasswordHash(cfg.PasswordHash)
	if err != nil {
		return nil, err
	}
	if cfg.now == nil {
		cfg.now = time.Now
	}
	s := &server{config: cfg, password: password, secure: secure, hashing: make(chan struct{}, 1), sessions: make(map[string]session)}
	if !secure {
		s.localPort = origin.Port()
		var alias string
		switch host {
		case "127.0.0.1":
			alias = "localhost"
		case "localhost":
			alias = "127.0.0.1"
		}
		if alias != "" {
			if port := origin.Port(); port != "" {
				alias = net.JoinHostPort(alias, port)
			}
			s.localAlias = "http://" + alias
		}
	}
	if cfg.RemoteOrigin != "" {
		remote := parseOrigin(cfg.RemoteOrigin)
		if secure || remote == nil || remote.Scheme != "https" {
			return nil, errors.New("set WILLEM_REMOTE_ORIGIN to an HTTPS browser origin alongside a loopback WILLEM_ORIGIN")
		}
		if remote.Host == origin.Host || "http://"+remote.Host == s.localAlias {
			return nil, errors.New("WILLEM_REMOTE_ORIGIN must use a different host or port from the local origin")
		}
		s.remoteHost = remote.Host
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /api/session", s.signIn)
	mux.HandleFunc("GET /api/session", s.requireSession(false, s.writeSession))
	mux.HandleFunc("DELETE /api/session", s.requireSession(true, s.signOut))
	s.resetRoutes(mux)
	s.workflowRoutes(mux)
	s.jobRoutes(mux)
	s.notificationRoutes(mux)
	s.uploadRoutes(mux)
	s.searchRoutes(mux)
	s.changeRoutes(mux)
	s.historyRoutes(mux)
	mux.HandleFunc("/api/", s.requireSession(false, func(w http.ResponseWriter, _ *http.Request, _ session) {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "This resource was not found.")
	}))
	static, err := fs.Sub(assets, "dist")
	if err != nil {
		return nil, err
	}
	serveApp := func(w http.ResponseWriter, r *http.Request) {
		if _, err := fs.Stat(static, "app.html"); err != nil {
			http.Error(w, "The application assets are unavailable.", http.StatusServiceUnavailable)
			return
		}
		http.ServeFileFS(w, r, static, "app.html")
	}
	for _, path := range []string{"/{$}", "/inbox", "/library", "/upload", "/settings", "/history", "/notifications",
		"/inbox/tracks/{id}/edit", "/library/tracks/{id}/edit",
		"/inbox/review-move/{id}", "/library/review-changes/{id}",
		"/inbox/review-move", "/inbox/review-move/{$}", "/library/review-changes", "/library/review-changes/{$}"} {
		mux.HandleFunc("GET "+path, serveApp)
	}
	files := http.FileServerFS(static)
	mux.Handle("GET /assets/", files)
	mux.Handle("GET /favicon.svg", files)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' blob: data:; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		w.Header().Set("Referrer-Policy", "same-origin")
		s.workspaceRequest(w, r, mux)
	}), nil
}

func parseOrigin(value string) *url.URL {
	origin, err := url.Parse(value)
	if err != nil || origin.Hostname() == "" || origin.User != nil || origin.EscapedPath() != "" || origin.RawQuery != "" || origin.ForceQuery || strings.Contains(value, "#") {
		return nil
	}
	return origin
}

func (s *server) requestOrigin(r *http.Request) string {
	if s.secure {
		return s.config.Origin
	}
	if s.remoteHost != "" && r.Host == s.remoteHost {
		return s.config.RemoteOrigin
	}
	local := "http://" + r.Host
	if local == s.config.Origin || local == s.localAlias {
		return local
	}
	// LAN and Tailscale devices reach the published port by private IP or local name.
	if host, port, err := net.SplitHostPort(r.Host); err == nil && port == s.localPort && (privateAddress(host) || localName(host)) {
		if client, _, err := net.SplitHostPort(r.RemoteAddr); err == nil && (privateAddress(client) || net.ParseIP(client).IsLoopback()) {
			return local
		}
	}
	return ""
}

// tailnet is the 100.64.0.0/10 range Tailscale assigns to its devices.
var tailnet = &net.IPNet{IP: net.IPv4(100, 64, 0, 0), Mask: net.CIDRMask(10, 32)}

func privateAddress(host string) bool {
	ip := net.ParseIP(host)
	return ip != nil && (ip.IsPrivate() || tailnet.Contains(ip))
}

// localName accepts names a public site cannot own: single-label names and Tailscale MagicDNS names.
func localName(host string) bool {
	host = strings.ToLower(host)
	return host != "" && net.ParseIP(host) == nil && (!strings.Contains(host, ".") || strings.HasSuffix(host, ".ts.net"))
}

func sessionCookieName(origin string) string {
	if strings.HasPrefix(origin, "https://") {
		return "__Host-willem"
	}
	return "willem"
}

func (s *server) signIn(w http.ResponseWriter, r *http.Request) {
	origin := s.requestOrigin(r)
	if origin == "" || origin != r.Header.Get("Origin") {
		writeError(w, http.StatusForbidden, "ORIGIN", "This request origin is not allowed.")
		return
	}
	var input struct{ Password string }
	kind, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8*1024))
	decoder.DisallowUnknownFields()
	if kind != "application/json" || decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF || input.Password == "" || len(input.Password) > maxPasswordSize {
		writeError(w, http.StatusBadRequest, "INVALID_LOGIN", "Enter a valid password.")
		return
	}
	select {
	case s.hashing <- struct{}{}:
		defer func() { <-s.hashing }()
	default:
		loginRateLimited(w)
		return
	}
	now := s.config.now()
	if !now.Before(s.loginWindow.Add(time.Minute)) {
		s.loginWindow = now
		s.failedLogins = 0
	}
	if s.failedLogins >= 5 {
		loginRateLimited(w)
		return
	}
	if !s.password.matches(input.Password) {
		s.failedLogins++
		writeError(w, http.StatusUnauthorized, "INVALID_PASSWORD", "Incorrect password.")
		return
	}
	s.failedLogins = 0
	state := session{expires: now.Add(sessionLifetime), csrf: randomToken(), origin: origin}
	token := randomToken()
	s.mu.Lock()
	for key, existing := range s.sessions {
		if !now.Before(existing.expires) {
			delete(s.sessions, key)
		}
	}
	if oldCookie, err := r.Cookie(sessionCookieName(origin)); err == nil && s.sessions[oldCookie.Value].origin == origin {
		delete(s.sessions, oldCookie.Value)
	}
	if len(s.sessions) >= 128 {
		s.mu.Unlock()
		loginRateLimited(w)
		return
	}
	s.sessions[token] = state
	s.mu.Unlock()
	setSessionCookie(w, origin, token, int(sessionLifetime.Seconds()))
	s.writeSession(w, r, state)
}

func (s *server) requireSession(mutation bool, next func(http.ResponseWriter, *http.Request, session)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		origin := s.requestOrigin(r)
		cookie, err := r.Cookie(sessionCookieName(origin))
		if origin == "" || err != nil {
			writeError(w, http.StatusUnauthorized, "AUTH_REQUIRED", "Sign in to continue.")
			return
		}
		s.mu.Lock()
		state, found := s.sessions[cookie.Value]
		if found && !s.config.now().Before(state.expires) {
			delete(s.sessions, cookie.Value)
			found = false
		}
		s.mu.Unlock()
		if !found || state.origin != origin {
			writeError(w, http.StatusUnauthorized, "AUTH_REQUIRED", "Sign in to continue.")
			return
		}
		if mutation && (r.Header.Get("Origin") != origin || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-CSRF-Token")), []byte(state.csrf)) != 1) {
			writeError(w, http.StatusForbidden, "CSRF", "This request could not be verified.")
			return
		}
		next(w, r, state)
	}
}

func (s *server) signOut(w http.ResponseWriter, r *http.Request, state session) {
	cookie, _ := r.Cookie(sessionCookieName(state.origin))
	s.mu.Lock()
	delete(s.sessions, cookie.Value)
	s.mu.Unlock()
	setSessionCookie(w, state.origin, "", -1)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func setSessionCookie(w http.ResponseWriter, origin, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{Name: sessionCookieName(origin), Value: value, Path: "/", MaxAge: maxAge, Secure: strings.HasPrefix(origin, "https://"), HttpOnly: true, SameSite: http.SameSiteLaxMode})
}

func randomToken() string {
	token := make([]byte, 32)
	rand.Read(token)
	return base64.RawURLEncoding.EncodeToString(token)
}

func loginRateLimited(w http.ResponseWriter) {
	w.Header().Set("Retry-After", "60")
	writeError(w, http.StatusTooManyRequests, "LOGIN_LIMIT", "Too many sign-in attempts. Try again in a minute.")
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]string{"code": code, "message": message})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
