// Package customcfg holds hand-written (NOT generated) configuration that the
// generated config.Config struct can't carry — named profiles, each with a
// server URL and (keychain-stored) secret — plus one-time migration from the
// legacy TS CLI. It lives in its own package and a separate file
// (~/.config/growthbook/cli.yaml) so it survives regeneration; the generated
// config layer is never edited.
//
// Profile resolution sits in front of the generated credential chain
// (flag > env > keychain > config): the active profile injects its server URL
// into the --server-url flag and its secret into GBCLI_BEARER_AUTH, but only
// when the user hasn't supplied those explicitly — so explicit flags/env always
// win and the rest of the chain still applies when no profile is active.
package customcfg

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/growthbook/cli/v5/internal/config"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

// Profile is one named environment. The secret is stored in the OS keychain
// (key profileSecretKey(name)), not on disk.
type Profile struct {
	ServerURL string        `yaml:"server_url,omitempty"`
	OAuth     *OAuthSession `yaml:"oauth,omitempty"`
}

// File is the on-disk custom config, kept beside the generated config.yaml.
type File struct {
	Current            string             `yaml:"current,omitempty"`
	Profiles           map[string]Profile `yaml:"profiles,omitempty"`
	MigratedFromLegacy bool               `yaml:"migrated_from_legacy,omitempty"`
	// OAuth is the browser sign-in used when no profile is active.
	OAuth *OAuthSession `yaml:"oauth,omitempty"`
}

// Path returns the on-disk location of the custom config (cli.yaml), where
// profiles are stored. Exported for `whoami` to surface alongside config.yaml.
func Path() string {
	return filePath()
}

func filePath() string {
	dir := filepath.Dir(config.GetConfigPath())
	if dir == "" || dir == "." {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		dir = filepath.Join(home, ".config", "growthbook")
	}
	return filepath.Join(dir, "cli.yaml")
}

// Load reads the custom config; a missing file yields an empty File (not an error).
func Load() (*File, error) {
	p := filePath()
	if p == "" {
		return &File{}, nil
	}
	data, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		return &File{}, nil
	}
	if err != nil {
		return nil, err
	}
	var f File
	if err := yaml.Unmarshal(data, &f); err != nil {
		return nil, err
	}
	return &f, nil
}

// Save writes the custom config (0600, dir 0700). It replaces the file by
// rename, so a concurrent Load never sees it half-written.
func (f *File) Save() error {
	p := filePath()
	if p == "" {
		return fmt.Errorf("cannot determine config directory")
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	data, err := yaml.Marshal(f)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(p), filepath.Base(p)+".*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), p)
}

// Names returns the profile names, sorted.
func (f *File) Names() []string {
	names := make([]string, 0, len(f.Profiles))
	for n := range f.Profiles {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// profileSecretKey namespaces a profile's secret in the keychain so it never
// collides with the generated CLI's own "bearer-auth" entry (auth login).
func profileSecretKey(name string) string { return "profile." + name + ".bearer-auth" }

// GetProfileSecret / SetProfileSecret / DeleteProfileSecret manage per-profile
// secrets in the OS keychain.
func GetProfileSecret(name string) string { return config.GetKeyringValue(profileSecretKey(name)) }
func SetProfileSecret(name, secret string) error {
	return config.SetKeyringValue(profileSecretKey(name), secret)
}
func DeleteProfileSecret(name string) error { return config.DeleteKeyringValue(profileSecretKey(name)) }

// bearerFromProfile records whether applyProfile injected the bearer credential
// from stored credentials: the active profile's keyring entry or a browser
// sign-in. whoami reads it to label the source as keyring rather than env (env
// is only the injection mechanism).
var bearerFromProfile bool

// BearerFromProfile reports whether stored credentials (a profile key or a
// browser sign-in) supplied the bearer credential during startup.
func BearerFromProfile() bool { return bearerFromProfile }

// activeProfileName resolves which profile applies: explicit --profile flag,
// then GBCLI_PROFILE env, then the configured current profile.
func activeProfileName(cmd *cobra.Command, f *File) (name string, explicit bool) {
	if cmd != nil {
		if fl := cmd.Flags().Lookup("profile"); fl != nil && fl.Changed && fl.Value.String() != "" {
			return fl.Value.String(), true
		}
	}
	if v := os.Getenv("GBCLI_PROFILE"); v != "" {
		return v, true
	}
	return f.Current, false
}

// OnStartup runs custom startup logic from the root PersistentPreRunE (added via
// persistentEdits): one-time legacy migration, then active-profile resolution.
func OnStartup(cmd *cobra.Command) error {
	if err := maybeMigrateLegacy(cmd); err != nil {
		// Best-effort: never block the command on a migration hiccup.
		fmt.Fprintf(cmd.ErrOrStderr(), "growthbook: legacy config migration skipped: %v\n", err)
	}
	warnIfDeprecated(cmd)
	if err := applyProfile(cmd); err != nil {
		return err
	}
	MaybeCheckForUpdate(cmd)
	return nil
}

// deprecatedGroups maps a deprecated command group to the group that replaces it.
var deprecatedGroups = map[string]string{
	"features-v1":          "features",
	"feature-revisions-v1": "feature-revisions",
}

// warnIfDeprecated prints a one-line notice to stderr (never stdout, so JSON
// output stays clean) when the invoked command lives under a deprecated group.
func warnIfDeprecated(cmd *cobra.Command) {
	for c := cmd; c != nil; c = c.Parent() {
		if replacement, ok := deprecatedGroups[c.Name()]; ok {
			fmt.Fprintf(cmd.ErrOrStderr(),
				"growthbook: `%s` targets the legacy v1 API and is deprecated; prefer `%s`. See https://github.com/growthbook/cli/blob/main/MIGRATION.md.\n",
				c.Name(), replacement)
			return
		}
	}
}

// applyProfile injects the active profile's server URL and credential,
// preserving the precedence flag > env > browser sign-in > profile key. With no
// active profile, only the default slot's browser sign-in applies.
func applyProfile(cmd *cobra.Command) error {
	f, err := Load()
	if err != nil {
		return nil
	}
	name, explicit := activeProfileName(cmd, f)
	if name == "" {
		_, err := applyOAuth(cmd, f, "")
		return err
	}
	prof, ok := f.Profiles[name]
	if !ok {
		// `auth login --web --profile <new>` creates the profile it signs in to.
		if explicit && !isWebLogin(cmd) {
			return fmt.Errorf("profile %q not found (see `growthbook profiles list`)", name)
		}
		return nil
	}

	if prof.ServerURL != "" && !ServerSelectedByFlag(cmd) {
		if fl := cmd.Flags().Lookup("server-url"); fl != nil {
			if err := cmd.Flags().Set("server-url", prof.ServerURL); err != nil {
				return err
			}
		}
	}

	if applied, err := applyOAuth(cmd, f, name); applied || err != nil {
		return err
	}
	if !explicitCredentials(cmd) {
		if secret := GetProfileSecret(name); secret != "" {
			_ = os.Setenv("GBCLI_BEARER_AUTH", secret)
			bearerFromProfile = true
		}
	}
	return nil
}

func isWebLogin(cmd *cobra.Command) bool {
	return cmd.CommandPath() == cmd.Root().Name()+" auth login" && flagChanged(cmd, "web")
}

// ServerSelectedByFlag reports whether a server flag is set, either by the user
// or by the active profile's injection.
func ServerSelectedByFlag(cmd *cobra.Command) bool {
	for _, name := range []string{"server-url", "server", "domain"} {
		if flagChanged(cmd, name) {
			return true
		}
	}
	return false
}

func flagChanged(cmd *cobra.Command, name string) bool {
	fl := cmd.Flags().Lookup(name)
	return fl != nil && fl.Changed
}
