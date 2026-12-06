## growthbook dashboards

Operations for dashboards

### Synopsis

Operations for dashboards

```
growthbook dashboards [flags]
```

### Options

```
  -h, --help   help for dashboards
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
* [growthbook dashboards add-dashboard-draft-block](growthbook_dashboards_add-dashboard-draft-block.md)	 - Add one block to a dashboard's draft
* [growthbook dashboards create](growthbook_dashboards_create.md)	 - Create a single dashboard
* [growthbook dashboards create-v1](growthbook_dashboards_create-v1.md)	 - Create a single dashboard
* [growthbook dashboards delete](growthbook_dashboards_delete.md)	 - Delete a single dashboard
* [growthbook dashboards get](growthbook_dashboards_get.md)	 - Get a single dashboard
* [growthbook dashboards get-dashboard-draft](growthbook_dashboards_get-dashboard-draft.md)	 - Get a dashboard's draft, or the content a new draft would start from
* [growthbook dashboards list](growthbook_dashboards_list.md)	 - Get all dashboards
* [growthbook dashboards list-for-experiment](growthbook_dashboards_list-for-experiment.md)	 - Get all dashboards for an experiment
* [growthbook dashboards publish-dashboard-draft](growthbook_dashboards_publish-dashboard-draft.md)	 - Publish a dashboard's draft as its next version
* [growthbook dashboards remove-dashboard-draft-block](growthbook_dashboards_remove-dashboard-draft-block.md)	 - Remove one block from a dashboard's draft
* [growthbook dashboards replace-dashboard-draft-block](growthbook_dashboards_replace-dashboard-draft-block.md)	 - Replace one block in a dashboard's draft
* [growthbook dashboards update](growthbook_dashboards_update.md)	 - Update a single dashboard
* [growthbook dashboards update-dashboard-draft](growthbook_dashboards_update-dashboard-draft.md)	 - Change a draft's title or dashboard-wide controls
