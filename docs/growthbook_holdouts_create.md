## growthbook holdouts create

Create a single holdout

### Synopsis

Creates a Holdout. The Holdout starts in the `draft` stage. Use the start endpoint to start it.

```
growthbook holdouts create [flags]
```

### Examples

```
  growthbook holdouts create --name <value>
```

### Options

```
      --assignment-query assignmentQueryId    The assignment query, grouping its ID with the identifier type analyzed on. Mutually exclusive with the deprecated assignmentQueryId.
      --assignment-query-id assignmentQuery   Deprecated: use assignmentQuery. Rejected when selecting a different assignment query that declares several identifier types; set `assignmentQuery.identifierType` instead.
      --body string                           Request body as JSON (alternative to individual flags). Can also be provided via stdin.
      --datasource-id string                  string value
      --description string                    Markdown. Put context here, not in the name.
  -e, --environments string                   Per-environment state, keyed by environment ID. Environments not listed are disabled.
  -g, --goal-metrics stringArray              list of values
      --hash-attribute string                 string value
  -h, --help                                  help for create
      --holdout-size float                    Proportion of traffic held out, expressed as a decimal (e.g. 0.05 for 5%). Defaults to 0.05. Maximum 0.5.
  -m, --measurement-size holdoutSize          Proportion of traffic sampled from outside the holdout group to compare against it, expressed as a decimal (e.g. 0.05 for 5%). Defaults to holdoutSize. Together with `holdoutSize`, at most 1.
  -n, --name description                      Short display name. Put details in description. [required]
      --owner string                          The userId or email address of the owner. If an email address is provided, it will be used to look up the userId of the matching organization member. If an ID is provided, it will be validated as existing in the organization.
  -p, --projects stringArray                  Project IDs this Holdout applies to. Omit or send an empty array for All Projects.
      --saved-group-targeting string          list of values
      --secondary-metrics stringArray         list of values
      --skip-as-default-holdout               When true, this Holdout is not selected automatically when creating Feature Flags or Experiments in Projects assigned to the Holdout.
      --stats-engine string                   Statistics engine used to analyze this Holdout. (options: bayesian, frequentist)
      --status-update-schedule startAt        Automatic stage transitions for the Holdout. Dates must be consecutive: startAt before `startAnalysisPeriodAt` before `stopAt`. Send `null` to delete the schedule.
      --tags stringArray                      Tags for filtering and grouping. Use these instead of encoding groups in names.
      --targeting-condition string            Targeting condition as a JSON string.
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

* [growthbook holdouts](growthbook_holdouts.md)	 - Hold a share of traffic out of all experiments to measure their combined effect
