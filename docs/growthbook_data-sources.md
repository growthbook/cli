## growthbook data-sources

How GrowthBook connects and queries your data, including cached database schema metadata (information schemas) for tables and columns

### Synopsis

How GrowthBook connects and queries your data, including cached database schema metadata (information schemas) for tables and columns.

```
growthbook data-sources [flags]
```

### Options

```
  -h, --help   help for data-sources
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
* [growthbook data-sources create](growthbook_data-sources_create.md)	 - Create a data source
* [growthbook data-sources delete](growthbook_data-sources_delete.md)	 - Delete a data source
* [growthbook data-sources get](growthbook_data-sources_get.md)	 - Get a single data source
* [growthbook data-sources get-information-schema](growthbook_data-sources_get-information-schema.md)	 - Get a Data Source's Information Schema
* [growthbook data-sources get-information-schema-table](growthbook_data-sources_get-information-schema-table.md)	 - Get a single Information Schema Table by id
* [growthbook data-sources get-warehouse-table-schema](growthbook_data-sources_get-warehouse-table-schema.md)	 - Get warehouse table schemas
* [growthbook data-sources list](growthbook_data-sources_list.md)	 - Get all data sources
* [growthbook data-sources preview-warehouse-column-values](growthbook_data-sources_preview-warehouse-column-values.md)	 - Preview distinct column values
* [growthbook data-sources refresh-information-schema](growthbook_data-sources_refresh-information-schema.md)	 - Refresh a data source's information schema
* [growthbook data-sources run-sql-query](growthbook_data-sources_run-sql-query.md)	 - Execute a read-only SQL query
* [growthbook data-sources search-warehouse-tables](growthbook_data-sources_search-warehouse-tables.md)	 - Search warehouse tables
* [growthbook data-sources update](growthbook_data-sources_update.md)	 - Update a data source
