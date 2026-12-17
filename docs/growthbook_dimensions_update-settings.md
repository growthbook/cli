## growthbook dimensions update-settings

Change a Data Source's dimension settings

### Synopsis

Sets pre-compute for Exposure and SQL Dimensions, and the values of Exposure Dimensions per assignment query, in one call. Everything merges: anything not listed keeps its current value.

Values are applied before pre-compute. An Exposure Dimension's first values on an assignment query turn its pre-compute on, unless it was turned off, so an explicit `precompute: false` in the same request wins.

The first request that sets `precompute` on an Exposure Dimension saves the Data Source's settings, even when the flag matches the current one. After that, pre-compute flags are no longer derived from saved values.

For now, post-stratification follows pre-compute and values: an Exposure Dimension is post-stratified on an assignment query when it's pre-computed and has values there. Results of running experiments change at their next update.

Every problem is checked before anything is saved. If any change can't be made, nothing is saved and one 400 lists each problem by field.

```
growthbook dimensions update-settings [flags]
```

### Examples

```
  growthbook dimensions update-settings --id <id> --dimensions '[{"type":"sql","dimensionId":"<id>","precompute":true}]'
```

### Options

```
      --body string         Request body as JSON (alternative to individual flags). Can also be provided via stdin.
      --dimensions string   Dimensions to change. Dimensions not listed keep their settings [required]
  -h, --help                help for update-settings
  -i, --id string           The id of the Data Source [required]
  -v, --validate-only       Run every check and return the response the write would produce, without saving anything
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
