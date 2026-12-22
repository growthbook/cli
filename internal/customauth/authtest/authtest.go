// Package authtest is hand-written (NOT generated). It provides an in-memory
// GrowthBook authorization server for tests: discovery, client registration,
// the token endpoint with single-use codes, PKCE, refresh rotation and reuse
// detection, and revocation — the behaviors the CLI's sign-in depends on.
package authtest

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
)

type pendingCode struct {
	clientID, redirectURI, challenge string
}

// Server is a fake authorization server that also answers API requests.
type Server struct {
	*httptest.Server

	mu       sync.Mutex
	seq      int
	clients  map[string]string // client_id -> redirect_uri
	codes    map[string]pendingCode
	refresh  map[string]string // live refresh token -> client_id
	consumed map[string]bool
	access   map[string]string // live access token -> client_id

	// ExpiresIn is the access token lifetime handed out, in seconds.
	ExpiresIn int
	// RefreshCalls counts refresh_token grants received.
	RefreshCalls int
	// Revoked reports whether a grant was torn down (revocation or reuse).
	Revoked bool
	// APIAuth is the Authorization header of the last non-OAuth request.
	APIAuth string
}

// New starts a fake server that is closed when the test ends.
func New(t *testing.T) *Server {
	t.Helper()
	s := &Server{
		clients:   map[string]string{},
		codes:     map[string]pendingCode{},
		refresh:   map[string]string{},
		consumed:  map[string]bool{},
		access:    map[string]string{},
		ExpiresIn: 3600,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/oauth-authorization-server", s.discovery)
	mux.HandleFunc("/oauth/register", s.register)
	mux.HandleFunc("/oauth/token", s.token)
	mux.HandleFunc("/oauth/revoke", s.revoke)
	mux.HandleFunc("/", s.api)
	s.Server = httptest.NewServer(mux)
	t.Cleanup(s.Close)
	return s
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func oauthError(w http.ResponseWriter, code, description string) {
	writeJSON(w, http.StatusBadRequest, map[string]string{"error": code, "error_description": description})
}

func (s *Server) next(prefix string) string {
	s.seq++
	return fmt.Sprintf("%s%d", prefix, s.seq)
}

func (s *Server) discovery(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"issuer":                 s.URL,
		"authorization_endpoint": s.URL + "/oauth/authorize",
		"token_endpoint":         s.URL + "/oauth/token",
		"registration_endpoint":  s.URL + "/oauth/register",
		"revocation_endpoint":    s.URL + "/oauth/revoke",
	})
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	var body struct {
		RedirectURIs []string `json:"redirect_uris"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body.RedirectURIs) != 1 {
		oauthError(w, "invalid_client_metadata", "exactly one redirect_uri expected")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	id := s.next("gbc_")
	s.clients[id] = body.RedirectURIs[0]
	writeJSON(w, http.StatusCreated, map[string]string{"client_id": id})
}

func (s *Server) issue(w http.ResponseWriter, clientID string) {
	access, refresh := s.next("gbo_"), s.next("gbr_")
	s.access[access] = clientID
	s.refresh[refresh] = clientID
	writeJSON(w, http.StatusOK, map[string]any{
		"access_token":  access,
		"refresh_token": refresh,
		"token_type":    "Bearer",
		"expires_in":    s.ExpiresIn,
	})
}

func (s *Server) tearDown() {
	s.Revoked = true
	s.refresh = map[string]string{}
	s.access = map[string]string{}
}

func (s *Server) token(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		oauthError(w, "invalid_request", "bad form")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	clientID := r.PostForm.Get("client_id")
	switch r.PostForm.Get("grant_type") {
	case "authorization_code":
		code := r.PostForm.Get("code")
		pending, ok := s.codes[code]
		delete(s.codes, code)
		sum := sha256.Sum256([]byte(r.PostForm.Get("code_verifier")))
		switch {
		case !ok:
			oauthError(w, "invalid_grant", "Authorization code is invalid, expired, or already used")
		case pending.clientID != clientID || pending.redirectURI != r.PostForm.Get("redirect_uri"):
			oauthError(w, "invalid_grant", "client_id or redirect_uri mismatch")
		case base64.RawURLEncoding.EncodeToString(sum[:]) != pending.challenge:
			oauthError(w, "invalid_grant", "PKCE verification failed")
		default:
			s.issue(w, clientID)
		}
	case "refresh_token":
		s.RefreshCalls++
		token := r.PostForm.Get("refresh_token")
		if s.consumed[token] {
			s.tearDown()
			oauthError(w, "invalid_grant", "Refresh token has already been used")
			return
		}
		if owner, ok := s.refresh[token]; !ok || owner != clientID {
			oauthError(w, "invalid_grant", "Refresh token is invalid")
			return
		}
		delete(s.refresh, token)
		s.consumed[token] = true
		s.issue(w, clientID)
	default:
		oauthError(w, "unsupported_grant_type", "unsupported")
	}
}

func (s *Server) revoke(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	s.mu.Lock()
	defer s.mu.Unlock()
	token, clientID := r.PostForm.Get("token"), r.PostForm.Get("client_id")
	owner, ok := s.refresh[token]
	if !ok {
		owner, ok = s.access[token]
	}
	// Like the real server: a missing or wrong client_id is a silent no-op.
	if ok && owner == clientID {
		s.tearDown()
	}
	writeJSON(w, http.StatusOK, map[string]string{})
}

func (s *Server) api(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.APIAuth = r.Header.Get("Authorization")
	if _, ok := s.access[strings.TrimPrefix(s.APIAuth, "Bearer ")]; !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "Invalid API key"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"projects": []any{}})
}

// Approve plays the user approving the consent page: it validates the
// authorize URL the CLI built and redirects to its loopback listener with a
// fresh code. Use it as the browser opener.
func (s *Server) Approve(authorizeURL string) error {
	return s.redirect(authorizeURL, func(q url.Values, back url.Values) {
		code := s.next("code")
		s.codes[code] = pendingCode{q.Get("client_id"), q.Get("redirect_uri"), q.Get("code_challenge")}
		back.Set("code", code)
		back.Set("state", q.Get("state"))
	})
}

// Deny plays the user clicking Deny on the consent page.
func (s *Server) Deny(authorizeURL string) error {
	return s.redirect(authorizeURL, func(q url.Values, back url.Values) {
		back.Set("error", "access_denied")
		back.Set("error_description", "The user denied the authorization request")
		back.Set("state", q.Get("state"))
	})
}

func (s *Server) redirect(authorizeURL string, fill func(q, back url.Values)) error {
	u, err := url.Parse(authorizeURL)
	if err != nil {
		return err
	}
	q := u.Query()
	s.mu.Lock()
	registered, ok := s.clients[q.Get("client_id")]
	if !ok || registered != q.Get("redirect_uri") {
		s.mu.Unlock()
		return fmt.Errorf("authorize: unknown client or unregistered redirect_uri")
	}
	if q.Get("response_type") != "code" || q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") == "" || q.Get("state") == "" {
		s.mu.Unlock()
		return fmt.Errorf("authorize: missing PKCE or state parameters")
	}
	back := url.Values{}
	fill(q, back)
	s.mu.Unlock()

	res, err := http.Get(q.Get("redirect_uri") + "?" + back.Encode())
	if err != nil {
		return err
	}
	return res.Body.Close()
}
