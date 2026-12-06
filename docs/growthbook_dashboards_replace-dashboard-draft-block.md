## growthbook dashboards replace-dashboard-draft-block

Replace one block in a dashboard's draft

### Synopsis

Replace one block in a dashboard's draft

```
growthbook dashboards replace-dashboard-draft-block [flags]
```

### Examples

```
  growthbook dashboards replace-dashboard-draft-block --id <id> --block-id <id>
```

### Options

```
      --block-id string                                      [required]
      --body string                                          Request body as JSON (alternative to individual flags). Can also be provided via stdin.
      --body-param string                                    JSON value (variants: markdown: { title: string, description: string, snapshotId: string, layout: object, ... }, experiment-metadata: { title: string, description: string, snapshotId: string, layout: object, ... }, experiment-metric: { title: string, description: string, snapshotId: string, layout: object, ... }, metric-experiments: { title: string, description: string, snapshotId: string, layout: object, ... }, experiments-scaled-impact: { title: string, description: string, snapshotId: string, layout: object, ... }, experiments-win-rate: { title: string, description: string, snapshotId: string, layout: object, ... }, experiments-status: { title: string, description: string, snapshotId: string, layout: object, ... }, experiment-dimension: { title: string, description: string, snapshotId: string, layout: object, ... }, experiment-time-series: { title: string, description: string, snapshotId: string, layout: object, ... }, experiment-traffic: { title: string, description: string, snapshotId: string, layout: object, ... }, sql-explorer: { title: string, description: string, snapshotId: string, layout: object, ... }, metric-explorer: { title: string, description: string, snapshotId: string, layout: object, ... }, metric-exploration: { title: string, description: string, snapshotId: string, layout: object, ... }, fact-table-exploration: { title: string, description: string, snapshotId: string, layout: object, ... }, data-source-exploration: { title: string, description: string, snapshotId: string, layout: object, ... }, funnel-exploration: { title: string, description: string, snapshotId: string, layout: object, ... }, sql-exploration: { title: string, description: string, snapshotId: string, layout: object, ... })
      --body-param.data-source-exploration string            DashboardBlockInput_DataSourceExploration variant as JSON
      --body-param.experiment-dimension string               DashboardBlockInput_ExperimentDimension variant as JSON
      --body-param.experiment-metadata string                DashboardBlockInput_ExperimentMetadata variant as JSON
      --body-param.experiment-metric string                  DashboardBlockInput_ExperimentMetric variant as JSON
      --body-param.experiment-time-series string             DashboardBlockInput_ExperimentTimeSeries variant as JSON
      --body-param.experiment-traffic string                 DashboardBlockInput_ExperimentTraffic variant as JSON
      --body-param.experiment-traffic.description string     [required]
      --body-param.experiment-traffic.experiment-id string   [required]
      --body-param.experiment-traffic.layout string          JSON object
      --body-param.experiment-traffic.show-table             [required]
      --body-param.experiment-traffic.show-timeseries        [required]
      --body-param.experiment-traffic.snapshot-id string     string value
      --body-param.experiment-traffic.title string           [required]
      --body-param.experiments-scaled-impact string          DashboardBlockInput_ExperimentsScaledImpact variant as JSON
      --body-param.experiments-status string                 DashboardBlockInput_ExperimentsStatus variant as JSON
      --body-param.experiments-win-rate string               DashboardBlockInput_ExperimentsWinRate variant as JSON
      --body-param.fact-table-exploration string             DashboardBlockInput_FactTableExploration variant as JSON
      --body-param.funnel-exploration string                 DashboardBlockInput_FunnelExploration variant as JSON
      --body-param.markdown string                           DashboardBlockInput_Markdown variant as JSON
      --body-param.markdown.content string                   [required]
      --body-param.markdown.description string               [required]
      --body-param.markdown.layout string                    JSON object
      --body-param.markdown.snapshot-id string               string value
      --body-param.markdown.title string                     [required]
      --body-param.metric-experiments string                 DashboardBlockInput_MetricExperiments variant as JSON
      --body-param.metric-exploration string                 DashboardBlockInput_MetricExploration variant as JSON
      --body-param.metric-explorer string                    DashboardBlockInput_MetricExplorer variant as JSON
      --body-param.sql-exploration string                    DashboardBlockInput_SQLExploration variant as JSON
      --body-param.sql-explorer string                       DashboardBlockInput_SQLExplorer variant as JSON
  -h, --help                                                 help for replace-dashboard-draft-block
  -i, --id string                                            [required]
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

* [growthbook dashboards](growthbook_dashboards.md)	 - Operations for dashboards
