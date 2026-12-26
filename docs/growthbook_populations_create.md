## growthbook populations create

Create a single population

### Synopsis

Create a single population

```
growthbook populations create [flags]
```

### Examples

```
  growthbook populations create --name <value> --datasource <value> --user-id-types '[]' --steps '[{"source":{"type":"factTable","factTableId":"<id>"} }]'
```

### Options

```
      --body string                 Request body as JSON (alternative to individual flags). Can also be provided via stdin.
      --datasource string           Id of the Data Source [required]
      --description string          string value
  -h, --help                        help for create
  -n, --name string                 [required]
      --owner string                The userId or email address of the owner. If an email address is provided, it will be used to look up the userId of the matching organization member. If an ID is provided, it will be validated as existing in the organization. When omitted, it defaults to the requesting member: a personal access token's owner, or the member an organization API key assumes. An organization API key acting as itself must send it, or the request fails with a 400.
  -p, --projects stringArray        Ids of the Projects the Population is in. An empty list means all Projects, which is the default for a new Population. The Data Source, every fact table and every experiment must be in each of these Projects, or in all Projects
  -s, --steps string                Steps a unit must complete, in order, to be included. A fact table step's members are the units with matching rows in each date bucket. An experiment exposure step's members are the units exposed to a standard experiment during one phase, from their first exposure on. Currently limited to 1 step with support for multiple steps coming soon. [required]
  -u, --user-id-types stringArray   Identifier types the Population can be joined on. Every step's fact table or experiment assignment query must support all of them [required]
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

* [growthbook populations](growthbook_populations.md)	 - **Beta** — these endpoints are new and may change in backwards-incompatible ways
