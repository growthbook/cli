// Hand-written (NOT generated). Browser sign-in: `auth login --web`, the
// `auth token` helper, and the sign-out / whoami additions that go with it.
// The generated auth commands are extended by wrapping them at registration
// time, so the generated files themselves are never edited.
package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"time"

	"github.com/growthbook/cli/v5/internal/customauth"
	"github.com/growthbook/cli/v5/internal/customcfg"
	"github.com/growthbook/cli/v5/internal/output"
	"github.com/growthbook/cli/v5/internal/usage"
	"github.com/spf13/cobra"
)

const oauthClientName = "GrowthBook CLI"

// Swapped in tests.
var (
	openBrowser     = customauth.OpenBrowser
	webLoginTimeout = 5 * time.Minute
)

func subcommand(parent *cobra.Command, name string) *cobra.Command {
	for _, c := range parent.Commands() {
		if c.Name() == name {
			return c
		}
	}
	return nil
}

// registerOAuth adds browser sign-in to the generated auth commands.
func registerOAuth(rootCmd *cobra.Command) {
	auth := subcommand(rootCmd, "auth")
	if auth == nil {
		return
	}

	if login := subcommand(auth, "login"); login != nil {
		login.Flags().Bool("web", false, "Sign in with your browser instead of entering an API key")
		login.Flags().Bool("no-browser", false, "With --web, print the sign-in URL instead of opening a browser")
		login.Long += "\n\nWith --web, sign in through your browser instead: no API key is created or pasted.\n" +
			"The CLI stores a short-lived token and renews it automatically. This also works in\n" +
			"agent mode, where a person approves the sign-in in the browser. Combine with\n" +
			"--profile <name> (and --server-url for self-hosted) to keep sign-ins for several\n" +
			"GrowthBook environments."
		generated := login.RunE
		login.RunE = func(cmd *cobra.Command, args []string) error {
			if web, _ := cmd.Flags().GetBool("web"); web {
				return runWebLogin(cmd)
			}
			return generated(cmd, args)
		}
	}

	if logout := subcommand(auth, "logout"); logout != nil {
		generated := logout.RunE
		logout.RunE = func(cmd *cobra.Command, args []string) error {
			if err := runOAuthLogout(cmd); err != nil {
				return err
			}
			return generated(cmd, args)
		}
	}

	auth.AddCommand(&cobra.Command{
		Use:   "token",
		Short: "Print a valid access token from your browser sign-in",
		Long: "Print the access token from `auth login --web`, renewing it first if it is about to expire.\n" +
			"For scripts and tools that need a GrowthBook API credential, e.g.\n" +
			"  GB_API_KEY=$(growthbook auth token)\n\n" +
			"Fails when the sign-in was issued by a different server than the one selected\n" +
			"(--server-url, --server, or the active profile), so a caller that names its\n" +
			"server can never be handed another server's token.",
		RunE: func(cmd *cobra.Command, args []string) error {
			profile, _ := customcfg.ActiveProfile(cmd)
			if signedInTo, _, ok := customcfg.OAuthStatus(profile); ok {
				selected, err := customauth.APIHost(customcfg.ResolvedServerURL(cmd))
				if err != nil {
					return fmt.Errorf("auth token: %w", err)
				}
				if selected != signedInTo {
					return fmt.Errorf("auth token: signed in to %s, not %s; run `growthbook auth login --web` for that server", signedInTo, selected)
				}
			}
			token, err := customcfg.FreshOAuthToken(customcfg.CommandContext(cmd), profile)
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), token)
			return nil
		},
	})

	for _, whoami := range []*cobra.Command{subcommand(rootCmd, "whoami"), subcommand(auth, "whoami")} {
		if whoami == nil {
			continue
		}
		generated := whoami.RunE
		whoami.RunE = func(cmd *cobra.Command, args []string) error {
			if err := generated(cmd, args); err != nil || usage.UsageRequested(cmd) {
				return err
			}
			profile, _ := customcfg.ActiveProfile(cmd)
			host, expiresAt, ok := customcfg.OAuthStatus(profile)
			switch {
			case !ok:
			case customcfg.BearerFromOAuth():
				fmt.Fprintf(cmd.OutOrStdout(), "\nBrowser sign-in: %s (in use; access token valid until %s, renewed automatically)\n",
					host, expiresAt.Local().Format(time.RFC1123))
			default:
				fmt.Fprintf(cmd.OutOrStdout(), "\nBrowser sign-in: %s (not in use: another credential or server is selected, or it could not be read)\n", host)
			}
			return nil
		}
	}
}

func runWebLogin(cmd *cobra.Command) error {
	serverURL := customcfg.ResolvedServerURL(cmd)
	apiHost, err := customauth.APIHost(serverURL)
	if err != nil {
		return fmt.Errorf("auth login: %w", err)
	}
	profile, _ := customcfg.ActiveProfile(cmd)
	// A profile is one server's credentials. Re-pointing it here would leave its
	// stored API key aimed at the new server.
	if bound, ok := customcfg.ProfileServerURL(profile); ok {
		if boundHost, err := customauth.APIHost(bound); err != nil || boundHost != apiHost {
			return fmt.Errorf("auth login: profile %q is for %s; sign in to %s under a different --profile", profile, bound, apiHost)
		}
	}
	errOut := cmd.ErrOrStderr()

	ctx, stop := signal.NotifyContext(customcfg.CommandContext(cmd), os.Interrupt)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, webLoginTimeout)
	defer cancel()

	opts := customauth.LoginOptions{
		HTTPClient: customauth.NewHTTPClient(30 * time.Second),
		APIHost:    apiHost,
		ClientName: oauthClientName,
		Announce: func(authorizeURL string) {
			fmt.Fprintf(errOut, "Sign in to GrowthBook in your browser:\n  %s\nWaiting for you to approve the sign-in...\n", authorizeURL)
		},
	}
	if noBrowser, _ := cmd.Flags().GetBool("no-browser"); !noBrowser {
		opts.OpenBrowser = openBrowser
	}

	res, err := customauth.Login(ctx, opts)
	if err != nil {
		if output.IsAgentMode() {
			return output.AgentModeError(cmd, "auth_login_failed", err.Error(), []string{
				fmt.Sprintf("A person must approve the sign-in in the browser within %s; run the command again to retry", webLoginTimeout),
				"Or set an API key via the GBCLI_BEARER_AUTH environment variable",
			})
		}
		return fmt.Errorf("auth login: %w", err)
	}

	// Remember the server on the profile only when this command chose it.
	profileServer := ""
	if customcfg.ServerSelectedByFlag(cmd) {
		profileServer = serverURL
	}
	inKeychain, err := customcfg.SaveOAuthLogin(ctx, profile, profileServer, apiHost, res)
	if err != nil {
		return fmt.Errorf("auth login: could not save the sign-in: %w", err)
	}

	slot := ""
	if profile != "" {
		slot = fmt.Sprintf(" (profile %q)", profile)
	}
	fmt.Fprintf(errOut, "Signed in to %s%s\n", apiHost, slot)
	if inKeychain {
		fmt.Fprintln(errOut, "Credentials stored in OS keychain")
	} else {
		fmt.Fprintf(errOut, "No OS keychain available; credentials stored in %s\n", customcfg.Path())
	}
	if profile == "" && customcfg.ServerSelectedByFlag(cmd) {
		fmt.Fprintln(errOut, "This sign-in applies only to this server: pass the same server flags on later commands, or sign in with --profile <name> to remember them.")
	}

	if output.IsAgentMode() {
		summary, err := json.MarshalIndent(map[string]string{
			"status":     "signed_in",
			"api_host":   apiHost,
			"profile":    profile,
			"expires_at": time.Now().Add(time.Duration(res.Tokens.ExpiresIn) * time.Second).UTC().Format(time.RFC3339),
		}, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(cmd.OutOrStdout(), string(summary))
	}
	return nil
}

// runOAuthLogout revokes the browser sign-ins a logout covers: the default
// slot's and the active profile's.
func runOAuthLogout(cmd *cobra.Command) error {
	slots := []string{""}
	if profile, _ := customcfg.ActiveProfile(cmd); profile != "" {
		slots = append(slots, profile)
	}
	signedOut := false
	for _, slot := range slots {
		had, err := customcfg.LogoutOAuth(customcfg.CommandContext(cmd), slot)
		if err != nil {
			return fmt.Errorf("auth logout: %w", err)
		}
		signedOut = signedOut || had
	}
	if signedOut {
		fmt.Fprintln(cmd.OutOrStdout(), "Browser sign-in revoked.")
	}
	return nil
}
