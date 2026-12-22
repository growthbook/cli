// Package customauth is hand-written (NOT generated). It implements the client
// side of GrowthBook's OAuth 2.1 authorization server for a native app:
// discovery (RFC 8414), dynamic client registration (RFC 7591), authorization
// code + PKCE over a loopback redirect (RFC 8252), refresh, and revocation
// (RFC 7009). It holds no CLI or config state — callers own storage.
package customauth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"runtime"
	"strings"
	"sync/atomic"
	"time"
)

const (
	discoveryPath = "/.well-known/oauth-authorization-server"
	callbackPath  = "/callback"
	// Responses are small JSON documents; anything larger is not a token response.
	maxResponseBytes = 1 << 20
)

// NewHTTPClient returns the client to use for authorization server requests.
// It does not follow redirects: a redirected token request would hand the
// code or refresh token to a host that was never validated.
func NewHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout:       timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// Metadata is the subset of the authorization server metadata the CLI uses.
type Metadata struct {
	Issuer                string `json:"issuer"`
	AuthorizationEndpoint string `json:"authorization_endpoint"`
	TokenEndpoint         string `json:"token_endpoint"`
	RegistrationEndpoint  string `json:"registration_endpoint"`
	RevocationEndpoint    string `json:"revocation_endpoint"`
}

// Tokens is a successful token endpoint response.
type Tokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

// Error is an OAuth error response (RFC 6749 §5.2).
type Error struct {
	Code        string `json:"error"`
	Description string `json:"error_description"`
}

func (e *Error) Error() string {
	if e.Description != "" {
		return e.Description
	}
	return e.Code
}

// IsInvalidGrant reports whether err means the grant is gone for good (expired,
// revoked, or replayed), so retrying with the same refresh token cannot work.
func IsInvalidGrant(err error) bool {
	var oe *Error
	return errors.As(err, &oe) && oe.Code == "invalid_grant"
}

// APIHost maps the CLI's REST server URL (e.g. https://api.growthbook.io/api)
// to the API origin the authorization server is discovered from.
func APIHost(serverURL string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(serverURL))
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", fmt.Errorf("invalid server URL %q", serverURL)
	}
	u.Path = strings.TrimSuffix(strings.TrimRight(u.Path, "/"), "/api")
	u.RawQuery, u.Fragment, u.User = "", "", nil
	// Normalize so the same server always compares equal.
	u.Host = strings.ToLower(u.Host)
	if (u.Scheme == "https" && u.Port() == "443") || (u.Scheme == "http" && u.Port() == "80") {
		u.Host = u.Hostname()
	}
	return strings.TrimRight(u.String(), "/"), nil
}

// requireSecure rejects endpoints that would carry a code or token in
// cleartext: plain http is allowed only to loopback (local development).
func requireSecure(name, endpoint string) error {
	u, err := url.Parse(endpoint)
	if err != nil || u.Host == "" {
		return fmt.Errorf("authorization server returned an invalid %s", name)
	}
	if u.Scheme == "https" {
		return nil
	}
	if u.Scheme == "http" && isLoopbackHost(u.Hostname()) {
		return nil
	}
	return fmt.Errorf("authorization server %s %q must use https", name, endpoint)
}

func isLoopbackHost(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// Discover fetches and validates the authorization server metadata.
func Discover(ctx context.Context, hc *http.Client, apiHost string) (*Metadata, error) {
	if err := requireSecure("host", apiHost); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiHost+discoveryPath, nil)
	if err != nil {
		return nil, err
	}
	res, err := hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("OAuth discovery failed: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s does not offer browser sign-in (OAuth discovery returned %d); use an API key instead", apiHost, res.StatusCode)
	}
	var meta Metadata
	if err := json.NewDecoder(io.LimitReader(res.Body, maxResponseBytes)).Decode(&meta); err != nil {
		return nil, fmt.Errorf("OAuth discovery returned invalid metadata: %w", err)
	}
	for name, endpoint := range map[string]string{
		"authorization_endpoint": meta.AuthorizationEndpoint,
		"token_endpoint":         meta.TokenEndpoint,
		"registration_endpoint":  meta.RegistrationEndpoint,
	} {
		if err := requireSecure(name, endpoint); err != nil {
			return nil, err
		}
	}
	if meta.RevocationEndpoint != "" {
		if err := requireSecure("revocation_endpoint", meta.RevocationEndpoint); err != nil {
			return nil, err
		}
	}
	return &meta, nil
}

// postForm posts form-encoded parameters and decodes a JSON response into out
// (skipped when out is nil). Non-2xx responses become *Error.
func postForm(ctx context.Context, hc *http.Client, endpoint string, form url.Values, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	return do(hc, req, out)
}

func do(hc *http.Client, req *http.Request, out any) error {
	res, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, maxResponseBytes))
	if err != nil {
		return err
	}
	if res.StatusCode < 200 || res.StatusCode > 299 {
		oe := &Error{}
		if json.Unmarshal(body, oe) != nil || oe.Code == "" {
			return fmt.Errorf("%s returned %d", req.URL.Path, res.StatusCode)
		}
		return oe
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(body, out)
}

func checkTokens(t *Tokens) error {
	if t.AccessToken == "" || t.RefreshToken == "" || t.ExpiresIn <= 0 {
		return errors.New("authorization server returned an incomplete token response")
	}
	return nil
}

// Refresh exchanges a refresh token for a new token pair. The server rotates
// refresh tokens and treats reuse as theft (it revokes the whole grant), so
// callers must serialize refreshes and persist the returned pair.
func Refresh(ctx context.Context, hc *http.Client, tokenEndpoint, clientID, refreshToken string) (*Tokens, error) {
	if err := requireSecure("token_endpoint", tokenEndpoint); err != nil {
		return nil, err
	}
	var t Tokens
	err := postForm(ctx, hc, tokenEndpoint, url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {refreshToken},
		"client_id":     {clientID},
	}, &t)
	if err != nil {
		return nil, err
	}
	return &t, checkTokens(&t)
}

// Revoke ends the grant the token belongs to.
func Revoke(ctx context.Context, hc *http.Client, revocationEndpoint, clientID, token string) error {
	if err := requireSecure("revocation_endpoint", revocationEndpoint); err != nil {
		return err
	}
	return postForm(ctx, hc, revocationEndpoint, url.Values{
		"token":     {token},
		"client_id": {clientID},
	}, nil)
}

// LoginOptions configures one browser sign-in.
type LoginOptions struct {
	HTTPClient *http.Client
	APIHost    string
	ClientName string
	// Announce is called with the authorize URL before the browser opens, so the
	// caller can show it as a fallback.
	Announce func(authorizeURL string)
	// OpenBrowser opens the authorize URL; nil skips opening (the user follows
	// the announced URL by hand).
	OpenBrowser func(authorizeURL string) error
}

// LoginResult is what a caller needs to persist after a sign-in.
type LoginResult struct {
	ClientID string
	Metadata *Metadata
	Tokens   *Tokens
}

type registration struct {
	ClientID string `json:"client_id"`
}

type callbackResult struct {
	code string
	err  error
}

// Login runs the authorization code + PKCE flow against a loopback listener and
// returns the issued tokens. It blocks until the browser redirects back or ctx
// ends.
func Login(ctx context.Context, opts LoginOptions) (*LoginResult, error) {
	hc := opts.HTTPClient
	meta, err := Discover(ctx, hc, opts.APIHost)
	if err != nil {
		return nil, err
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("could not start the local sign-in listener: %w", err)
	}
	defer listener.Close()
	redirectURI := fmt.Sprintf("http://127.0.0.1:%d%s", listener.Addr().(*net.TCPAddr).Port, callbackPath)

	// The server matches redirect URIs exactly and the port is random, so each
	// sign-in registers its own client.
	regBody, err := json.Marshal(map[string]any{
		"client_name":                opts.ClientName,
		"redirect_uris":              []string{redirectURI},
		"grant_types":                []string{"authorization_code", "refresh_token"},
		"response_types":             []string{"code"},
		"token_endpoint_auth_method": "none",
	})
	if err != nil {
		return nil, err
	}
	regReq, err := http.NewRequestWithContext(ctx, http.MethodPost, meta.RegistrationEndpoint, strings.NewReader(string(regBody)))
	if err != nil {
		return nil, err
	}
	regReq.Header.Set("Content-Type", "application/json")
	var reg registration
	if err := do(hc, regReq, &reg); err != nil {
		return nil, fmt.Errorf("client registration failed: %w", err)
	}
	if reg.ClientID == "" {
		return nil, errors.New("client registration returned no client_id")
	}

	verifier, err := randomURLSafe(48)
	if err != nil {
		return nil, err
	}
	state, err := randomURLSafe(24)
	if err != nil {
		return nil, err
	}
	challenge := sha256.Sum256([]byte(verifier))

	authorizeURL, err := url.Parse(meta.AuthorizationEndpoint)
	if err != nil {
		return nil, err
	}
	q := authorizeURL.Query()
	q.Set("client_id", reg.ClientID)
	q.Set("redirect_uri", redirectURI)
	q.Set("response_type", "code")
	q.Set("code_challenge", base64.RawURLEncoding.EncodeToString(challenge[:]))
	q.Set("code_challenge_method", "S256")
	q.Set("state", state)
	authorizeURL.RawQuery = q.Encode()

	results := make(chan callbackResult, 1)
	srv := &http.Server{
		Handler:           callbackHandler(state, results),
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() { _ = srv.Serve(listener) }()
	defer srv.Close()

	if opts.Announce != nil {
		opts.Announce(authorizeURL.String())
	}
	if opts.OpenBrowser != nil {
		// A failed open is not fatal: the announced URL still works.
		_ = opts.OpenBrowser(authorizeURL.String())
	}

	var code string
	select {
	case <-ctx.Done():
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, errors.New("timed out waiting for the browser sign-in")
		}
		return nil, ctx.Err()
	case r := <-results:
		if r.err != nil {
			return nil, r.err
		}
		code = r.code
	}

	var tokens Tokens
	err = postForm(ctx, hc, meta.TokenEndpoint, url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {redirectURI},
		"client_id":     {reg.ClientID},
		"code_verifier": {verifier},
	}, &tokens)
	if err != nil {
		return nil, fmt.Errorf("token exchange failed: %w", err)
	}
	if err := checkTokens(&tokens); err != nil {
		return nil, err
	}
	return &LoginResult{ClientID: reg.ClientID, Metadata: meta, Tokens: &tokens}, nil
}

// callbackHandler serves the loopback redirect. Only a request carrying the
// expected state settles the flow; anything else (a stray local request, a
// forged callback) is answered and ignored so it cannot abort or hijack a
// sign-in in progress.
func callbackHandler(state string, results chan<- callbackResult) http.Handler {
	var settled atomic.Bool
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != callbackPath || r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		q := r.URL.Query()
		if subtle.ConstantTimeCompare([]byte(q.Get("state")), []byte(state)) != 1 {
			writePage(w, http.StatusBadRequest, "Sign-in failed: this request did not come from your sign-in.")
			return
		}

		var res callbackResult
		message := "Signed in to GrowthBook. You can close this tab."
		status := http.StatusOK
		switch {
		case q.Get("error") != "":
			detail := q.Get("error_description")
			if detail == "" {
				detail = q.Get("error")
			}
			res.err = fmt.Errorf("sign-in was not completed: %s", detail)
		case q.Get("code") == "":
			res.err = errors.New("sign-in was not completed: no authorization code returned")
		default:
			res.code = q.Get("code")
		}
		if res.err != nil {
			message, status = "Sign-in failed. Return to your terminal for details.", http.StatusBadRequest
		}

		if !settled.CompareAndSwap(false, true) {
			writePage(w, http.StatusConflict, "This sign-in was already completed.")
			return
		}
		// Answer the browser before releasing Login, which shuts this server down.
		writePage(w, status, message)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		results <- res
	})
}

func writePage(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	fmt.Fprintf(w, `<!doctype html><meta charset="utf-8"><title>GrowthBook CLI</title><body style="font-family:system-ui;margin:4rem auto;max-width:28rem;text-align:center"><h2>%s</h2></body>`, html.EscapeString(message))
}

func randomURLSafe(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// OpenBrowser opens a URL in the user's default browser.
func OpenBrowser(target string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", target)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", target)
	default:
		cmd = exec.Command("xdg-open", target)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
