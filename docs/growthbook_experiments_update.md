## growthbook experiments update

Update a single experiment

### Synopsis

Setting `status` from draft to running starts the experiment as `POST /experiments/{id}/start` does, judged on the experiment as this update leaves it, with `skipChecklist` in this body. Changing `archived` archives or unarchives it as `POST /experiments/{id}/archive` and `/unarchive` do.

```
growthbook experiments update [flags]
```

### Examples

```
  growthbook experiments update --id <id>
```

### Options

```
      --activation-metric string                                           Users must convert on this metric before being included
      --analysis string                                                    Analysis summary or conclusions for the experiment. Maps to resultSummary.conclusions in the GET response.
      --archived                                                           boolean flag
      --assignment-query assignmentQueryId                                 The assignment query, grouping its ID with the identifier type analyzed on. Mutually exclusive with the deprecated assignmentQueryId.
      --assignment-query-id assignmentQuery                                Deprecated: use assignmentQuery. Rejected when selecting a different assignment query that declares several identifier types; set `assignmentQuery.identifierType` instead.
      --attribute-scope-all-projects                                       Picker preference: show attributes from all projects in this experiment's targeting UI instead of only those in scope for its project and linked features. Does not loosen enforcement — when the organization requires registered attributes with project scoping, out-of-scope attributes are still rejected.
      --attribution-model "experimentDuration"                             Setting attribution model to "experimentDuration" is the same as selecting "Ignore Conversion Windows" for the Conversion Window Override. Setting it to `"lookbackOverride"` requires a `lookbackOverride` object to be provided. (options: firstExposure, experimentDuration, lookbackOverride)
      --auto-refresh                                                       boolean flag
      --bandit-burn-in-unit string                                         options: days, hours
      --bandit-burn-in-value float                                         number value
      --bandit-conversion-window-unit string                               options: days, hours
      --bandit-conversion-window-value float                               number value
      --bandit-schedule-unit string                                        options: days, hours
      --bandit-schedule-value float                                        number value
      --body string                                                        Request body as JSON (alternative to individual flags). Can also be provided via stdin.
      --bucket-version int                                                 integer value
      --bypass-duplicate-key-check                                         If true, allow updating the tracking key even if another experiment with the same tracking key already exist. This is ignored if the organization requires unique tracking keys as a rule. Only set this when a person has explicitly asked you to. If a check blocks you, stop and ask a person instead of working around it.
      --cluster-sub-unit-identifier string                                 The nested sub-unit identifier type analyzed within each cluster (e.g. user_id). Required when isClusterExperiment is true; must be declared by the assignment query and differ from its cluster identifier type.
      --custom-fields string                                               value
      --custom-metric-slices string                                        Custom slices that apply to ALL applicable metrics in the experiment
      --datasource-id assignmentQueryId                                    Changing it needs an assignmentQueryId from the new one, and drops the metrics, segment and SQL Dimensions that aren't from it.
      --decision-framework-settings string                                 Controls the decision framework and metric overrides for the experiment. Replaces the entire stored object on update (does not patch individual fields).
      --default-dashboard-id string                                        ID of the default dashboard for this experiment.
      --description string                                                 Markdown. Put context here, not in the name.
      --disable-sticky-bucketing                                           boolean flag
  -e, --exclude-from-payload                                               If true, the experiment is excluded from the SDK payload. Maps to resultSummary.excludeFromPayload in the GET response.
  -f, --fallback-attribute string                                          string value
  -g, --guardrail-metrics stringArray                                      list of values
      --hash-attribute string                                              string value
      --hash-version float                                                 number value
  -h, --help                                                               help for update
      --hypothesis string                                                  Markdown. If we change X, metric Y will move because Z.
      --id string                                                          The id of the requested resource [required]
      --ignore-warnings                                                    Set to true to acknowledge the warnings listed in a blocked response and continue. This covers experiment guards, locked dependents, references affected by an archive, and ramp template metrics a rule's identifier can't analyze. When the organization treats schema failures as warnings, it also covers schema and invariant warnings. It never bypasses a rejected Custom Hook. On revision publish endpoints, it can also force-publish an out-of-date draft when the caller has Bypass draft approvals access. Only set this when a person has explicitly asked you to. If a check blocks you, stop and ask a person instead of working around it.
      --in-progress-conversions string                                     options: loose, strict
      --is-cluster-experiment                                              Run as a cluster-randomized experiment: randomize on the assignment query's identifier type (the cluster, e.g. region_id) while analyzing a nested sub-unit (clusterSubUnitIdentifier, e.g. user_id). The assignment query must declare both identifier types.
      --linked-changes string                                              Required while the experiment still serves through linked changes. "materialize" keeps a stopped experiment's released variation as a permanent force rule on each linked Feature Flag; "remove" acknowledges that the linked changes stop serving. (options: materialize, remove)
      --lookback-override string                                           Controls the lookback override for the experiment. For type "window", value must be a non-negative number and valueUnit is required.
      --metric-overrides string                                            Per-metric analysis overrides for this experiment. Replaces the entire stored array (does not patch individual entries).
      --metrics stringArray                                                list of values
      --min-bucket-version int                                             integer value
  -n, --name Express checkout button                                       Short display name (e.g. Express checkout button). Put reasoning in `hypothesis` and context in `description`.
      --override-precomputed-unit-dimensions precomputedUnitDimensionIds   Whether precomputedUnitDimensionIds replaces the SQL Dimensions the Data Source pre-computes for every experiment. When false, the Data Source's are used.
      --owner string                                                       The userId or email address of the owner. If an email address is provided, it will be used to look up the userId of the matching organization member. If an ID is provided, it will be validated as existing in the organization.
      --phases string                                                      list of values
      --post-stratification-enabled string                                 When null, the organization default is used.
      --precomputed-unit-dimension-ids overridePrecomputedUnitDimensions   SQL Dimension IDs pre-computed on every update, with timeseries data. Requires the datasource to have pipeline mode enabled. Used instead of the Data Source's pre-computed SQL Dimensions while overridePrecomputedUnitDimensions is true. If a request leaves `overridePrecomputedUnitDimensions` out, a non-empty list sets it to true.
      --project string                                                     Project ID which the experiment belongs to
      --query-filter string                                                WHERE clause to add to the default experiment query
      --regression-adjustment-enabled                                      Controls whether regression adjustment (CUPED) is enabled for experiment analyses
      --released-variation-id string                                       The ID of the released variation. Maps to resultSummary.releasedVariationId in the GET response.
      --results string                                                     The result status of the experiment. Maps to resultSummary.status in the GET response. (options: dnf, won, lost, inconclusive)
      --secondary-metrics stringArray                                      list of values
      --segment-id string                                                  Only users in this segment will be included
      --sequential-testing-enabled                                         Only applicable to frequentist analyses
      --sequential-testing-tuning-parameter float                          number value
      --share-level string                                                 options: public, organization
      --skip-checklist status                                              When status starts a draft: start past its incomplete launch checklist items, as `POST /experiments/{id}/start` does. Only set this when a person has explicitly asked you to. If a check blocks you, stop and ask a person instead of working around it.
      --stats-engine string                                                options: bayesian, frequentist
      --status string                                                      options: draft, running, stopped
      --status-update-schedule string                                      JSON object
      --tags stringArray                                                   Tags for filtering and grouping. Use these instead of encoding groups in names.
      --tracking-key invalid_tracking_key                                  Key sent with exposure events. Keep it short, in kebab-case (usually the Feature Flag key). If your organization requires a tracking key format, a key that doesn't match is rejected with invalid_tracking_key. Changing it after launch splits exposures across two keys.
      --type string                                                        options: standard, multi-armed-bandit
  -v, --variations string                                                  list of values
  -w, --winner float                                                       The index of the winning variation (0-indexed). Maps to resultSummary.winner (variation ID) in the GET response.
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

* [growthbook experiments](growthbook_experiments.md)	 - Experiments (A/B Tests)
