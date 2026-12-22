// Hand-written (NOT generated). End-to-end tests for browser sign-in, driving
// the real command tree against an in-memory authorization server.
package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/growthbook/cli/v5/internal/config"
	"github.com/growthbook/cli/v5/internal/customauth/authtest"
	"github.com/growthbook/cli/v5/internal/customcfg"
	"github.com/zalando/go-keyring"
)

type memKeyring map[string]string

func (m memKeyring) Get(service, key string) (string, error) {
	if v, ok := m[service+"/"+key]; ok {
		return v, nil
	}
	return "", keyring.ErrNotFound
}
func (m memKeyring) Set(service, key, value string) error { m[service+"/"+key] = value; return nil }
func (m memKeyring) Delete(service, key string) error     { delete(m, service+"/"+key); return nil }

// oauthEnv isolates HOME and the keychain, and makes the "browser" approve the
// consent page on srv. Explicit credentials are cleared so stored ones apply.
func oauthEnv(t *testing.T) (*authtest.Server, memKeyring) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("GBCLI_NO_UPDATE_CHECK", "1")
	t.Setenv("GBCLI_PROFILE", "")
	t.Setenv("GBCLI_BEARER_AUTH", "")
	kr := memKeyring{}
	config.SetKeyringBackend(kr)
	t.Cleanup(config.ResetKeyring)

	srv := authtest.New(t)
	prev := openBrowser
	openBrowser = srv.Approve
	t.Cleanup(func() { openBrowser = prev })
	return srv, kr
}

// run executes one CLI invocation in the current environment.
func run(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	// Each invocation is a fresh process: forget the credential the previous
	// one injected into the environment.
	t.Setenv("GBCLI_BEARER_AUTH", "")
	root, err := NewRootCommand()
	if err != nil {
		t.Fatalf("NewRootCommand: %v", err)
	}
	var out, errBuf strings.Builder
	root.SetOut(&out)
	root.SetErr(&errBuf)
	root.SetArgs(append(args, "--agent-mode=false"))
	err = root.Execute()
	return out.String(), errBuf.String(), err
}

func TestOAuth_LoginThenCallAPI(t *testing.T) {
	srv, kr := oauthEnv(t)

	_, stderr, err := run(t, "auth", "login", "--web", "--server-url", srv.URL+"/api")
	if err != nil {
		t.Fatalf("auth login --web: %v\n%s", err, stderr)
	}
	if !strings.Contains(stderr, "Signed in to "+srv.URL) || !strings.Contains(stderr, "OS keychain") {
		t.Errorf("unexpected login output:\n%s", stderr)
	}
	access := kr["growthbook/oauth.access-token"]
	if access == "" || kr["growthbook/oauth.refresh-token"] == "" {
		t.Fatalf("tokens not stored in keychain: %v", kr)
	}

	// The stored sign-in authenticates ordinary commands against that server.
	if _, stderr, err := run(t, "projects", "list", "--server-url", srv.URL+"/api", "--output-format", "json"); err != nil {
		t.Fatalf("projects list: %v\n%s", err, stderr)
	}
	if srv.APIAuth != "Bearer "+access {
		t.Errorf("API saw Authorization %q, want the sign-in's token", srv.APIAuth)
	}

	out, _, err := run(t, "auth", "token", "--server-url", srv.URL+"/api")
	if err != nil || strings.TrimSpace(out) != access {
		t.Errorf("auth token = %q, %v; want the access token", out, err)
	}
	// A caller that names a different server (here the default, GrowthBook
	// Cloud) must not be handed this server's token.
	out, _, err = run(t, "auth", "token")
	if err == nil || strings.Contains(out, access) {
		t.Errorf("auth token for another server = %q, %v; want a refusal", out, err)
	}

	out, _, err = run(t, "whoami", "--server-url", srv.URL+"/api")
	if err != nil || !strings.Contains(out, "Browser sign-in: "+srv.URL) {
		t.Errorf("whoami does not show the sign-in: %v\n%s", err, out)
	}
	if strings.Contains(out, access) {
		t.Errorf("whoami printed the full access token:\n%s", out)
	}
	for _, args := range [][]string{{"whoami"}, {"auth", "whoami"}} {
		out, _, err := run(t, append(args, "--server-url", srv.URL+"/api")...)
		if err != nil || !strings.Contains(out, "(in use;") {
			t.Errorf("%v does not report the sign-in as the credential in use: %v\n%s", args, err, out)
		}
	}
	// Against another server the sign-in is not sent, and whoami must say so.
	out, _, err = run(t, "whoami")
	if err != nil || !strings.Contains(out, "(not in use") {
		t.Errorf("whoami for another server: %v\n%s", err, out)
	}
	out, _, err = run(t, "whoami", "--usage", "--server-url", srv.URL+"/api")
	if err != nil || strings.Contains(out, "Browser sign-in") {
		t.Errorf("whoami --usage output is not the bare schema: %v\n%s", err, out)
	}
}

func TestOAuth_LoginRefusesToRepointAProfile(t *testing.T) {
	srv, _ := oauthEnv(t)
	if _, stderr, err := run(t, "profiles", "set", "prod", "--server-url", "https://gb.example.com/api", "--bearer-auth", "secret_prod"); err != nil {
		t.Fatalf("profiles set: %v\n%s", err, stderr)
	}
	_, _, err := run(t, "auth", "login", "--web", "--profile", "prod", "--server-url", srv.URL+"/api")
	if err == nil || !strings.Contains(err.Error(), "different --profile") {
		t.Fatalf("err = %v; want a refusal to sign the profile in to another server", err)
	}
	f, _ := customcfg.Load()
	if got := f.Profiles["prod"].ServerURL; got != "https://gb.example.com/api" {
		t.Errorf("profile server changed to %q", got)
	}
}

func TestOAuth_LoginCreatesProfile(t *testing.T) {
	srv, kr := oauthEnv(t)

	if _, stderr, err := run(t, "auth", "login", "--web", "--profile", "local", "--server-url", srv.URL+"/api"); err != nil {
		t.Fatalf("auth login --web --profile: %v\n%s", err, stderr)
	}
	if kr["growthbook/profile.local.oauth.access-token"] == "" {
		t.Fatalf("tokens not stored under the profile: %v", kr)
	}
	// The profile remembers the server and became current, so later commands
	// need no flags at all.
	if _, stderr, err := run(t, "projects", "list", "--output-format", "json"); err != nil {
		t.Fatalf("projects list via profile: %v\n%s", err, stderr)
	}
	if !strings.HasPrefix(srv.APIAuth, "Bearer gbo_") {
		t.Errorf("API saw Authorization %q", srv.APIAuth)
	}

	if _, _, err := run(t, "profiles", "remove", "local"); err != nil {
		t.Fatalf("profiles remove: %v", err)
	}
	if !srv.Revoked || len(kr) != 0 {
		t.Errorf("removing the profile left its sign-in: Revoked = %v, keychain = %v", srv.Revoked, kr)
	}
}

func TestOAuth_Logout(t *testing.T) {
	srv, kr := oauthEnv(t)
	if _, stderr, err := run(t, "auth", "login", "--web", "--server-url", srv.URL); err != nil {
		t.Fatalf("auth login --web: %v\n%s", err, stderr)
	}
	out, _, err := run(t, "auth", "logout")
	if err != nil || !strings.Contains(out, "Browser sign-in revoked.") {
		t.Fatalf("auth logout: %v\n%s", err, out)
	}
	if !srv.Revoked || len(kr) != 0 {
		t.Errorf("Revoked = %v, keychain = %v", srv.Revoked, kr)
	}
	if _, _, err := run(t, "auth", "token"); err == nil {
		t.Error("auth token succeeded after logout")
	}
}

func TestOAuth_Denied(t *testing.T) {
	srv, kr := oauthEnv(t)
	openBrowser = srv.Deny
	_, _, err := run(t, "auth", "login", "--web", "--server-url", srv.URL)
	if err == nil || !strings.Contains(err.Error(), "denied") {
		t.Fatalf("want a denial error, got %v", err)
	}
	if len(kr) != 0 {
		t.Errorf("a denied sign-in stored credentials: %v", kr)
	}
	if _, statErr := os.Stat(filepath.Join(os.Getenv("HOME"), ".config", "growthbook", "cli.yaml")); !os.IsNotExist(statErr) {
		t.Errorf("a denied sign-in wrote cli.yaml")
	}
}

// Agent mode blocks the interactive key prompt, but browser sign-in is the
// agent-safe path and must run, reporting a machine-readable result.
func TestOAuth_AgentMode(t *testing.T) {
	srv, _ := oauthEnv(t)
	root, err := NewRootCommand()
	if err != nil {
		t.Fatal(err)
	}
	var out, errBuf strings.Builder
	root.SetOut(&out)
	root.SetErr(&errBuf)
	root.SetArgs([]string{"auth", "login", "--web", "--server-url", srv.URL, "--agent-mode"})
	if err := root.Execute(); err != nil {
		t.Fatalf("auth login --web --agent-mode: %v\n%s", err, errBuf.String())
	}
	var summary map[string]string
	if err := json.Unmarshal([]byte(out.String()), &summary); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, out.String())
	}
	if summary["status"] != "signed_in" || summary["api_host"] != srv.URL || summary["expires_at"] == "" {
		t.Errorf("unexpected summary: %v", summary)
	}
	if strings.Contains(out.String()+errBuf.String(), "gbo_") || strings.Contains(out.String()+errBuf.String(), "gbr_") {
		t.Errorf("sign-in output leaked a token:\n%s\n%s", out.String(), errBuf.String())
	}

	// Without --web the generated block still applies.
	root, _ = NewRootCommand()
	root.SetOut(&out)
	root.SetErr(&errBuf)
	root.SetArgs([]string{"auth", "login", "--agent-mode"})
	if err := root.Execute(); err == nil {
		t.Error("interactive auth login ran in agent mode")
	}
}

func TestOAuth_NoBrowserPrintsURL(t *testing.T) {
	srv, _ := oauthEnv(t)
	openBrowser = func(string) error {
		t.Error("--no-browser opened a browser")
		return nil
	}
	prev := webLoginTimeout
	webLoginTimeout = 200 * time.Millisecond // nobody follows the URL in this test
	t.Cleanup(func() { webLoginTimeout = prev })

	_, stderr, err := run(t, "auth", "login", "--web", "--no-browser", "--server-url", srv.URL)
	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("want a timeout, got %v", err)
	}
	if !strings.Contains(stderr, srv.URL+"/oauth/authorize?") {
		t.Errorf("sign-in URL not printed:\n%s", stderr)
	}
}
