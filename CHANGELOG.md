# Changelog

## [Unreleased]

### Added

- **Browser sign-in: `growthbook auth login --web`.** Signs in through GrowthBook's OAuth consent
  page instead of a pasted API key. The CLI stores a short-lived access token and its refresh token in the OS
  keychain and renews the access token automatically. Works in agent mode, where the interactive `auth login` is blocked.
  `--profile <name>` keeps the sign-in on a profile (created if missing), and `--no-browser`
  prints the URL instead of opening a browser.
- **`growthbook auth token`** prints a valid access token from the browser sign-in, renewing it
  first if needed. It refuses when the sign-in belongs to a different server than the one selected.

### Changed

- `auth logout` and `profiles remove` also revoke a browser sign-in, and `whoami` shows one.
- `whoami` substitutes `--domain` into the server it reports.
- `profiles use|set|remove` and the CLI's own config writes are atomic and serialized across
  concurrent `growthbook` processes.

## [5.1.0] - 2026-12-17

### Added

- **`dimensions get-settings`** and **`dimensions update-settings`** read and change a data
  source's dimension pre-compute, values and post-stratification. `update-settings
  --validate-only` checks a change without saving it.
- **`dimensions refresh-top-values`** finds the most common values of each exposure dimension, and
  **`dimensions get-top-values-refresh`** polls a refresh until it finishes.
- **Per-environment saved group uploads**: `saved-group-revisions set-upload-version` gains
  `--environment` and `--override`, `saved-groups update` gains `--environment-overrides`, and
  `saved-groups load-upload` gains `--environment`. `--current-upload-version` is no longer
  required, since an environment override can be set instead.
- `experiments create|update --override-precomputed-unit-dimensions`, `attributes list
  --include-archived` and `ramp-schedules create --ignore-warnings`.
- `analytics-explorations run-metric` accepts an ad-hoc experiment-exposure population (`steps`)
  in place of a saved `populationId`.
- Responses gain `environmentOverrides` on saved groups, `disableTopValues` on fact table columns,
  `overridePrecomputedUnitDimensions` on experiments, `identifierFromHashAttribute` on ramp
  schedule templates, and an `optimizelyImport` auto-run source.

### Changed

- **Breaking (beta): `experiments results` returns `advisories` as an object.** Read the list from
  `advisories.items`; `advisories.status` is `analyzing` while more may still appear, and `done`
  once complete. Advisories are in beta, so this ships in a minor release.

## [5.0.0] - 2026-12-07

Upgrading from 4.x: a value after a boolean flag must now be attached with `=`. `--archived false`
used to send `archived=true` without complaint, and now fails. Write `--archived=false`. Scripts
that passed `--body '{}'` to the revision commands listed under "Removed" must drop it. The Go
module path is now `github.com/growthbook/cli/v5`:

```
go install github.com/growthbook/cli/v5/cmd/growthbook@latest
```

### Changed

- **Breaking: stray arguments are rejected.** Every command used to ignore extra positional
  arguments, so a space-separated value after a boolean flag was silently dropped. `--archived
  false`, `--bandits false` or `--delete-missing false` turned the filter on, and
  `code-references submit --delete-missing false` deleted references. These now exit non-zero
  with `unexpected argument "false" … set a boolean flag with --flag=false`. Use
  `--archived=false`, or leave the flag off. A mistyped or removed subcommand (`<group> <name>`)
  now fails with `unknown command` instead of printing help and exiting 0.
- **Breaking: `--bandits` (`experiments list`, `metrics list-experiments`) and `--delete-missing`
  (`code-references submit`) are boolean switches.** They used to take `true`/`false` as a value.
  `--bandits=false` still works; `--bandits false` is now an error (see above).

### Removed

- **Breaking: `--body` / `--body-param` on revision state commands.** These request bodies were
  always empty (`{}`), and the API no longer accepts one. Drop the flag (`experiments unarchive`
  listed `--body-param` as required, so scripts copied from its docs will need the edit):
  `config-revisions`, `constant-revisions` and `saved-group-revisions`
  `recall-review|reopen|undo-review`; `feature-revisions
  delete-log-entry|discard|recall-review|reopen|undo-review`; `feature-revisions-v1
  post-feature-revision-discard`; `experiments unarchive`.
- **Breaking: flags the server ignores.** `--bypass-approval` on `experiments start|update` and
  on `publish` in `config-revisions`, `constant-revisions`, `feature-revisions`,
  `feature-revisions-v1` and `saved-group-revisions`. Approval is bypassed automatically when you
  have Bypass draft approvals access or the organization enables the REST API approval bypass.
  Also `--risk-threshold-danger` / `--risk-threshold-success` on `fact-metrics create|update`, and
  the `riskThresholdDanger` / `riskThresholdSuccess` / `winRisk` / `loseRisk` JSON fields on
  metrics, fact metrics, bulk fact imports and report metric overrides. All were deprecated and
  had no effect. Remove them from scripts.
- **Breaking: inline populations in `analytics-explorations`.** A population is now
  `{"populationId": …, "unit": …}`. The inline fact-table form (`source`, `factTableId`,
  `column`, `operator`, `values`, `rowFilters`, `aggregateFilter*`) is gone. Create it with
  `populations create` and pass its id.
- **`featureKillSwitchBehavior`** is no longer returned by `settings get`.

### Added

- **`SDK-connection-revisions`**: draft, review and publish SDK connection changes, the same
  workflow as `config-revisions` (`list`, `list-for-SDK-connection`, `get`, `create`, `latest`,
  `merge-status`, `set-settings`, `archive`, `add-webhook`, `update-webhook`, `delete-webhook`,
  `request-review`, `submit-review`, `recall-review`, `undo-review`, `reopen`,
  `schedule-publish`, `rebase`, `publish`, `discard`, `revert`).
- **Dashboard drafts**: `dashboards create --is-draft`, then `get-draft`, `update-draft`,
  `add-draft-block`, `replace-draft-block`, `remove-draft-block` and `publish-draft`.
- **`data-sources create`**, and **`meta search-docs`** (search text in `--query` or `--q`),
  **`meta get-docs-page`** and **`meta list-confirmations`**.
- **`data-sources update --connection`** changes a data source's connection, in the same shape as
  `create`, and the server tests it before saving. An empty secret keeps the stored one, but only
  through the JSON form, since an empty value counts as a missing flag:
  `-c '{"type": "postgres", …, "password": ""}'`.
- **`SDK-connections create|update`** gain `--allow-cross-origin-redirects`,
  `--allow-custom-js`, `--traces-enabled`, `--ignore-warnings` and `--skip-hooks`; `update` also
  gains `--archived` and `--bypass-approval`, and `list` gains `--archived`.
- **`SDK-webhooks create|update|delete`** gain `--bypass-approval`, `--ignore-warnings` and
  `--skip-hooks`.
- `config-revisions set-schema --value`, `config-revisions set-value --infer-undeclared-fields`,
  `event-webhooks create|update --datadog`, `experiments create-snapshot --update-scope` and
  `organizations create --owner-email`.
- Responses gain `advisories` on experiment results, `managedByIdp` on members, and a `queued`
  status on reports and contextual-bandit results.

### Deprecated

- **`scheduleRules` on feature rules** (`features create|update`, `feature-revisions
  add-rule|update-rule`). Use `feature-revisions set-rule-ramp-schedule` with no steps and a start
  or end date. It still works.
- **`managedbyIdp` on members.** Read `managedByIdp` instead.
- **`updatedId` in the `metrics update` response.** Read `metric.id` instead.
- **`showAs` on date-granularity metric dashboard blocks.** Set `showAs` on each metric value, as
  for the chart-level `showAs` deprecated in 4.1.0.

## [4.1.0] - 2026-11-17

### Added

- **`event-webhooks`** (`create`, `get`, `list`, `update`, `delete`, `test`, `list-logs`) manages
  webhooks fired from the organization's event log.
- **`SDK-webhooks`** (`create`, `list`, `update`, `delete`, `test`) manages the webhooks fired
  when an SDK connection's payload changes.
- **`webhook-secrets`** (`get`, `list`, `delete`) manages the secrets substituted into webhook URLs
  and headers at send time.
- **`audits`**: `list` shows the audit history of an entity or entity type, and `list-events` /
  `get-event` read the event log.
- **`data-sources update`**, **`data-sources delete`** and
  **`data-sources refresh-information-schema`**, plus **`information-schema-tables refresh`** for
  a single table.
- **`queries list-data-source`** lists a data source's 50 most recent queries, and
  **`queries cancel`** cancels a running one.
- **`ramp-schedules retry`** retries a ramp schedule's failed step.
- **`dimensions create|update`** gain `--timing` (`none`, `rowTimestamp` or `validityRange`) and
  `--null-label`, the label for units with no dimension value.
- **Compound fact metrics**: `fact-metrics create|update --compound-settings`, required when
  `--metric-type compound`.
- Responses gain `health` on experiment and report results, `stepFailure` on ramp schedules, and
  `banditPeriodWeighting` in `settings get`.

### Deprecated

- **The chart-level `showAs`** on dashboard blocks and analytics explorations (`analytics-explorations
  run-*`, `dashboards create|update`). Set `showAs` on each metric value instead. It still works.

## [4.0.0] - 2026-11-10

Upgrading from 3.x: `generate-types` now makes the generated types the default for every
GrowthBook instance and React hook, which can surface new type errors in your app. Pass
`--no-register` to keep the previous behavior. The command names renamed in 3.0.0 no longer work
under their old names (table under "Removed").

### Removed

- **The pre-3.0.0 command names.** They have printed a deprecation warning since 3.0.0 and are now
  gone. An old name prints its group's help instead of running, and **exits 0**, so a script that
  still calls one won't fail; search your scripts for these names. Use the new names:

  | Removed                                          | Use instead                        |
  | ------------------------------------------------ | ---------------------------------- |
  | `SDK-connections lookup-SDK-connection-by-key`   | `SDK-connections lookup`           |
  | `features get-feature-keys`                      | `features list-keys`               |
  | `features get-feature-stale`                     | `features get-stale`               |
  | `features-v1 get-feature-keys`                   | `features-v1 list-keys`            |
  | `features-v1 get-feature-stale`                  | `features-v1 get-stale`            |
  | `members update-member-role`                     | `members update-role`              |
  | `ramp-schedules get-ramp-schedule-status`        | `ramp-schedules get-status`        |
  | `ramp-schedules update-ramp-schedule-lockdown`   | `ramp-schedules update-lockdown`   |
  | `ramp-schedules update-ramp-schedule-monitoring` | `ramp-schedules update-monitoring` |
  | `ramp-schedules update-ramp-schedule-steps`      | `ramp-schedules update-steps`      |
  | `saved-groups get-saved-group-references`        | `saved-groups get-references`      |
  | `teams add-team-members`                         | `teams add-members`                |
  | `teams remove-team-member`                       | `teams remove-members`             |

### Changed

- **`go install` path is now `/v4`:**

  ```bash
  go install github.com/growthbook/cli/v4/cmd/growthbook@latest
  ```

  This affects `go install` only. npm, Homebrew, the install script and the prebuilt binaries
  are unchanged.
- **`interleavings create` no longer requires** `--datasource-id`, `--interleaving-exposure-query-id`
  or `--user-id-type`.
- **Breaking: `generate-types` registers the generated types with the SDK.** The file now ends
  with `declare module` blocks for `@growthbook/growthbook` and `@growthbook/growthbook-react`. On
  JS or React SDK 2.1.0+ this types your whole project without passing `AppFeatures` as a generic,
  so code that compiled before can fail type-checking once you regenerate:
  - Feature keys that aren't in the generated file (typos, archived features, features outside
    `--project`), and keys passed as a plain `string`.
  - Fallback values that don't match the feature's type.
  - `setAttributes` calls and `attributes` options that include an attribute that isn't defined
    in GrowthBook, or a value of the wrong type.

  To keep the previous behavior, pass `--no-register`. The file then only holds the type
  definitions, for you to pass as generics as before. SDK versions before 2.1.0 ignore the
  registration.
- **`generate-types` output changes on the next run**, even if your features didn't: it gains the
  attributes type, the registration and an `/* eslint-disable */` header. If CI fails when the
  generated file is out of date, regenerate and commit it once.

### Added

- **`--is-production`** on `environments create` and `environments update`, to mark a
  production environment.
- **`--ignore-warnings`** on `experiments create-snapshot`, to acknowledge the warnings in a
  blocked response and continue.
- **`generate-types` writes an `AppAttributes` type** from your targeting attributes. Enums become
  unions of string literals, and a dotted property such as `company.name` becomes a nested
  object (a dotted hash attribute also gets a flat `'company.id'` key, which is how the SDK reads
  it for bucketing). Every attribute is optional, so you can set them in stages. `--project` filters
  attributes as well as features.
- **`generate-types --strict-attributes`** makes every attribute a required key (its value may
  still be `null` or `undefined`), so leaving one out when setting attributes is a type error.
  Use it to catch an attribute that was added in GrowthBook but never passed to the SDK.
- **`generate-types --project` accepts several projects**, repeated (`-p prj_1 -p prj_2`) or
  comma-separated (`-p prj_1,prj_2`), to match an SDK Connection that spans projects.

## [3.4.0] - 2026-11-05

### Added

- **Remote saved group uploads**: `saved-groups create-upload-url`, `create-upload`,
  `load-upload`, `get-upload`, `list-uploads` and `delete-upload` manage the uploaded ID versions
  of a remote saved group. `saved-groups update --current-upload-version` and `saved-group-revisions
  set-upload-version` choose which upload the group uses. `saved-groups list --type` filters by
  type.
- **`interleaving-exposure-queries`** (`create`, `get`, `list`, `update`, `delete`) manages the
  exposure queries interleavings read from.
- **`interleavings`** gains `delete`, `refresh`, `get-results`, `get-status`, `get-snapshot` and
  `list-snapshots`.
- **`experiments archive`**, **`experiments unarchive`** and **`experiments delete`**.
- **`contextual-bandits delete`** and **`contextual-bandits get-status`**.
- **`ramp-schedules pause-matching`** and **`ramp-schedules rollback-matching`** act on every ramp
  schedule that matches the request.
- **Cluster experiments**: `--is-cluster-experiment` and `--cluster-sub-unit-identifier` on
  `experiments create|update` and `experiment-templates create|update` randomize on a cluster
  (e.g. `region_id`) while analyzing a nested sub-unit (e.g. `user_id`).
- **`experiments update --skip-checklist`** starts a draft past incomplete launch checklist items,
  and **`--linked-changes`** (`materialize` or `remove`) says what happens to linked Feature Flag
  changes when an experiment stops.

### Changed

- **Breaking (beta): `interleavings create|update` flags renamed.** Use `--datasource-id` instead
  of `--datasource`, and `--interleaving-exposure-query-id` instead of `--interleaving-query-id`.
  `--variations` now takes an object with `control` and `treatment` rankers, not a two-element
  array. The `ownership` and `engagementSignal` analysis types are replaced by `preference`.
  Interleavings are in closed beta, so this ships in a minor release.
- **Breaking (beta): `populations` steps no longer take `windowSettings`.** Remove it from
  `--steps` in `populations create|update`; `get` and `list` no longer return it. Aggregate filters
  now apply to the queried date range. Populations are in beta, so this ships in a minor release.

### Deprecated

- **`--bypass-approval` on `experiments start|update`** is ignored. Approval is bypassed
  automatically when the caller has Bypass draft approvals access or the organization enables the
  REST API approval bypass; otherwise, get the revision approved first.
- **`riskThresholdDanger` / `riskThresholdSuccess`** on metrics and fact metrics, and
  **`winRisk` / `loseRisk`** on settings and reports, are no longer used and always return the
  default. Stop setting them.

## [3.3.0] - 2026-10-26

### Added

- **`interleavings`** (`create`, `get`, `list`, `update`, `start`, `stop`) manages interleaving
  experiments, which compare two rankers by interleaving their results for each user.
- **`contextual-bandits create-visual-changeset`** and **`contextual-bandits
  list-visual-changesets`** manage a contextual bandit's visual changesets.
- **`--allow-unscoped-rules`** on `features create|update`, `feature-revisions
  add-rule|update-rule` and `contextual-bandits add-linked-feature|update-linked-feature`. When an
  organization requires rules to target specific environments or projects, it allows saving a rule
  that applies everywhere; without it, such a write fails with a `422` (`unscoped_rule`). The flag
  deliberately has no shorthand.
- **`contextual-bandits get-results`** gains `results.health` (traffic, SRM and multiple-exposure
  checks from the latest results run), plus `results.snapshotId` and `results.dateCreated`.
  `saved-groups get-references` gains `interleavings`.

### Changed

- **Breaking (beta): `contextual-bandits get-results` no longer returns `latest.srm`.** Read
  `results.health.srm` instead, which adds `latestPeriod`. Contextual bandits are in beta, so this
  ships in a minor release.
- **`populations create|update`**: the server now accepts only one entry in `--steps` (was up to
  20).

## [3.2.0] - 2026-10-20

### Added

- **`populations`** (`create`, `delete`, `get`, `list`, `update`) manages populations: a set of
  units defined by the steps they must complete. Populations are not yet used in analysis.
- **Confirmation holds.** When GrowthBook holds a write until a person confirms it, the command
  prints the `confirmation` object, writes the approval link to stderr, and **exits with code
  `3`**: the action has not happened yet. Check its outcome with
  **`meta get-confirmation --id <id> [--wait <seconds>]`**, which exits `0` once the action
  completed, `3` while it is still pending or running, and `1` if it was rejected, expired, or
  failed.
- **`--description` on `saved-groups create|update`**, **`--prior-sample-size` on
  `contextual-bandits create|update`**, and **`--body-param.action` / `--body-param.external-id`
  on `auto-runs append-artifact`**. `auto-runs create --source` accepts `eppo-import`.
- Actor objects (`createdBy`, `publishedBy`, revision log `user`, reviews) gain `apiKey`,
  `requestedBy` and `assumedRole`. Ramp-schedule step approvals gain `approvedByUser`, feature
  revisions gain `autoPublishEnabledByUser`, and data source assignment queries gain `projects`.

### Fixed

- **`generate-types`** types a JSON feature whose default value is an array as `unknown[]`, so
  array-valued features no longer fail to type-check. Object-valued JSON features keep
  `Record<string, unknown>`.

## [3.1.0] - 2026-10-08

### Added

- **`--owner` on `projects create` and `projects update`** sets the project's owner.
- **`--assignment-query` on `experiments create|update` and `holdouts create|update`**, and
  **`--exposure-query` on `experiment-templates create|update` and
  `ramp-schedules update-monitoring`**. Each takes an object pairing the query ID with the
  identifier type to analyze on: `{"id": "...", "identifierType": "..."}`.
- Responses gain the same `assignmentQuery` / `exposureQuery` objects (experiments, holdouts,
  experiment and ramp-schedule templates, ramp schedules, reports, safe-rollout rules), data
  source assignment queries gain `identifierTypes`, and `saved-groups get-references` also
  lists contextual bandits.

### Fixed

- **`feature-revisions set-metadata --json-schema`** (and `feature-revisions-v1
  put-feature-revision-metadata`) no longer fails with a 400. The schema's `date` field is gone
  from the request because the server sets it.

### Deprecated

- **`--assignment-query-id`** (`experiments`, `holdouts`) and **`--exposure-query-id`**
  (`experiment-templates`, `ramp-schedules update-monitoring`). Use `--assignment-query` /
  `--exposure-query` instead, e.g. `--assignment-query '{"id": "<old id>"}'`. The matching
  `assignmentQueryId` / `exposureQueryId` response fields and data source `identifierType`
  (now `identifierTypes`) are deprecated too.

## [3.0.0] - 2026-10-01

Upgrading from 2.x: pass `--owner` to `dashboards create` if you authenticate with an
organization secret API key. Renamed commands keep working under their old names with a stderr
warning, so update them before 4.0.0 (table below).

### Changed

- **`growthbook dashboards create` now calls the v2 endpoint (`POST /v2/dashboards`).** It
  accepts a new `--owner` (userId or email), and the response shape is unchanged. **With an
  organization secret API key, `--owner` is now required**: the old endpoint silently created
  an ownerless dashboard instead. The previous behavior is still available as
  `growthbook dashboards create-v1`, which is deprecated.

- **Commands renamed** to drop operation names that leaked into the subcommand. These were
  missed by the 1.0.0 naming cleanup; this finishes it. The old names still work as deprecated
  aliases that print a warning on stderr, and will be removed in 4.0.0.

  | Before                                           | After                              |
  | ------------------------------------------------ | ---------------------------------- |
  | `SDK-connections lookup-SDK-connection-by-key`   | `SDK-connections lookup`           |
  | `features get-feature-keys`                      | `features list-keys`               |
  | `features get-feature-stale`                     | `features get-stale`               |
  | `features-v1 get-feature-keys`                   | `features-v1 list-keys`            |
  | `features-v1 get-feature-stale`                  | `features-v1 get-stale`            |
  | `members update-member-role`                     | `members update-role`              |
  | `ramp-schedules get-ramp-schedule-status`        | `ramp-schedules get-status`        |
  | `ramp-schedules update-ramp-schedule-lockdown`   | `ramp-schedules update-lockdown`   |
  | `ramp-schedules update-ramp-schedule-monitoring` | `ramp-schedules update-monitoring` |
  | `ramp-schedules update-ramp-schedule-steps`      | `ramp-schedules update-steps`      |
  | `saved-groups get-saved-group-references`        | `saved-groups get-references`      |
  | `teams add-team-members`                         | `teams add-members`                |
  | `teams remove-team-member`                       | `teams remove-members`             |

- **`go install` path is now `/v3`:**

  ```bash
  go install github.com/growthbook/cli/v3/cmd/growthbook@latest
  ```

  This affects `go install` only. npm, Homebrew, the install script and the prebuilt binaries
  are unchanged.

### Removed

- **`growthbook snapshots create-snapshot`** was a duplicate of
  `growthbook experiments create-snapshot`, which takes the same flags. Use that instead.

### Deprecated

- **`growthbook dashboards create-v1`** (the old `dashboards create`, `POST /v1/dashboards`).
  Use `dashboards create`.
- **The pre-3.0.0 names of the renamed commands** (table under "Changed"). They still work, print
  a warning on stderr, and will be removed in 4.0.0.

### Added

- **`--owner` on `growthbook dashboards update`**, to reassign a dashboard's owner.
- Dashboard output (`dashboards get`, `list`, `list-for-experiment`, `create`, `update`) now
  includes `owner` and `ownerEmail`.

## [2.7.0] - 2026-09-28

Additive, plus one change to the beta contextual-bandits commands. Two new commands and twenty-two
new flags. Contextual bandits are in beta, so the flag removal below ships as a minor.

### Changed

- **`growthbook contextual-bandits update` no longer takes `--variations` or
  `--variation-weights`** (beta). The API now rejects both fields. Edit arms with the new
  `growthbook contextual-bandits update-variations` instead. Weights can no longer be set directly:
  the server now rebalances them when arms are added or removed.

### Added

- **`growthbook contextual-bandits update-variations`** (beta). Add arms (`--add-variations`),
  remove them (`--remove-variation-ids`), or rename them (`--update-variations`). Removed arms'
  ids can't be re-added, and a new arm needs a value for every linked feature.

- **`growthbook analytics-explorations run-journey`.** Run a user-journey exploration, alongside
  the existing `run-*` commands.

- **`--comment` on `growthbook features` / `features-v1` `create`, `update` and `toggle`.** Record a
  comment on the revision the change creates.

- **Targeting projects.** `--targeting-projects` and `--targeting-all-projects` on
  `growthbook feature-revisions set-metadata` (and `feature-revisions-v1
  put-feature-revision-metadata`) stage the extra projects a feature is delivered to.
  `--allow-targeting` on `growthbook projects create` / `update` controls whether other projects'
  feature flags may target this one. `--targeting-review-mode` on `growthbook settings
  set-approvals` sets, per project, whether a targeting project's approval rules also apply
  (`strict`) or only the flag's primary project governs (`loose`).

- **`--allow-running-experiment` on `growthbook visual-changesets update`, `add-visual-change` and
  `update-visual-change`.** Also accept the write while the experiment is running. It's off by
  default so a stale editor can't change a live test. (On `add-visual-change` the flag is
  `--body-param.allow-running-experiment`.)

- **`--custom-fields` on `growthbook attributes create` / `update`.** Values for the
  organization's attribute custom fields, keyed by field id.

- **`--lower-capping-settings` on `growthbook fact-metrics create` / `update`.** An independent
  lower cap. Omit it on update to keep the current one.

- **`--saved-group-format` on `growthbook SDK-connections create` / `update`.** Choose `inline`,
  `referencesV1` or `referencesV2`.

### Deprecated

- **`--saved-group-references-enabled` on `growthbook SDK-connections create` / `update`.** Use
  `--saved-group-format` instead. The old flag is still accepted for now.

## [2.6.0] - 2026-09-15

Additive, plus one flag fix. Twenty-four new commands and twenty-two new flags; nothing was
removed, and `--dry-run` behaves exactly as before everywhere, so no action is needed on upgrade.

### Added

- **`growthbook holdouts` — a new command group.** Manage holdouts end to end: `create`, `get`,
  `list`, `update`, `start` (begin the active period), `start-analysis` (begin the analysis
  period), and `stop`. `list` filters on `--stage`, `--datasource-id`, `--project-id`, and
  `--archived`.

- **`growthbook auto-runs` — a new command group.** `create`, `get`, `list`, `update`, and
  `append-artifact` for recording an agent's run and the artifacts it produced.

- **Product-analytics commands on `growthbook analytics-explorations`.** `get` returns a saved
  exploration by id; `search` finds explorable resources; `get-columns` and `get-column-values`
  enumerate a source's columns and their values; `run-sql` runs a SQL exploration alongside the
  existing `run-metric` / `run-funnel` / `run-fact-table` / `run-data-source`.

- **Warehouse SQL commands on `growthbook data-sources`.** `search-warehouse-tables`,
  `get-warehouse-table-schema`, `preview-warehouse-column-values`, and `run-sql-query` for
  exploring a data source's warehouse directly.

- **`growthbook experiments post-comment`.** Add a comment to an experiment.

- **`--restrict-access` on `growthbook projects create` / `update`.** When true, only members with
  an explicit role on the project — directly or via a team — can access it. Members with
  `manageTeam` keep access. Requires a Pro or Enterprise plan.

- **`--include-referenced-prerequisites` on `growthbook SDK-connections create` / `update`.**
  Carry prerequisite feature flags into the payload even when they target other projects. Defaults
  to true for new connections.

- **`--include-archived` on `growthbook metrics list`.** Defaults to `true`; pass `false` to return
  only non-archived metrics.

- **`--replaces` on `growthbook fact-metrics create` / `update`.** Ids of older metrics this one
  supersedes. Informational only — it links the old and new definitions in the UI and keeps
  showing results from snapshots taken before an experiment switched to this metric. Settable only
  through the API.

- **`--creatable` on `growthbook custom-fields create` / `update`.** For `enum` and `multiselect`
  fields, let users enter values beyond the predefined list.

- **`--timestamp-column` and `--user-id-columns` on `growthbook fact-tables create` / `update`.**
  Name the event-timestamp column, and map identifier types to columns for SQL that does not alias
  its columns to the identifier-type names.

- **`--default-managed-by` on `growthbook fact-tables bulk-import`.** Fallback `managedBy` for fact
  tables and fact metrics that omit it. Defaults to `api`.

- **`--comparison` on `growthbook dashboards create` / `update`.** Dashboard-wide
  compare-to-previous-period; takes precedence over any per-block comparison.

- **`--chart-settings` on the four `growthbook analytics-explorations run-*` commands.**

- **`sql-exploration` dashboard blocks.** A new block type returned by every `growthbook
  dashboards` command and accepted inside `blocks[]` — a nested body field, so pass it in `--body`
  JSON.

- **Dimension breakdowns on results.** `dimension.dimensions` is now returned under
  `growthbook experiments results`, `growthbook experiments list-results`, and every `growthbook
  reports` command that returns results, with `date`, `dynamic`, `static`, and `slice` variants.
  Response-only.

- **`force` on ramp-schedule template patch actions**, under `steps[].actions[].patch` on every
  `growthbook ramp-schedule-templates` command, and **`actions` on**
  `growthbook ramp-schedules update-ramp-schedule-steps` steps.

### Fixed

- **`--dry-run` on `growthbook fact-tables bulk-import` and `growthbook releases
  publish-revisions` never reached the server; the API's own dry run is now `--validate-only`.**
  Both endpoints take a `dryRun` body field meaning "validate and report, write nothing." It
  generated a command-local `--dry-run` flag that shadowed the CLI's global `--dry-run` ("preview
  the request, skip the network call"), and because the global is read off the command, passing it
  both set `dryRun: true` in the payload *and* short-circuited to `Network call skipped` — so the
  server-side validation could never actually run, and `--dry-run` vanished from the command's
  `Diagnostics` help section.

  The body field's flag is now `--validate-only` (`-v`); the wire field is still `dryRun`, so the
  request is unchanged. `--dry-run` goes back to meaning what it means on every other command, and
  does exactly what it did before on these two — it always skipped the network call, so no script
  changes behavior. To get the server-side gate report, switch `--dry-run` to `--validate-only`.

### Changed

- **`--number-format` accepts `time:milliseconds`.** A new option on `growthbook fact-tables
  create-virtual-column` and `update-virtual-column`, alongside `currency`, `time:seconds`,
  `memory:bytes`, and `memory:kilobytes`. Purely additive — existing values are unaffected.

## [2.5.0] - 2026-08-31

Additive only — two new flags, no commands or flags were removed or renamed, so no action is
needed on upgrade.

### Added

- **`--attribute-scope-all-projects` on `growthbook experiments create` and `growthbook
  experiments update`.** A picker preference: show attributes from all projects in the
  experiment's targeting UI instead of only those in scope for its project and linked features.
  It does not loosen enforcement — when the organization requires registered attributes with
  project scoping, out-of-scope attributes are still rejected.

- **`effectStandardError` on analysis results.** The standard error of the estimated effect,
  alongside the `percentChange` it belongs to. Returned by `growthbook experiments results`,
  `growthbook experiments list-results`, and every `growthbook reports` command that returns
  results, under `results[].metrics[].variations[].analyses[]`. Response-only, always present.

- **`effectStandardError` on experiment result variations.** The standard error of `lift`, under
  `experimentResults[].variations[]` from `growthbook metrics list-experiments`. Response-only
  and optional — returned only when available.

### Changed

- **`scheduledStopPlan.fallback` is now optional.** It was required on every scheduled stop plan;
  it is now required only when `mode` is `"auto-ship"`, and ignored for other modes. A relaxation,
  so nothing to migrate — plans that already send `fallback` keep working, and `notify`,
  `force-ship`, and `stop` plans can now omit it. Affects `growthbook experiments set-schedule
  --scheduled-stop-plan` and the `statusUpdateSchedule.scheduledStopPlan` body field on
  `growthbook experiments create` / `update`.

## [2.4.0] - 2026-08-26

Additive only — no commands or flags were added, removed, or renamed, so no action is needed on
upgrade. The new fields are all nested, so there are no new flags.

### Added

- **`errorMessage` on analysis results.** Each `analyses[]` entry under
  `results[].metrics[].variations[]` can now carry the reason that analysis failed, instead of
  reporting absent numbers with no explanation. Returned by `growthbook experiments results`,
  `growthbook experiments list-results`, and every `growthbook reports` command that returns
  results. Response-only.

- **`linkedFunnelMetricId` on funnel-exploration dashboard blocks.** Returned by every `growthbook
  dashboards` command that returns blocks, and accepted by `growthbook dashboards update` inside
  `blocks[]` — a nested body field, so pass it in `--body` JSON. Nullable. `dashboards create`
  does not take funnel-exploration blocks, so it is update-only on the request side.

### Changed

- **`seed` is now always returned on contextual bandits.** It was previously omitted when unset;
  every `growthbook contextual-bandits` command now includes it. Nothing to migrate — a script
  reading `.seed` gets a string where it could previously have got nothing.

- **Funnel-exploration blocks cap `config.dataset.steps` at 20 entries.** The API enforces the
  limit, so a longer list is rejected server-side; the CLI does not check it before sending.

## [2.3.0] - 2026-08-25

Additive only — no commands or flags were removed or renamed, so no action is needed on upgrade.

### Added

- **`growthbook config-revisions set-property`** — stage a single property of a config draft
  revision's own value, leaving every other property untouched. Prefer it over
  `config-revisions set-value` when you are changing one field: a whole-value write built from a
  stale read silently drops properties someone else added in the meantime.

  `--value null` sets the property to null rather than removing it — use `delete-property` to
  remove one. Pass `--version-param new` to auto-create a draft.

  ```bash
  growthbook config-revisions set-property --key my-config --version-param new \
    --property timeout --value 30
  ```

- **`growthbook config-revisions delete-property`** — stage removal of a single property from a
  config draft revision's own value. The config then inherits that property from its parent, if it
  has one, and every other property is untouched. Also accepts `--version-param new`.

  ```bash
  growthbook config-revisions delete-property --key my-config --version-param new \
    --property timeout
  ```

## [2.2.0] - 2026-08-24

Additive only — no commands or flags were removed or renamed, so no action is needed on upgrade.

### Added

- **`growthbook settings set-approvals`** — replace the organization's approval requirements.
  `PUT /v1/settings/approvals` covers two independent families: `--require-reviews` for feature
  flags, configs, and constants, and `--approval-flows` for saved groups. Each family is replaced
  wholesale when supplied, and omitting one leaves it untouched, so read the current values from
  `growthbook settings get` before sending a partial update.

  ```bash
  growthbook settings set-approvals --body '{
    "requireReviews": [{"requireReviewOn": true, "blockSelfApproval": true}],
    "approvalFlows": {"savedGroups": [{"required": true}]}
  }'
  ```

- **Approval settings gained `blockSelfApproval` and `requiredApproverTeams`.** Both appear on
  every entry of `requireReviews` in `growthbook settings get`, alongside a new top-level
  `approvalFlows.savedGroups` describing the saved-group approval rules.

- **`additionalRoles` on members and team project roles.** Responses from `growthbook members
  list`, `growthbook members update-member-role`, and the `growthbook teams` commands now carry
  `additionalRoles` on the member and inside each `projectRoles[]` entry. It is also accepted in
  the request bodies of `members update-member-role`, `teams create`, and `teams update` — a
  nested body field, so pass it in `--member` / `--project-roles` / `--body` JSON. There are no
  new flags.

## [2.1.1] - 2026-08-21

One flag is gone. It only ever set a server-generated diagnostic, so nothing that worked before
stops working — but a script that passes it will now fail with `unknown flag`, so it is called out
below.

### Removed

- **`growthbook fact-tables update --columns-error`.** `columnsError` is the error message the
  server produces when it cannot parse a fact table's SQL schema. It was writable by accident and
  is now read-only, maintained server-side ([growthbook#6692]). Responses still include it.

  Scripts passing `--columns-error` now fail with `unknown flag` instead of overwriting the
  server's diagnostic. The fix is to delete the flag — there is no replacement, and nothing to
  migrate to.

### Added

- **`-c` shorthand for `--columns`** on `growthbook fact-tables update`.
- Fact table responses gained `columnRefreshPending`, `archived`, `autoSliceUpdatesEnabled`, and
  fact table columns gained `sql`, `topValues`, `topValuesDate`, `dateCreated`, `dateUpdated`. No
  flag changes.

[growthbook#6692]: https://github.com/growthbook/growthbook/pull/6692

## [2.1.0] - 2026-08-19

Additive only — no commands or flags were removed or renamed, so no action is needed on upgrade.
One request field is newly deprecated but still accepted; see "Deprecated" below.

### Added

- **`growthbook custom-hooks test --original-function-args`** — the entity state *before* the
  change. When supplied, the hook also runs against that state and Incremental Changes Only
  suppression is applied, and the response gains a `suppressed` object listing the error and
  warnings the previous state produced too (the ones a real save would hide).

- **`savedGroups` targeting on feature rules and experiment phases.** `growthbook features
  create` / `update` accept `savedGroups` inside `rules[]`, and `growthbook experiments create` /
  `update-experiment` accept it inside `phases[]`. Both are nested body fields, so pass them in
  `--body` JSON — there are no new flags. Each entry is `{"match": "all"|"any"|"none", "ids":
  [...]}`.

  Note that **responses still return the older `savedGroupTargeting` shape**
  (`{"matchType": ..., "savedGroups": [...]}`), so a value you send as `savedGroups` reads back
  under the other name. That asymmetry is deliberate: it keeps a GET response postable back
  unchanged.

- **`create-snapshot` models 409 conflicts.** `growthbook snapshots create-snapshot` and
  `growthbook experiments create-snapshot` now distinguish two Incremental Pipeline conflicts —
  the dimension was already computed from the latest Overall Results (carrying
  `overallResultsAsOf`), and a full refresh of Overall Results is required first — instead of one
  unmodelled error status. Both need `--output-format json` to see the `details` payload.

- Dashboard responses carry additional global-control settings variants. No flag changes.

### Deprecated

- **`savedGroupTargeting` — use `savedGroups` instead.** Deprecated on feature rules
  (`features create` / `update`) and experiment phases (`experiments create` /
  `update-experiment`). It is still accepted, so nothing breaks now, but it will be removed in a
  future release. If both are sent, `savedGroups` wins.

  Migrating is a rename plus a field rename: `{"matchType": "all", "savedGroups": ["grp_x"]}`
  becomes `{"match": "all", "ids": ["grp_x"]}`. Only *request* bodies are affected — responses
  continue to return `savedGroupTargeting`.

## [2.0.1] - 2026-08-17

A narrow fix: 2.0.0 unintentionally renamed the request-body flags, and this restores their
original names. **It does not undo anything else in 2.0.0** — the removals and command renames in
that release still apply, so read the 2.0.0 notes below when upgrading from 1.x.

If you have not already migrated scripts to `--body-param.*`, this release needs no action from
you.

### Fixed

- **`--body-param.` prefixes are gone; request-body flags use their plain names again**
  (`--body-param.description` is `--description` once more). 2.0.0 renamed 142 flags across 15
  commands as an unintended side effect: the API deprecated the `ignoreWarnings` and
  `skipSchemaValidation` *query* parameters in favour of body fields of the same name, and that
  name collision made the generator prefix the entire request body. Dropping the deprecated query
  parameters removes the collision.

  `--ignore-warnings` and `--skip-schema-validation` still work on the same commands — they now
  set the body field, which is where the API wants them.

  If you already migrated to `--body-param.*`, revert to the plain names.

## [2.0.0] - 2026-08-17

Upgrading from 1.x: drop `--merge-now`, and update any renamed `contextual-bandits` /
`contextual-bandit-queries` commands. Both fail loudly — unknown flag or unknown command —
rather than silently misbehaving, so a dry run of your scripts will surface what needs
attention.

> **Upgrading to 2.0.1 or later?** Skip the `--body-param.` rename described under "Changed"
> below — it was an unintended side effect and 2.0.1 reverts it. Keep using the plain flag
> names. The rest of this release still applies.

### Removed

- **`--merge-now` is gone from all publish commands** (`feature-revisions publish`,
  `feature-revisions-v1 post-feature-revision-publish`, `config-revisions publish`,
  `constant-revisions publish`, `saved-group-revisions publish`). The GrowthBook API no longer
  supports it as part of publish hardening. Scripts passing it will fail with an unknown-flag
  error rather than silently not merging.

- **`contextual-bandits start` / `stop` / `refresh` no longer accept a request body** — the
  `--body` and `--body-param` flags are gone. These commands now take only `--id`.

### Changed

- **Request-body flags are now prefixed `--body-param.`** on the commands that take a
  structured body. For example `growthbook configs update --description X` becomes
  `growthbook configs update --body-param.description X`.

  > **Reverted in 2.0.1** — this was an unintended side effect, not a deliberate change.
  > Upgrade to 2.0.1 and keep using the plain flag names.

  Affected commands:

  `features create`, `features update`, `configs create`, `configs update`,
  `configs archive`, `config-revisions publish`, `config-revisions revert`,
  `config-revisions set-metadata`, `config-revisions set-projection`,
  `config-revisions set-schema`, `config-revisions set-value`,
  `feature-revisions add-rule`, `feature-revisions update-rule`,
  `feature-revisions publish`, `feature-revisions set-default-value`.

  Passing raw JSON via `--body` is unaffected, and remains the most stable way to script
  these commands.

- **`contextual-bandits` and `contextual-bandit-queries` commands renamed** to drop the redundant
  group name from every subcommand. These groups were missed by the 1.0.0 naming cleanup; this
  finishes it.

  | Before                                                       | After                                      |
  | ------------------------------------------------------------ | ------------------------------------------ |
  | `contextual-bandits get-contextual-bandit-current-weights`   | `contextual-bandits get-current-weights`   |
  | `contextual-bandits get-contextual-bandit-event`             | `contextual-bandits get-event`             |
  | `contextual-bandits list-contextual-bandit-events`           | `contextual-bandits list-events`           |
  | `contextual-bandits get-contextual-bandit-snapshot`          | `contextual-bandits get-snapshot`          |
  | `contextual-bandits list-contextual-bandit-snapshots`        | `contextual-bandits list-snapshots`        |
  | `contextual-bandits get-contextual-bandit-results`           | `contextual-bandits get-results`           |
  | `contextual-bandits get-contextual-bandit-linked-features`   | `contextual-bandits list-linked-features`  |
  | `contextual-bandits delete-contextual-bandit-linked-feature` | `contextual-bandits delete-linked-feature` |
  | `contextual-bandit-queries create-contextual-bandit-query`   | `contextual-bandit-queries create`         |
  | `contextual-bandit-queries get-contextual-bandit-query`      | `contextual-bandit-queries get`            |
  | `contextual-bandit-queries update-contextual-bandit-query`   | `contextual-bandit-queries update`         |
  | `contextual-bandit-queries delete-contextual-bandit-query`   | `contextual-bandit-queries delete`         |

- **`go install` path now carries the major version.** Go requires a `/vN` module suffix at v2+:

  ```bash
  go install github.com/growthbook/cli/v2/cmd/growthbook@latest
  ```

  This affects `go install` only — npm, Homebrew, the install script, and the prebuilt binaries are
  unchanged.

### Added

- **`learnings`** — new command group: `create`, `get`, `list`, `search`, `update`, `delete`.
- **`releases publish-revisions`** — atomic multi-entity publish.
- **`analytics-explorations run-funnel`** — funnel exploration.
- **`metrics list-experiments`** — experiments for a metric.
- **`fact-tables create-virtual-column` / `update-virtual-column` / `delete-virtual-column`**.
- **`experiments set-schedule`**.
- **`contextual-bandits cancel`**, plus `add-linked-feature` and `update-linked-feature`.
- **Revision workflow parity** — `recall-review`, `reopen`, `schedule-publish` and `undo-review`
  are now available across the `config-revisions`, `constant-revisions` and
  `saved-group-revisions` groups (previously only on `feature-revisions`).
- `configs archive` / `unarchive`, `constants archive` / `unarchive` and `saved-groups archive`
  accept request-body options (e.g. `--ignore-warnings`, `--skip-hooks`).
- `fact-tables` gains `--aggregated-fact-table-settings.restate-chunk-days`;
  `ramp-schedule-templates` gains `--order`.

## [1.0.0] - 2026-07-17

Initial general availability of the rewritten CLI, replacing the legacy (0.x) TypeScript CLI.

- Full coverage of the GrowthBook REST API, with command groups targeting the newest version of
  each endpoint (superseded versions remain available under a `-vN` suffix).
- OS-keychain credential storage, named profiles, and automatic import of a legacy
  `~/.growthbook/config.toml`.
- `--output-format pretty|json|yaml|toon`, `--jq`, `--all` auto-pagination, `--body`/stdin input,
  `--dry-run`, `--debug`, and agent mode.
- Distributed via npm, Homebrew, an install script, `go install`, and prebuilt binaries.

Upgrading from the 0.x CLI is covered in [MIGRATION.md](MIGRATION.md).
