// Hand-written (NOT generated). Browser sign-in (OAuth) sessions: where they are
// stored, how the short-lived access token is kept fresh, and how the active
// session is injected into the generated credential chain.
//
// A session belongs to one slot: a named profile, or the default slot when no
// profile is active. Its metadata lives in cli.yaml and its tokens in the OS
// keychain (falling back to cli.yaml, mode 0600, when no keychain exists).
package customcfg

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/growthbook/cli/v5/internal/config"
	"github.com/growthbook/cli/v5/internal/customauth"
	"github.com/growthbook/cli/v5/internal/flagutil"
	"github.com/growthbook/cli/v5/internal/sdk"
	"github.com/spf13/cobra"
)

const (
	// Refresh this long before expiry so a token never lapses mid-request.
	oauthExpirySkew     = 60 * time.Second
	oauthRequestTimeout = 15 * time.Second
	// Longer than the slowest thing done under the lock (one refresh request).
	oauthLockWait = oauthRequestTimeout + 10*time.Second

	oauthAccessToken  = "access-token"
	oauthRefreshToken = "refresh-token"
)

var oauthHTTPClient = customauth.NewHTTPClient(oauthRequestTimeout)

// ErrNoOAuthSession means the slot has never been signed in with a browser.
var ErrNoOAuthSession = errors.New("not signed in; run `growthbook auth login --web`")

// ErrOAuthSessionEnded means the sign-in expired or was revoked and cannot be
// refreshed.
var ErrOAuthSessionEnded = errors.New("your GrowthBook sign-in has expired or was revoked; run `growthbook auth login --web`")

// ErrOAuthTokensUnreadable means the sign-in exists but its tokens could not be
// read back (keychain locked, denied, or absent in this environment). The
// sign-in is kept: it works again once the keychain is readable.
var ErrOAuthTokensUnreadable = errors.New("could not read your GrowthBook sign-in from the OS keychain; unlock it and retry, or run `growthbook auth login --web`")

// OAuthSession is one browser sign-in. AccessToken and RefreshToken are only
// populated when the OS keychain is unavailable.
type OAuthSession struct {
	APIHost            string    `yaml:"api_host"`
	ClientID           string    `yaml:"client_id"`
	TokenEndpoint      string    `yaml:"token_endpoint"`
	RevocationEndpoint string    `yaml:"revocation_endpoint,omitempty"`
	ExpiresAt          time.Time `yaml:"expires_at"`
	AccessToken        string    `yaml:"access_token,omitempty"`
	RefreshToken       string    `yaml:"refresh_token,omitempty"`
}

func (f *File) oauthSession(profile string) *OAuthSession {
	if profile == "" {
		return f.OAuth
	}
	return f.Profiles[profile].OAuth
}

// setOAuthSession stores (or, with nil, clears) a slot's session. A profile
// slot must already exist.
func (f *File) setOAuthSession(profile string, s *OAuthSession) {
	if profile == "" {
		f.OAuth = s
		return
	}
	if prof, ok := f.Profiles[profile]; ok {
		prof.OAuth = s
		f.Profiles[profile] = prof
	}
}

func oauthSecretKey(profile, kind string) string {
	if profile == "" {
		return "oauth." + kind
	}
	return "profile." + profile + ".oauth." + kind
}

func loadOAuthSecret(profile, kind, fileValue string) string {
	if v := config.GetKeyringValue(oauthSecretKey(profile, kind)); v != "" {
		return v
	}
	return fileValue
}

// storeOAuthSecret puts a token in the keychain, or in fileValue when there is
// no keychain. It reports whether the keychain took it.
func storeOAuthSecret(profile, kind, value string, fileValue *string) bool {
	if config.KeyringAvailable() && config.SetKeyringValue(oauthSecretKey(profile, kind), value) == nil {
		*fileValue = ""
		return true
	}
	*fileValue = value
	return false
}

func (f *File) clearOAuth(profile string) {
	if config.KeyringAvailable() {
		_ = config.DeleteKeyringValue(oauthSecretKey(profile, oauthAccessToken))
		_ = config.DeleteKeyringValue(oauthSecretKey(profile, oauthRefreshToken))
	}
	f.setOAuthSession(profile, nil)
}

func (f *File) storeOAuthTokens(profile string, s *OAuthSession, tokens *customauth.Tokens) (inKeychain bool) {
	s.ExpiresAt = time.Now().Add(time.Duration(tokens.ExpiresIn) * time.Second).UTC()
	access := storeOAuthSecret(profile, oauthAccessToken, tokens.AccessToken, &s.AccessToken)
	refresh := storeOAuthSecret(profile, oauthRefreshToken, tokens.RefreshToken, &s.RefreshToken)
	f.setOAuthSession(profile, s)
	return access && refresh
}

// lockOAuth serializes, across CLI processes, every read-modify-write of
// cli.yaml and every token refresh. The server rotates refresh tokens and
// revokes the whole grant when one is used twice, so two concurrent refreshes
// with the same token — or a stale write that brings a used token back — would
// sign the user out. It is an OS advisory lock on a file that is never deleted,
// so the kernel releases it if the holder dies.
func lockOAuth(ctx context.Context) (unlock func(), err error) {
	p := filePath()
	if p == "" {
		return nil, fmt.Errorf("cannot determine config directory")
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return nil, err
	}
	lf, err := os.OpenFile(filepath.Join(filepath.Dir(p), "oauth.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	deadline := time.Now().Add(oauthLockWait)
	for {
		locked, err := tryLockFile(lf)
		if err != nil {
			_ = lf.Close()
			return nil, err
		}
		if locked {
			return func() { unlockFile(lf); _ = lf.Close() }, nil
		}
		if time.Now().After(deadline) {
			_ = lf.Close()
			return nil, fmt.Errorf("timed out waiting for another growthbook process to finish updating its configuration")
		}
		select {
		case <-ctx.Done():
			_ = lf.Close()
			return nil, ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
}

// Update applies fn to cli.yaml as one locked read-modify-write, so it cannot
// overwrite tokens another process has just rotated.
func Update(ctx context.Context, fn func(f *File) error) error {
	unlock, err := lockOAuth(ctx)
	if err != nil {
		return err
	}
	defer unlock()
	f, err := Load()
	if err != nil {
		return err
	}
	if err := fn(f); err != nil {
		return err
	}
	return f.Save()
}

func usableAccessToken(profile string, s *OAuthSession) string {
	if time.Until(s.ExpiresAt) <= oauthExpirySkew {
		return ""
	}
	return loadOAuthSecret(profile, oauthAccessToken, s.AccessToken)
}

// FreshOAuthToken returns a valid access token for the slot, refreshing it
// first when it is about to expire.
func FreshOAuthToken(ctx context.Context, profile string) (string, error) {
	f, err := Load()
	if err != nil {
		return "", err
	}
	s := f.oauthSession(profile)
	if s == nil {
		return "", ErrNoOAuthSession
	}
	if tok := usableAccessToken(profile, s); tok != "" {
		return tok, nil
	}

	unlock, err := lockOAuth(ctx)
	if err != nil {
		return "", err
	}
	defer unlock()

	// Re-read under the lock: another process may have just refreshed.
	if f, err = Load(); err != nil {
		return "", err
	}
	if s = f.oauthSession(profile); s == nil {
		return "", ErrNoOAuthSession
	}
	if tok := usableAccessToken(profile, s); tok != "" {
		return tok, nil
	}

	refreshToken := loadOAuthSecret(profile, oauthRefreshToken, s.RefreshToken)
	if refreshToken == "" {
		return "", ErrOAuthTokensUnreadable
	}
	tokens, err := customauth.Refresh(ctx, oauthHTTPClient, s.TokenEndpoint, s.ClientID, refreshToken)
	if customauth.IsInvalidGrant(err) {
		f.clearOAuth(profile)
		_ = f.Save()
		return "", ErrOAuthSessionEnded
	}
	if err != nil {
		return "", fmt.Errorf("could not refresh your GrowthBook sign-in: %w", err)
	}
	f.storeOAuthTokens(profile, s, tokens)
	if err := f.Save(); err != nil {
		return "", err
	}
	return tokens.AccessToken, nil
}

// SaveOAuthLogin records a completed browser sign-in in the slot, replacing
// (and revoking) any earlier one. A profile slot is created if missing, with
// serverURL when one was chosen explicitly. It reports whether the tokens went
// to the OS keychain.
func SaveOAuthLogin(ctx context.Context, profile, serverURL, apiHost string, res *customauth.LoginResult) (inKeychain bool, err error) {
	err = Update(ctx, func(f *File) error {
		if old := f.oauthSession(profile); old != nil {
			revokeOAuth(ctx, profile, old)
		}
		if profile != "" {
			if f.Profiles == nil {
				f.Profiles = map[string]Profile{}
			}
			prof := f.Profiles[profile]
			if serverURL != "" {
				prof.ServerURL = serverURL
			}
			f.Profiles[profile] = prof
			if f.Current == "" {
				f.Current = profile
			}
		}
		inKeychain = f.storeOAuthTokens(profile, &OAuthSession{
			APIHost:            apiHost,
			ClientID:           res.ClientID,
			TokenEndpoint:      res.Metadata.TokenEndpoint,
			RevocationEndpoint: res.Metadata.RevocationEndpoint,
		}, res.Tokens)
		return nil
	})
	return inKeychain, err
}

// revokeOAuth ends the session's grant on the server. Best-effort: sign-out
// must still clear local credentials when the server is unreachable.
func revokeOAuth(ctx context.Context, profile string, s *OAuthSession) {
	if s.RevocationEndpoint == "" {
		return
	}
	token := loadOAuthSecret(profile, oauthRefreshToken, s.RefreshToken)
	if token == "" {
		token = loadOAuthSecret(profile, oauthAccessToken, s.AccessToken)
	}
	if token != "" {
		_ = customauth.Revoke(ctx, oauthHTTPClient, s.RevocationEndpoint, s.ClientID, token)
	}
}

// LogoutOAuth revokes and forgets the slot's browser sign-in. It reports
// whether there was one.
func LogoutOAuth(ctx context.Context, profile string) (had bool, err error) {
	err = Update(ctx, func(f *File) error {
		s := f.oauthSession(profile)
		if s == nil {
			return nil
		}
		had = true
		revokeOAuth(ctx, profile, s)
		f.clearOAuth(profile)
		return nil
	})
	return had, err
}

// OAuthStatus describes the slot's browser sign-in for display; ok is false
// when there is none.
func OAuthStatus(profile string) (apiHost string, expiresAt time.Time, ok bool) {
	f, err := Load()
	if err != nil {
		return "", time.Time{}, false
	}
	s := f.oauthSession(profile)
	if s == nil {
		return "", time.Time{}, false
	}
	return s.APIHost, s.ExpiresAt, true
}

// ProfileServerURL returns the server a profile is bound to; ok is false when
// the profile does not exist or has no server of its own.
func ProfileServerURL(profile string) (serverURL string, ok bool) {
	f, err := Load()
	if err != nil {
		return "", false
	}
	prof, exists := f.Profiles[profile]
	return prof.ServerURL, exists && prof.ServerURL != ""
}

// ActiveProfile returns the profile slot the current command uses ("" for the
// default slot) and whether it was named explicitly (--profile / GBCLI_PROFILE).
func ActiveProfile(cmd *cobra.Command) (name string, explicit bool) {
	f, err := Load()
	if err != nil {
		f = &File{}
	}
	return activeProfileName(cmd, f)
}

// ResolvedServerURL follows client.NewClient's server resolution, so callers can
// tell which server requests will go to: --server-url wins, then a valid
// --server index into sdk.ServerList, otherwise the default (ServerList[0]).
// A templated server with no --domain is returned unsubstituted.
func ResolvedServerURL(cmd *cobra.Command) string {
	if u, _ := flagutil.GetStringFlag(cmd, "server-url"); u != "" {
		return u
	}
	server := sdk.ServerList[0]
	if s, _ := flagutil.GetStringFlag(cmd, "server"); s != "" {
		if idx, err := strconv.Atoi(s); err == nil && idx >= 0 && idx < len(sdk.ServerList) {
			server = sdk.ServerList[idx]
		}
	}
	if domain, _ := flagutil.GetStringFlag(cmd, "domain"); domain != "" {
		server = strings.ReplaceAll(server, "{domain}", domain)
	}
	return server
}

// CommandContext returns the command's context, or a background one when the
// command was executed without a context.
func CommandContext(cmd *cobra.Command) context.Context {
	if ctx := cmd.Context(); ctx != nil {
		return ctx
	}
	return context.Background()
}

// usesStoredCredentials is false for commands that manage credentials
// themselves or never call the API, so they must not trigger a token refresh.
func usesStoredCredentials(cmd *cobra.Command) bool {
	path := strings.TrimPrefix(cmd.CommandPath(), cmd.Root().Name()+" ")
	switch path {
	case "auth login", "auth logout", "auth token":
		return false
	}
	switch strings.SplitN(path, " ", 2)[0] {
	case "profiles", "configure", "version", "completion", cobra.ShellCompRequestCmd, cobra.ShellCompNoDescRequestCmd:
		return false
	}
	return true
}

// explicitCredentials reports whether the user supplied a credential for this
// command by flag or environment. Stored credentials never override one.
func explicitCredentials(cmd *cobra.Command) bool {
	for _, name := range []string{"bearer-auth", "username", "password"} {
		if flagChanged(cmd, name) {
			return true
		}
	}
	for _, name := range []string{"GBCLI_BEARER_AUTH", "GBCLI_USERNAME", "GBCLI_PASSWORD"} {
		if os.Getenv(name) != "" {
			return true
		}
	}
	return false
}

// bearerFromOAuth records whether applyOAuth supplied the bearer credential.
var bearerFromOAuth bool

// BearerFromOAuth reports whether the browser sign-in is the credential this
// command uses.
func BearerFromOAuth() bool { return bearerFromOAuth }

// applyOAuth injects the slot's browser sign-in as the bearer credential,
// below an explicit flag or env var and above any stored API key. A session is
// only ever sent to the server it was issued by. When the sign-in applies but
// no token can be obtained, the command fails rather than silently continuing
// as whatever other credential happens to be stored.
func applyOAuth(cmd *cobra.Command, f *File, profile string) (bool, error) {
	bearerFromOAuth = false
	s := f.oauthSession(profile)
	if s == nil || !usesStoredCredentials(cmd) || explicitCredentials(cmd) {
		return false, nil
	}
	if host, err := customauth.APIHost(ResolvedServerURL(cmd)); err != nil || host != s.APIHost {
		return false, nil
	}
	token, err := FreshOAuthToken(CommandContext(cmd), profile)
	if err != nil {
		// whoami is how the user diagnoses this; let it run and report.
		if cmd.Name() == "whoami" {
			fmt.Fprintf(cmd.ErrOrStderr(), "growthbook: %v\n", err)
			return false, nil
		}
		return false, err
	}
	_ = os.Setenv("GBCLI_BEARER_AUTH", token)
	bearerFromProfile = true
	bearerFromOAuth = true
	return true, nil
}
