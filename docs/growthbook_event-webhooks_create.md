## growthbook event-webhooks create

Create an event webhook

### Synopsis

The URL and header values can reference webhook secrets as `{ { KEY } }`, which are filled in at send time. A `datadog` webhook must use `POST` and send its API key in a `DD-API-KEY` header; see [Send changes to Datadog](https://docs.growthbook.io/integrations/datadog#send-changes-to-datadog).

```
growthbook event-webhooks create [flags]
```

### Examples

```
  growthbook event-webhooks create --url https://ajar-hippodrome.org --name <value> --enabled false --payload-type slack
```

### Options

```
      --body string                Request body as JSON (alternative to individual flags). Can also be provided via stdin.
      --datadog string             JSON object
      --enabled                    [required]
      --environments stringArray   list of values
      --events datadog             Event names or wildcards such as "feature.*", or "*" for every event. Required, except a datadog webhook defaults to "*" and sends only the events it supports.
      --headers string             value
  -h, --help                       help for create
  -m, --method string              options: POST, PUT, PATCH
  -n, --name string                [required]
      --payload-type string        options: raw, json, slack, discord, datadog [required]
      --projects stringArray       list of values
      --tags stringArray           list of values
      --timeout-seconds string     Request timeout in seconds, up to the server maximum (120 unless configured). Null uses the default.
  -u, --url datadog                Where events are sent. For a datadog webhook, Datadog's event intake for your site: `https://event-management-intake.datadoghq.com/api/v2/events`, `https://event-management-intake.us3.datadoghq.com/api/v2/events`, `https://event-management-intake.us5.datadoghq.com/api/v2/events`, `https://event-management-intake.datadoghq.eu/api/v2/events`, `https://event-management-intake.ap1.datadoghq.com/api/v2/events`, `https://event-management-intake.ap2.datadoghq.com/api/v2/events`, `https://event-management-intake.ddog-gov.com/api/v2/events`. [required]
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

* [growthbook event-webhooks](growthbook_event-webhooks.md)	 - Send GrowthBook events (feature, experiment and other changes) to your own endpoint
