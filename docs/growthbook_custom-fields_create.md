## growthbook custom-fields create

Create a single customField

### Synopsis

Create a single customField

```
growthbook custom-fields create [flags]
```

### Examples

```
  growthbook custom-fields create --id <id> --name <value> --type textarea --required false --sections '[]'
```

### Options

```
      --body string            Request body as JSON (alternative to individual flags). Can also be provided via stdin.
  -c, --creatable              For enum and multiselect fields, allow users to enter values beyond the predefined list
      --default-value string   JSON value (one of: string | number | boolean | date-time | date | array of string | array of number | array of boolean | array of date-time | array of date)
      --description string     Help text shown under the field.
  -h, --help                   help for create
  -i, --id jira_ticket         Unique, permanent key used in API payloads (e.g. jira_ticket). Lowercase letters, numbers, hyphens, and underscores. Put the label in `name`. [required]
  -n, --name string            The display name of the custom field [required]
      --placeholder string     string value
      --projects stringArray   list of values
  -r, --required               [required]
  -s, --sections stringArray   What types of objects this custom field is applicable to (feature, experiment, attribute, phase). Phase fields can't be required. [required]
  -t, --type string            The type of value this custom field will take (options: text, textarea, markdown, enum, multiselect, url, number, boolean, date, datetime) [required]
  -v, --values string          string value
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

* [growthbook custom-fields](growthbook_custom-fields.md)	 - Operations for custom-fields
