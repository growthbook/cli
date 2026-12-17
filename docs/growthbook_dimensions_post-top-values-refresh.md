## growthbook dimensions post-top-values-refresh

Start Top Values refreshes

### Synopsis

Starts one warehouse query per assignment query. Each finds the most common values of every Exposure Dimension on that assignment query over the last 14 days. Poll each returned refresh until it finishes.

If a refresh of an assignment query is already running, that refresh is returned instead of starting another.

Every assignment query is checked first. If any can't be refreshed, none are started, and one 400 lists each problem by field. A refresh that passes the checks but fails to start is returned with status `failed` and its `error`; the others still run.

```
growthbook dimensions post-top-values-refresh [flags]
```

### Examples

```
  growthbook dimensions post-top-values-refresh --id <id> --assignment-query-ids '["<value 1>","<value 2>"]'
```

### Options

```
      --apply-when-finished topValues      Save each refresh's values to the topValues Exposure Dimensions of its assignment query when it succeeds. Exposure Dimensions with `custom` values are left alone. Defaults to false, which saves nothing
      --assignment-query-ids stringArray   The assignment queries whose Exposure Dimensions to refresh [required]
      --body string                        Request body as JSON (alternative to individual flags). Can also be provided via stdin.
  -h, --help                               help for post-top-values-refresh
  -i, --id string                          The id of the Data Source [required]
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

* [growthbook dimensions](growthbook_dimensions.md)	 - Dimensions used during experiment analysis
