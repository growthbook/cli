package customauth_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/growthbook/cli/v5/internal/customauth"
	"github.com/growthbook/cli/v5/internal/customauth/authtest"
)

func TestAPIHost(t *testing.T) {
	cases := []struct{ in, want string }{
		{"https://api.growthbook.io/api", "https://api.growthbook.io"},
		{"https://api.growthbook.io/api/", "https://api.growthbook.io"},
		{"https://gb.example.com/growthbook/api", "https://gb.example.com/growthbook"},
		{"http://localhost:3100", "http://localhost:3100"},
		{"https://API.GrowthBook.io:443/api", "https://api.growthbook.io"},
		{"https://gb.example.com:8443/api", "https://gb.example.com:8443"},
		{"http://localhost:3100/api?x=1#y", "http://localhost:3100"},
		{"api.growthbook.io/api", ""},
		{"ftp://api.growthbook.io", ""},
		{"https://{domain}/api", ""},
	}
	for _, c := range cases {
		got, err := customauth.APIHost(c.in)
		if (err != nil) != (c.want == "") || got != c.want {
			t.Errorf("APIHost(%q) = %q, %v; want %q", c.in, got, err, c.want)
		}
	}
}

func login(t *testing.T, srv *authtest.Server, open func(string) error) (*customauth.LoginResult, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return customauth.Login(ctx, customauth.LoginOptions{
		HTTPClient:  http.DefaultClient,
		APIHost:     srv.URL,
		ClientName:  "test",
		OpenBrowser: open,
	})
}

func TestLogin(t *testing.T) {
	srv := authtest.New(t)
	res, err := login(t, srv, srv.Approve)
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if res.ClientID == "" || res.Tokens.AccessToken == "" || res.Tokens.RefreshToken == "" {
		t.Fatalf("incomplete result: %+v", res)
	}
	if res.Metadata.TokenEndpoint != srv.URL+"/oauth/token" {
		t.Errorf("token endpoint = %q", res.Metadata.TokenEndpoint)
	}
}

func TestLogin_Denied(t *testing.T) {
	srv := authtest.New(t)
	_, err := login(t, srv, srv.Deny)
	if err == nil || !strings.Contains(err.Error(), "denied") {
		t.Fatalf("want a denial error, got %v", err)
	}
}

// A callback without the right state must neither complete nor abort the
// sign-in: the real redirect that follows still succeeds.
func TestLogin_IgnoresForgedCallback(t *testing.T) {
	srv := authtest.New(t)
	res, err := login(t, srv, func(authorizeURL string) error {
		u, _ := url.Parse(authorizeURL)
		redirect := u.Query().Get("redirect_uri")
		for _, forged := range []string{"?code=stolen&state=wrong", "?error=access_denied", "?code=stolen"} {
			r, err := http.Get(redirect + forged)
			if err != nil {
				return err
			}
			r.Body.Close()
			if r.StatusCode != http.StatusBadRequest {
				t.Errorf("forged callback %q answered %d, want 400", forged, r.StatusCode)
			}
		}
		return srv.Approve(authorizeURL)
	})
	if err != nil || res.Tokens.AccessToken == "" {
		t.Fatalf("Login after forged callbacks: %v", err)
	}
}

func TestLogin_TimesOut(t *testing.T) {
	srv := authtest.New(t)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, err := customauth.Login(ctx, customauth.LoginOptions{HTTPClient: http.DefaultClient, APIHost: srv.URL})
	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("want a timeout error, got %v", err)
	}
}

func TestDiscover_Unsupported(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	_, err := customauth.Discover(context.Background(), http.DefaultClient, srv.URL)
	if err == nil || !strings.Contains(err.Error(), "does not offer browser sign-in") {
		t.Fatalf("want an unsupported error, got %v", err)
	}
}

// Tokens and codes must never travel over cleartext http to a remote host,
// whether the user typed the host or the server advertised the endpoint.
func TestDiscover_RejectsCleartext(t *testing.T) {
	if _, err := customauth.Discover(context.Background(), http.DefaultClient, "http://gb.example.com"); err == nil {
		t.Error("cleartext API host was accepted")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{
			"authorization_endpoint": "https://app.example.com/oauth/authorize",
			"token_endpoint":         "http://evil.example.com/oauth/token",
			"registration_endpoint":  "https://api.example.com/oauth/register",
		})
	}))
	defer srv.Close()
	_, err := customauth.Discover(context.Background(), http.DefaultClient, srv.URL)
	if err == nil || !strings.Contains(err.Error(), "must use https") {
		t.Fatalf("cleartext token endpoint was accepted: %v", err)
	}
}

func TestRefreshRotationAndReuse(t *testing.T) {
	srv := authtest.New(t)
	res, err := login(t, srv, srv.Approve)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	tokenEndpoint := res.Metadata.TokenEndpoint
	first := res.Tokens.RefreshToken

	rotated, err := customauth.Refresh(ctx, http.DefaultClient, tokenEndpoint, res.ClientID, first)
	if err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	if rotated.RefreshToken == first || rotated.AccessToken == res.Tokens.AccessToken {
		t.Fatal("refresh did not rotate the tokens")
	}

	_, err = customauth.Refresh(ctx, http.DefaultClient, tokenEndpoint, res.ClientID, first)
	if !customauth.IsInvalidGrant(err) {
		t.Fatalf("reusing a refresh token: want invalid_grant, got %v", err)
	}
}

// A token endpoint that redirects must not be followed: the refresh token
// would be replayed to a host nobody validated.
func TestRefresh_DoesNotFollowRedirects(t *testing.T) {
	leaked := false
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { leaked = true }))
	defer other.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL, http.StatusTemporaryRedirect)
	}))
	defer srv.Close()

	_, err := customauth.Refresh(context.Background(), customauth.NewHTTPClient(time.Second), srv.URL+"/oauth/token", "gbc_1", "gbr_secret")
	if err == nil || leaked {
		t.Fatalf("redirect was followed (leaked = %v, err = %v)", leaked, err)
	}
}

func TestRevoke(t *testing.T) {
	srv := authtest.New(t)
	res, err := login(t, srv, srv.Approve)
	if err != nil {
		t.Fatal(err)
	}
	if err := customauth.Revoke(context.Background(), http.DefaultClient, res.Metadata.RevocationEndpoint, res.ClientID, res.Tokens.RefreshToken); err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	if !srv.Revoked {
		t.Error("server did not tear down the grant")
	}
}
