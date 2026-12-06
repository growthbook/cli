## growthbook meta

Server metadata, including the running build's version and commit for version-skew checks, plus search over the docs and this API reference

### Synopsis

Server metadata, including the running build's version and commit for version-skew checks, plus search over the docs and this API reference.

```
growthbook meta [flags]
```

### Options

```
  -h, --help   help for meta
```

### Options inherited from parent commands

```
      --agent-mode                    Enable structured errors and default TOON output for AI coding agents. Automatically enabled when a known agent environment is detected (CLAUDE_CODE, CURSOR_AGENT, etc.). Use --agent-mode=false to disable.
      --bearer-auth string            Bearer auth token: your Secret Key or Personal Access Token, sent as an Authorization Bearer header.
      --color string                  Control colored output: auto (color when output is a TTY), always, or never. Respects NO_COLOR and FORCE_COLOR env vars. (default "auto")
  -d, --debug                         Log request and response diagnostics to stderr
      --domain string                 Server template variable: domain
      --dry-run                       Preview the request that would be sent without executing it (output to stderr)
  -H, --header stringArray            Set a custom HTTP request header (format: "Key: Value"). Can be specified multiple times.
      --include-headers               Include HTTP response headers in the output
  -q, --jq string                     Filter and transform output using a jq expression (e.g., '.name', '.items[] | .id')
      --no-interactive                Disable all interactive features (auto-prompting, explorer auto-launch, TUI forms)
      --no-update-check               Disable the once-a-day check for a newer CLI version
  -o, --output-format string          Specify the output format. Options: pretty, json, yaml, toon. (default "pretty")
      --password string               HTTP Basic auth: use your GrowthBook Secret Key as the username and leave the password empty. password
      --profile growthbook profiles   Use a named credential/server profile (manage with growthbook profiles)
      --server string                 Select a server by index (for indexed servers) or name (for named servers)
      --server-url string             Override the default server URL
      --timeout string                HTTP request timeout (e.g., 30s, 5m, 100ms)
      --usage                         Print the CLI Usage schema in KDL format
      --username string               HTTP Basic auth: use your GrowthBook Secret Key as the username and leave the password empty. username
```

### SEE ALSO

* [growthbook](growthbook.md)	 - GrowthBook REST API: A command-line interface for GrowthBook — manage feature flags, experiments, metrics, and more from your terminal
* [growthbook meta get-confirmation](growthbook_meta_get-confirmation.md)	 - Get a confirmation
* [growthbook meta get-docs-page](growthbook_meta_get-docs-page.md)	 - Read a GrowthBook docs page or REST API operation
* [growthbook meta get-version](growthbook_meta_get-version.md)	 - Get the GrowthBook server version and build info
* [growthbook meta list-confirmations](growthbook_meta_list-confirmations.md)	 - List confirmations
* [growthbook meta search-docs](growthbook_meta_search-docs.md)	 - Search the GrowthBook docs and REST API reference
