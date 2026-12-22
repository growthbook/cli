package customcfg

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/growthbook/cli/v5/internal/config"
	"github.com/growthbook/cli/v5/internal/customauth"
	"github.com/growthbook/cli/v5/internal/customauth/authtest"
)

// signIn completes a browser sign-in against srv and stores it in the slot.
func signIn(t *testing.T, srv *authtest.Server, profile string) *customauth.LoginResult {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	res, err := customauth.Login(ctx, customauth.LoginOptions{
		HTTPClient: http.DefaultClient, APIHost: srv.URL, ClientName: "test", OpenBrowser: srv.Approve,
	})
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if _, err := SaveOAuthLogin(ctx, profile, srv.URL, srv.URL, res); err != nil {
		t.Fatalf("SaveOAuthLogin: %v", err)
	}
	return res
}

// expiringSignIn signs in with an access token that is already due for
// refresh, then lets the server hand out long-lived ones.
func expiringSignIn(t *testing.T, srv *authtest.Server, profile string) *customauth.LoginResult {
	t.Helper()
	srv.ExpiresIn = 1
	res := signIn(t, srv, profile)
	srv.ExpiresIn = 3600
	return res
}

func TestFreshOAuthToken_ReusesValidToken(t *testing.T) {
	_, kr := setup(t)
	srv := authtest.New(t)
	res := signIn(t, srv, "")

	got, err := FreshOAuthToken(context.Background(), "")
	if err != nil || got != res.Tokens.AccessToken {
		t.Fatalf("FreshOAuthToken = %q, %v; want the stored token", got, err)
	}
	if srv.RefreshCalls != 0 {
		t.Errorf("refreshed a token that was still valid")
	}
	// Tokens belong in the keychain, never in cli.yaml, when one is available.
	if kr.store["growthbook/oauth.refresh-token"] != res.Tokens.RefreshToken {
		t.Errorf("refresh token not in keychain: %v", kr.store)
	}
	data, _ := os.ReadFile(filePath())
	if strings.Contains(string(data), res.Tokens.AccessToken) || strings.Contains(string(data), res.Tokens.RefreshToken) {
		t.Errorf("cli.yaml contains a token:\n%s", data)
	}
}

func TestFreshOAuthToken_RefreshesAndPersistsRotation(t *testing.T) {
	setup(t)
	srv := authtest.New(t)
	res := expiringSignIn(t, srv, "staging")

	first, err := FreshOAuthToken(context.Background(), "staging")
	if err != nil {
		t.Fatalf("FreshOAuthToken: %v", err)
	}
	if first == res.Tokens.AccessToken {
		t.Fatal("expiring token was not refreshed")
	}
	// The rotated pair was stored: the next call needs no refresh, and a later
	// one would present the new refresh token rather than replaying the old one.
	second, err := FreshOAuthToken(context.Background(), "staging")
	if err != nil || second != first {
		t.Fatalf("second call = %q, %v; want %q", second, err, first)
	}
	if srv.RefreshCalls != 1 || srv.Revoked {
		t.Errorf("RefreshCalls = %d, Revoked = %v; want 1, false", srv.RefreshCalls, srv.Revoked)
	}
	if got := GetProfileSecret("staging"); got != "" {
		t.Errorf("sign-in overwrote the profile's API key slot: %q", got)
	}
}

// Parallel commands must not each refresh with the same token: the server
// treats the second use as theft and revokes the sign-in.
func TestFreshOAuthToken_ConcurrentCallsRefreshOnce(t *testing.T) {
	setup(t)
	srv := authtest.New(t)
	expiringSignIn(t, srv, "")

	const n = 8
	tokens := make([]string, n)
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			tokens[i], errs[i] = FreshOAuthToken(context.Background(), "")
		}(i)
	}
	wg.Wait()

	for i := range tokens {
		if errs[i] != nil || tokens[i] != tokens[0] {
			t.Fatalf("call %d = %q, %v; want %q", i, tokens[i], errs[i], tokens[0])
		}
	}
	if srv.RefreshCalls != 1 || srv.Revoked {
		t.Errorf("RefreshCalls = %d, Revoked = %v; want 1, false", srv.RefreshCalls, srv.Revoked)
	}
}

func TestFreshOAuthToken_WaitsForTheLockHolder(t *testing.T) {
	setup(t)
	srv := authtest.New(t)
	expiringSignIn(t, srv, "")

	unlock, err := lockOAuth(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := FreshOAuthToken(context.Background(), "")
		done <- err
	}()
	select {
	case err := <-done:
		t.Fatalf("refreshed while another holder had the lock (err = %v)", err)
	case <-time.After(300 * time.Millisecond):
	}
	unlock()
	if err := <-done; err != nil {
		t.Fatalf("refresh after the lock was released: %v", err)
	}
	if srv.RefreshCalls != 1 {
		t.Errorf("RefreshCalls = %d, want 1", srv.RefreshCalls)
	}
}

func TestFreshOAuthToken_UnreadableKeychainKeepsSession(t *testing.T) {
	_, kr := setup(t)
	srv := authtest.New(t)
	signIn(t, srv, "")

	config.SetKeyringBackend(brokenKeyring{})
	if _, err := FreshOAuthToken(context.Background(), ""); !errors.Is(err, ErrOAuthTokensUnreadable) {
		t.Fatalf("err = %v, want ErrOAuthTokensUnreadable", err)
	}
	if _, _, ok := OAuthStatus(""); !ok {
		t.Fatal("a keychain that could not be read ended the sign-in")
	}

	config.SetKeyringBackend(kr)
	if _, err := FreshOAuthToken(context.Background(), ""); err != nil {
		t.Fatalf("sign-in unusable once the keychain is readable again: %v", err)
	}
	if srv.Revoked {
		t.Error("grant was revoked")
	}
}

func TestFreshOAuthToken_EndedSessionIsForgotten(t *testing.T) {
	_, kr := setup(t)
	srv := authtest.New(t)
	res := expiringSignIn(t, srv, "")
	if err := customauth.Revoke(context.Background(), http.DefaultClient, res.Metadata.RevocationEndpoint, res.ClientID, res.Tokens.RefreshToken); err != nil {
		t.Fatal(err)
	}

	_, err := FreshOAuthToken(context.Background(), "")
	if !errors.Is(err, ErrOAuthSessionEnded) {
		t.Fatalf("want ErrOAuthSessionEnded, got %v", err)
	}
	if _, err := FreshOAuthToken(context.Background(), ""); !errors.Is(err, ErrNoOAuthSession) {
		t.Errorf("ended session was kept: %v", err)
	}
	if len(kr.store) != 0 {
		t.Errorf("tokens left in keychain: %v", kr.store)
	}
}

// A refresh that fails for a reason other than the grant being gone (server
// down) must keep the session so the next command can retry.
func TestFreshOAuthToken_TransientFailureKeepsSession(t *testing.T) {
	setup(t)
	srv := authtest.New(t)
	expiringSignIn(t, srv, "")
	srv.Close()

	if _, err := FreshOAuthToken(context.Background(), ""); err == nil || errors.Is(err, ErrOAuthSessionEnded) {
		t.Fatalf("want a transient error, got %v", err)
	}
	if _, _, ok := OAuthStatus(""); !ok {
		t.Error("session was dropped after a transient failure")
	}
}

type brokenKeyring struct{}

func (brokenKeyring) Get(string, string) (string, error) { return "", errors.New("no keychain") }
func (brokenKeyring) Set(string, string, string) error   { return errors.New("no keychain") }
func (brokenKeyring) Delete(string, string) error        { return errors.New("no keychain") }

func TestOAuth_NoKeychainFallsBackToFile(t *testing.T) {
	setup(t)
	config.SetKeyringBackend(brokenKeyring{})
	srv := authtest.New(t)
	expiringSignIn(t, srv, "")

	info, err := os.Stat(filePath())
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("cli.yaml mode = %v, %v; want 0600", info.Mode().Perm(), err)
	}
	if _, err := FreshOAuthToken(context.Background(), ""); err != nil {
		t.Fatalf("refresh from file-stored tokens: %v", err)
	}
	if srv.RefreshCalls != 1 {
		t.Errorf("RefreshCalls = %d, want 1", srv.RefreshCalls)
	}
}

func TestSaveOAuthLogin_ReplacesAndRevokesEarlierSignIn(t *testing.T) {
	setup(t)
	srv := authtest.New(t)
	signIn(t, srv, "")
	if srv.Revoked {
		t.Fatal("first sign-in revoked something")
	}
	signIn(t, srv, "")
	if !srv.Revoked {
		t.Error("the replaced sign-in was left active on the server")
	}
}

func TestLogoutOAuth(t *testing.T) {
	_, kr := setup(t)
	srv := authtest.New(t)
	signIn(t, srv, "staging")

	had, err := LogoutOAuth(context.Background(), "staging")
	if err != nil || !had {
		t.Fatalf("LogoutOAuth = %v, %v", had, err)
	}
	if !srv.Revoked || len(kr.store) != 0 {
		t.Errorf("Revoked = %v, keychain = %v", srv.Revoked, kr.store)
	}
	f, _ := Load()
	if _, ok := f.Profiles["staging"]; !ok || f.Profiles["staging"].OAuth != nil {
		t.Errorf("logout should keep the profile and drop only its sign-in: %+v", f.Profiles)
	}
	if had, _ := LogoutOAuth(context.Background(), "staging"); had {
		t.Error("second logout reported a sign-in")
	}
}

func TestApplyProfile_OAuth(t *testing.T) {
	t.Run("default slot injects for its own server", func(t *testing.T) {
		setup(t)
		srv := authtest.New(t)
		res := signIn(t, srv, "")
		cmd := testCmd()
		_ = cmd.Flags().Set("server-url", srv.URL+"/api")
		if err := applyProfile(cmd); err != nil {
			t.Fatal(err)
		}
		if got := os.Getenv("GBCLI_BEARER_AUTH"); got != res.Tokens.AccessToken {
			t.Errorf("GBCLI_BEARER_AUTH = %q, want the sign-in's token", got)
		}
	})

	t.Run("never sent to a different server", func(t *testing.T) {
		setup(t)
		srv := authtest.New(t)
		signIn(t, srv, "")
		cmd := testCmd() // default server: api.growthbook.io
		if err := applyProfile(cmd); err != nil {
			t.Fatal(err)
		}
		if got := os.Getenv("GBCLI_BEARER_AUTH"); got != "" {
			t.Errorf("sign-in for %s was injected for the default server: %q", srv.URL, got)
		}
	})

	t.Run("explicit env wins", func(t *testing.T) {
		setup(t)
		srv := authtest.New(t)
		signIn(t, srv, "")
		t.Setenv("GBCLI_BEARER_AUTH", "explicit")
		cmd := testCmd()
		_ = cmd.Flags().Set("server-url", srv.URL)
		if err := applyProfile(cmd); err != nil {
			t.Fatal(err)
		}
		if got := os.Getenv("GBCLI_BEARER_AUTH"); got != "explicit" {
			t.Errorf("explicit credential replaced by %q", got)
		}
	})

	t.Run("profile sign-in beats the profile API key", func(t *testing.T) {
		setup(t)
		srv := authtest.New(t)
		res := signIn(t, srv, "staging")
		if err := SetProfileSecret("staging", "secret_staging"); err != nil {
			t.Fatal(err)
		}
		cmd := testCmd()
		if err := applyProfile(cmd); err != nil {
			t.Fatal(err)
		}
		if got, _ := cmd.Flags().GetString("server-url"); got != srv.URL {
			t.Errorf("server-url = %q, want the profile's", got)
		}
		if got := os.Getenv("GBCLI_BEARER_AUTH"); got != res.Tokens.AccessToken {
			t.Errorf("GBCLI_BEARER_AUTH = %q, want the sign-in's token", got)
		}
	})

	t.Run("explicit basic-auth env wins", func(t *testing.T) {
		setup(t)
		srv := authtest.New(t)
		signIn(t, srv, "")
		t.Setenv("GBCLI_USERNAME", "someone")
		cmd := testCmd()
		_ = cmd.Flags().Set("server-url", srv.URL)
		if err := applyProfile(cmd); err != nil {
			t.Fatal(err)
		}
		if got := os.Getenv("GBCLI_BEARER_AUTH"); got != "" {
			t.Errorf("sign-in injected over explicit basic auth: %q", got)
		}
	})

	t.Run("ended sign-in fails instead of switching to the profile API key", func(t *testing.T) {
		setup(t)
		srv := authtest.New(t)
		res := expiringSignIn(t, srv, "staging")
		_ = customauth.Revoke(context.Background(), http.DefaultClient, res.Metadata.RevocationEndpoint, res.ClientID, res.Tokens.RefreshToken)
		if err := SetProfileSecret("staging", "secret_staging"); err != nil {
			t.Fatal(err)
		}
		if err := applyProfile(testCmd()); !errors.Is(err, ErrOAuthSessionEnded) {
			t.Fatalf("err = %v, want ErrOAuthSessionEnded", err)
		}
		if got := os.Getenv("GBCLI_BEARER_AUTH"); got != "" {
			t.Errorf("command continued as a different credential: %q", got)
		}
	})
}
