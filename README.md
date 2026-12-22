# growthbook

Command-line interface for the *GrowthBook REST* API.

[![Built by Speakeasy](https://img.shields.io/badge/Built_by-SPEAKEASY-374151?style=for-the-badge&labelColor=f3f4f6)](https://www.speakeasy.com/?utm_source=github-com/growthbook/cli&utm_campaign=cli)
[![License: MIT](https://img.shields.io/badge/LICENSE_//_MIT-3b5bdb?style=for-the-badge&labelColor=eff6ff)](https://opensource.org/licenses/MIT)

## Installation

The recommended way to install is via **npm**, which installs a small launcher that downloads the prebuilt binary for your platform:

```bash
npm i -g growthbook
```

Prefer a standalone binary with no Node.js dependency? An install script, `go install`, and prebuilt downloads are covered under [CLI Installation](#cli-installation) below.

## Versioning and stability

This CLI follows [semantic versioning](https://semver.org): breaking changes ship only in a **major** release and are called out in the [changelog](CHANGELOG.md). Additive changes (new commands, flags, or response fields) are **minor** releases; fixes are **patch** releases. We recommend pinning to a version you have tested.

The CLI checks for a newer release at most once a day and prints a one-line notice to stderr (never stdout) when one is available and compatible with your server. Disable it with `--no-update-check` or `GBCLI_NO_UPDATE_CHECK=1`; it is also off automatically in CI and non-interactive shells.

### Command versioning

Each command group targets the **newest** version of its API endpoint — e.g. `features` is the latest (v2) feature API. When a command is superseded, the previous version stays available under a version suffix (e.g. `features-v1`), deprecated and printing a one-line notice to stderr. When a newer API version lands, the base group advances to it and the prior version becomes the next `-vN`.

Because the bare command then returns the newer version's response shape, **re-pointing a base command is a breaking change: it ships as a major release with the change called out in the changelog** — so you can pin the prior major or move to the explicit `-vN` command on your own schedule.

<!-- Start Summary [summary] -->
## Summary

GrowthBook REST API: A command-line interface for GrowthBook — manage feature flags, experiments, metrics, and more from your terminal.

Endpoints are versioned by path prefix: `/v1` (stable) and `/v2` (improved shapes). Each command group targets the newest version of its endpoint; superseded versions remain available under a `-vN` suffix.

Authenticate with a Secret Key or Personal Access Token via `--bearer-auth` (or the `GBCLI_BEARER_AUTH` environment variable). Run `growthbook configure` to store credentials, or `growthbook whoami` to check the active configuration.
<!-- End Summary [summary] -->

<!-- Start Table of Contents [toc] -->
## Table of Contents
<!-- $toc-max-depth=2 -->
* [growthbook](#growthbook)
  * [Installation](#installation)
  * [Versioning and stability](#versioning-and-stability)
  * [CLI Installation](#cli-installation)
  * [Shell Completion](#shell-completion)
  * [CLI Example Usage](#cli-example-usage)
  * [Authentication](#authentication)
  * [Profiles](#profiles)
  * [Generating TypeScript types](#generating-typescript-types)
  * [Available Commands](#available-commands)
  * [Request Body Input](#request-body-input)
  * [Server Selection](#server-selection)
  * [Output Formats](#output-formats)
  * [Pagination](#pagination)
  * [Error Handling](#error-handling)
  * [Diagnostics](#diagnostics)
* [Development](#development)
  * [Maturity](#maturity)
  * [Contributions](#contributions)

<!-- End Table of Contents [toc] -->

<!-- Start CLI Installation [installation] -->
## CLI Installation

### Quick Install (Linux/macOS)

```bash
curl -fsSL https://raw.githubusercontent.com/growthbook/cli/main/scripts/install.sh | bash
```

### Quick Install (Windows PowerShell)

```powershell
iwr -useb https://raw.githubusercontent.com/growthbook/cli/main/scripts/install.ps1 | iex
```

### Go Install

Alternatively, install directly via Go:

```bash
go install github.com/growthbook/cli/v5/cmd/growthbook@latest
```

### Manual Download

Download pre-built binaries for your platform from the [releases page](https://github.com/growthbook/cli/releases).
<!-- End CLI Installation [installation] -->

<!-- Start Shell Completion [completion] -->
## Shell Completion

Shell completions are available for Bash, Zsh, Fish, and PowerShell.

### Bash

```bash
# Add to ~/.bashrc:
source <(growthbook completion bash)

# Or install permanently:
growthbook completion bash > /etc/bash_completion.d/growthbook
```

### Zsh

```zsh
# Add to ~/.zshrc:
source <(growthbook completion zsh)

# Or install permanently:
growthbook completion zsh > "${fpath[1]}/_growthbook"
```

### Fish

```fish
growthbook completion fish | source

# Or install permanently:
growthbook completion fish > ~/.config/fish/completions/growthbook.fish
```

### PowerShell

```powershell
growthbook completion powershell | Out-String | Invoke-Expression
```
<!-- End Shell Completion [completion] -->

<!-- Start CLI Example Usage [usage] -->
## CLI Example Usage

### Example

```bash
growthbook get-SDK-payload --bearer-auth 'Bearer test_token' --key '<key>'

```
<!-- End CLI Example Usage [usage] -->

<!-- Start Authentication [security] -->
## Authentication

Authentication credentials can be configured in four ways (in order of priority):

### 1. Command-line flags

Pass credentials directly as flags to any command:

```bash
growthbook --bearer-auth <value> --username <value> --password <value> <command> [arguments]
```

### 2. Environment variables

Set credentials via environment variables:

| Variable | Description |
|----------|-------------|
| `GBCLI_BEARER_AUTH` | Bearer auth token: your Secret Key or Personal Access Token, sent as an Authorization Bearer header. |
| `GBCLI_USERNAME` | HTTP Basic auth: use your GrowthBook Secret Key as the username and leave the password empty. username |
| `GBCLI_PASSWORD` | HTTP Basic auth: use your GrowthBook Secret Key as the username and leave the password empty. password |

### 3. OS Keychain (recommended for workstations)

Credentials are stored securely in your operating system's keychain when you run:

```bash
growthbook configure
```

Secret credentials (tokens, API keys, passwords) are automatically stored in:
- **macOS**: Keychain
- **Linux**: GNOME Keyring / KWallet (via D-Bus Secret Service)
- **Windows**: Windows Credential Locker

If no keychain is available (e.g., in CI environments), credentials fall back to the config file.

### 4. Configuration file

Run the interactive `configure` command to store non-secret settings:

```bash
growthbook configure
```

Configuration is stored in `~/.config/growthbook/config.yaml`.
<!-- End Authentication [security] -->

## Browser sign-in

Sign in through your browser instead of creating and pasting an API key:

```bash
growthbook auth login --web
```

The CLI opens GrowthBook's consent page, where you pick the organization and what the CLI may do, then stores a short-lived access token and the refresh token that renews it in your OS keychain (or, on a machine with no keychain, in the CLI's config file, readable only by you). Signing in types and prints nothing secret, so this is also the sign-in to use from a coding agent: it works in agent mode, with a person approving in the browser.

```bash
# Self-hosted, or several environments: keep each sign-in on a profile
growthbook auth login --web --profile staging --server-url https://gb.staging.example.com/api

growthbook auth login --web --no-browser   # print the sign-in URL instead of opening a browser
growthbook auth token                      # print a valid access token (a secret), for scripts and other tools
growthbook auth logout                     # revoke the sign-in (default and active profile) and clear stored credentials
```

A browser sign-in ranks below credentials given by flag or environment variable and above a stored API key, and is only ever sent to the server it was issued by. If it applies but has expired, been revoked, or cannot be read from the keychain, the command stops with an error instead of continuing as a stored API key. A profile holds one server's credentials: sign in to a different server under a different `--profile`. It needs GrowthBook Cloud or a self-hosted server with the OAuth authorization server enabled (the default) and reachable over https. The browser must be on the same machine as the CLI. API keys remain the way to authenticate in CI and other headless environments.

## Profiles

Profiles let you switch between GrowthBook environments (e.g. cloud, staging, self-hosted), each with its own server URL and API key. Keys are stored in your OS keychain, not in plaintext config.

```bash
# Create or update a profile (the key comes from --bearer-auth, stored in the keychain)
growthbook profiles set staging --server-url https://gb.staging.example.com/api --bearer-auth secret_xxx

growthbook profiles use staging      # make it the active profile
growthbook profiles list             # show configured profiles
growthbook profiles remove staging   # delete one
```

Select a profile for a single command with `--profile <name>`, or set `GBCLI_PROFILE` in your environment. (Upgrading from the legacy CLI? An existing `~/.growthbook/config.toml` is imported into profiles automatically on first run — see [MIGRATION.md](MIGRATION.md).)

## Generating TypeScript types

`generate-types` fetches all of your features and attributes and writes TypeScript `AppFeatures` and `AppAttributes` definitions, giving you type-safe feature keys, feature values and targeting attributes in the GrowthBook SDK:

```bash
growthbook generate-types                                   # → ./growthbook-types/app-features.ts
growthbook generate-types --output ./src/types --filename growthbook.ts
growthbook generate-types --project prj_123                 # limit to one project
growthbook generate-types -p prj_123 -p prj_456             # or several, to match an SDK Connection
```

The file also registers both types with the SDK, so every GrowthBook instance and React hook is typed with no generics (JS and React SDK 2.1.0+). Pass `--no-register` to leave the registration out.

Attributes are optional keys by default. Pass `--strict-attributes` to make each one required, so an attribute added in GrowthBook but never passed to the SDK is a type error.

<!-- Start Available Commands [operations] -->
## Available Commands

<details open>
<summary>Available commands</summary>

* [`get-SDK-payload`](docs/growthbook_get-SDK-payload.md) - Get a SDK payload
* [`copy-transform`](docs/growthbook_copy-transform.md)

### [features-v1](docs/growthbook_features-v1.md)

* [`~~list~~`](docs/growthbook_features-v1_list.md) - Get all features :warning: **Deprecated**
* [`~~create~~`](docs/growthbook_features-v1_create.md) - Create a single feature :warning: **Deprecated**
* [`~~get~~`](docs/growthbook_features-v1_get.md) - Get a single feature :warning: **Deprecated**
* [`~~update~~`](docs/growthbook_features-v1_update.md) - Partially update a feature :warning: **Deprecated**
* [`~~delete~~`](docs/growthbook_features-v1_delete.md) - Deletes a single feature :warning: **Deprecated**
* [`~~toggle~~`](docs/growthbook_features-v1_toggle.md) - Toggle a feature in one or more environments :warning: **Deprecated**
* [`~~revert~~`](docs/growthbook_features-v1_revert.md) - Revert a feature to a specific revision :warning: **Deprecated**
* [`~~list-keys~~`](docs/growthbook_features-v1_list-keys.md) - Get list of feature keys :warning: **Deprecated**
* [`~~get-stale~~`](docs/growthbook_features-v1_get-stale.md) - Get stale status for one or more features :warning: **Deprecated**

### [feature-revisions-v1](docs/growthbook_feature-revisions-v1.md)

* [`~~list-revisions~~`](docs/growthbook_feature-revisions-v1_list-revisions.md) - List feature revisions :warning: **Deprecated**
* [`~~list-for-feature~~`](docs/growthbook_feature-revisions-v1_list-for-feature.md) - List revisions for a feature :warning: **Deprecated**
* [`~~create~~`](docs/growthbook_feature-revisions-v1_create.md) - Create a draft revision :warning: **Deprecated**
* [`~~get-feature-revision-latest~~`](docs/growthbook_feature-revisions-v1_get-feature-revision-latest.md) - Get the most recent active draft revision :warning: **Deprecated**
* [`~~get-feature-revision~~`](docs/growthbook_feature-revisions-v1_get-feature-revision.md) - Get a single feature revision :warning: **Deprecated**
* [`~~put-feature-revision-metadata~~`](docs/growthbook_feature-revisions-v1_put-feature-revision-metadata.md) - Update revision metadata (comment, title, feature metadata) :warning: **Deprecated**
* [`~~put-feature-revision-default-value~~`](docs/growthbook_feature-revisions-v1_put-feature-revision-default-value.md) - Set the default value in a draft revision :warning: **Deprecated**
* [`~~put-feature-revision-prerequisites~~`](docs/growthbook_feature-revisions-v1_put-feature-revision-prerequisites.md) - Set feature-level prerequisites in a draft revision :warning: **Deprecated**
* [`~~put-feature-revision-holdout~~`](docs/growthbook_feature-revisions-v1_put-feature-revision-holdout.md) - Set holdout in a draft revision :warning: **Deprecated**
* [`~~put-feature-revision-archive~~`](docs/growthbook_feature-revisions-v1_put-feature-revision-archive.md) - Set archived state in a draft revision :warning: **Deprecated**
* [`~~post-feature-revision-toggle~~`](docs/growthbook_feature-revisions-v1_post-feature-revision-toggle.md) - Toggle an environment on/off in a draft revision :warning: **Deprecated**
* [`~~post-feature-revision-rule-add~~`](docs/growthbook_feature-revisions-v1_post-feature-revision-rule-add.md) - Add a rule to a draft revision :warning: **Deprecated**
* [`~~put-feature-revision-rule~~`](docs/growthbook_feature-revisions-v1_put-feature-revision-rule.md) - Update a rule in a draft revision :warning: **Deprecated**
* [`~~delete-feature-revision-rule~~`](docs/growthbook_feature-revisions-v1_delete-feature-revision-rule.md) - Delete a rule from a draft revision :warning: **Deprecated**
* [`~~post-feature-revision-rules-reorder~~`](docs/growthbook_feature-revisions-v1_post-feature-revision-rules-reorder.md) - Reorder rules in an environment :warning: **Deprecated**
* [`~~put-feature-revision-rule-ramp-schedule~~`](docs/growthbook_feature-revisions-v1_put-feature-revision-rule-ramp-schedule.md) - Set ramp schedule for a rule :warning: **Deprecated**
* [`~~delete-feature-revision-rule-ramp-schedule~~`](docs/growthbook_feature-revisions-v1_delete-feature-revision-rule-ramp-schedule.md) - Remove ramp schedule from a rule :warning: **Deprecated**
* [`~~post-feature-revision-request-review~~`](docs/growthbook_feature-revisions-v1_post-feature-revision-request-review.md) - Request review for a draft revision :warning: **Deprecated**
* [`~~post-feature-revision-submit-review~~`](docs/growthbook_feature-revisions-v1_post-feature-revision-submit-review.md) - Submit a review on a draft revision :warning: **Deprecated**
* [`~~get-feature-revision-merge-status~~`](docs/growthbook_feature-revisions-v1_get-feature-revision-merge-status.md) - Get merge status for a draft revision :warning: **Deprecated**
* [`~~post-feature-revision-rebase~~`](docs/growthbook_feature-revisions-v1_post-feature-revision-rebase.md) - Rebase a draft revision onto the current live version :warning: **Deprecated**
* [`~~post-feature-revision-publish~~`](docs/growthbook_feature-revisions-v1_post-feature-revision-publish.md) - Publish a draft revision :warning: **Deprecated**
* [`~~post-feature-revision-discard~~`](docs/growthbook_feature-revisions-v1_post-feature-revision-discard.md) - Discard a draft revision :warning: **Deprecated**
* [`~~post-feature-revision-revert~~`](docs/growthbook_feature-revisions-v1_post-feature-revision-revert.md) - Revert the feature to a prior revision :warning: **Deprecated**

### [features](docs/growthbook_features.md)

* [`list`](docs/growthbook_features_list.md) - Get all features
* [`create`](docs/growthbook_features_create.md) - Create a single feature
* [`get`](docs/growthbook_features_get.md) - Get a single feature
* [`update`](docs/growthbook_features_update.md) - Partially update a feature
* [`delete`](docs/growthbook_features_delete.md) - Deletes a single feature
* [`toggle`](docs/growthbook_features_toggle.md) - Toggle a feature in one or more environments
* [`revert`](docs/growthbook_features_revert.md) - Revert a feature to a specific revision
* [`list-keys`](docs/growthbook_features_list-keys.md) - Get list of feature keys
* [`get-stale`](docs/growthbook_features_get-stale.md) - Get stale status for one or more features

### [feature-revisions](docs/growthbook_feature-revisions.md)

* [`list-revisions`](docs/growthbook_feature-revisions_list-revisions.md) - List revisions across all features
* [`list-for-feature`](docs/growthbook_feature-revisions_list-for-feature.md) - List revisions for a feature
* [`create`](docs/growthbook_feature-revisions_create.md) - Create a draft revision
* [`latest`](docs/growthbook_feature-revisions_latest.md) - Get the most recent active draft revision
* [`get`](docs/growthbook_feature-revisions_get.md) - Get a single feature revision
* [`diff`](docs/growthbook_feature-revisions_diff.md) - Diff a revision against another revision
* [`set-metadata`](docs/growthbook_feature-revisions_set-metadata.md) - Update revision metadata
* [`set-default-value`](docs/growthbook_feature-revisions_set-default-value.md) - Set the default value in a draft revision
* [`set-prerequisites`](docs/growthbook_feature-revisions_set-prerequisites.md) - Set feature-level prerequisites in a draft revision
* [`set-holdout`](docs/growthbook_feature-revisions_set-holdout.md) - Set holdout in a draft revision
* [`archive`](docs/growthbook_feature-revisions_archive.md) - Set archived state in a draft revision
* [`toggle`](docs/growthbook_feature-revisions_toggle.md) - Toggle an environment on/off in a draft revision
* [`add-rule`](docs/growthbook_feature-revisions_add-rule.md) - Add a rule to a draft revision
* [`update-rule`](docs/growthbook_feature-revisions_update-rule.md) - Update a rule in a draft revision
* [`delete-rule`](docs/growthbook_feature-revisions_delete-rule.md) - Delete a rule from a draft revision
* [`reorder-rules`](docs/growthbook_feature-revisions_reorder-rules.md) - Reorder rules in the revision
* [`set-rule-ramp-schedule`](docs/growthbook_feature-revisions_set-rule-ramp-schedule.md) - Set ramp schedule for a rule
* [`delete-rule-ramp-schedule`](docs/growthbook_feature-revisions_delete-rule-ramp-schedule.md) - Remove ramp schedule from a rule
* [`request-review`](docs/growthbook_feature-revisions_request-review.md) - Request review for a draft revision
* [`schedule-publish`](docs/growthbook_feature-revisions_schedule-publish.md) - Schedule (or cancel) a deferred publish for a draft revision
* [`submit-review`](docs/growthbook_feature-revisions_submit-review.md) - Submit a review on a draft revision
* [`recall-review`](docs/growthbook_feature-revisions_recall-review.md) - Recall a review request (revert to draft)
* [`undo-review`](docs/growthbook_feature-revisions_undo-review.md) - Undo a reviewer's own review verdict
* [`log`](docs/growthbook_feature-revisions_log.md) - List the activity log for a revision
* [`add-log-comment`](docs/growthbook_feature-revisions_add-log-comment.md) - Edit the comment text of an owned log entry
* [`delete-log-entry`](docs/growthbook_feature-revisions_delete-log-entry.md) - Delete an owned revision Comment entry
* [`merge-status`](docs/growthbook_feature-revisions_merge-status.md) - Get merge status for a draft revision
* [`rebase-preview`](docs/growthbook_feature-revisions_rebase-preview.md) - Preview a rebase without applying it
* [`rebase`](docs/growthbook_feature-revisions_rebase.md) - Rebase a draft revision onto the current live version
* [`publish`](docs/growthbook_feature-revisions_publish.md) - Publish a draft revision
* [`discard`](docs/growthbook_feature-revisions_discard.md) - Discard a draft revision
* [`reopen`](docs/growthbook_feature-revisions_reopen.md) - Reopen a discarded revision as a draft
* [`revert`](docs/growthbook_feature-revisions_revert.md) - Revert the feature to a prior revision

### [archetypes](docs/growthbook_archetypes.md)

* [`list`](docs/growthbook_archetypes_list.md) - Get the organization's archetypes
* [`create`](docs/growthbook_archetypes_create.md) - Create a single archetype
* [`get`](docs/growthbook_archetypes_get.md) - Get a single archetype
* [`update`](docs/growthbook_archetypes_update.md) - Update a single archetype
* [`delete`](docs/growthbook_archetypes_delete.md) - Deletes a single archetype

### [experiments](docs/growthbook_experiments.md)

* [`list`](docs/growthbook_experiments_list.md) - Get all experiments
* [`create`](docs/growthbook_experiments_create.md) - Create a single experiment
* [`list-results`](docs/growthbook_experiments_list-results.md) - Get latest results for many experiments
* [`get`](docs/growthbook_experiments_get.md) - Get a single experiment
* [`update`](docs/growthbook_experiments_update.md) - Update a single experiment
* [`delete`](docs/growthbook_experiments_delete.md) - Delete an experiment
* [`get-start-checklist`](docs/growthbook_experiments_get-start-checklist.md) - Get an experiment pre-launch checklist status
* [`results`](docs/growthbook_experiments_results.md) - Get results for an experiment
* [`archive`](docs/growthbook_experiments_archive.md) - Archive an experiment
* [`unarchive`](docs/growthbook_experiments_unarchive.md) - Unarchive an experiment
* [`start`](docs/growthbook_experiments_start.md) - Start/Stage an experiment
* [`complete-start-checklist`](docs/growthbook_experiments_complete-start-checklist.md) - Mark manual pre-launch checklist items complete
* [`stop`](docs/growthbook_experiments_stop.md) - Stop an experiment
* [`set-schedule`](docs/growthbook_experiments_set-schedule.md) - Set an experiment's schedule and shipping automation
* [`modify-temporary-rollout`](docs/growthbook_experiments_modify-temporary-rollout.md) - Modify temporary rollout status for a stopped experiment
* [`create-snapshot`](docs/growthbook_experiments_create-snapshot.md) - Create Experiment Snapshot
* [`upload-variation-screenshot`](docs/growthbook_experiments_upload-variation-screenshot.md) - Upload a variation screenshot
* [`delete-variation-screenshot`](docs/growthbook_experiments_delete-variation-screenshot.md) - Delete a variation screenshot
* [`list-names`](docs/growthbook_experiments_list-names.md) - Get a list of experiments with names and ids
* [`post-comment`](docs/growthbook_experiments_post-comment.md) - Post a comment on an experiment

### [visual-changesets](docs/growthbook_visual-changesets.md)

* [`list`](docs/growthbook_visual-changesets_list.md) - Get all visual changesets
* [`create`](docs/growthbook_visual-changesets_create.md) - Create a visual changeset for an experiment
* [`get`](docs/growthbook_visual-changesets_get.md) - Get a single visual changeset
* [`update`](docs/growthbook_visual-changesets_update.md) - Update a visual changeset
* [`add-visual-change`](docs/growthbook_visual-changesets_add-visual-change.md) - Create a visual change for a visual changeset
* [`update-visual-change`](docs/growthbook_visual-changesets_update-visual-change.md) - Update a visual change for a visual changeset

### [contextual-bandits](docs/growthbook_contextual-bandits.md)

* [`get-current-weights`](docs/growthbook_contextual-bandits_get-current-weights.md) - Get current Contextual Bandit leaf weights and latest event
* [`list-snapshots`](docs/growthbook_contextual-bandits_list-snapshots.md) - List Contextual Bandit snapshots
* [`get-snapshot`](docs/growthbook_contextual-bandits_get-snapshot.md) - Get a single Contextual Bandit snapshot
* [`list-events`](docs/growthbook_contextual-bandits_list-events.md) - List Contextual Bandit weight-update events
* [`get-event`](docs/growthbook_contextual-bandits_get-event.md) - Get a single Contextual Bandit weight-update event
* [`get-results`](docs/growthbook_contextual-bandits_get-results.md) - Get latest Contextual Bandit results
* [`get-status`](docs/growthbook_contextual-bandits_get-status.md) - Get Contextual Bandit run status
* [`list-linked-features`](docs/growthbook_contextual-bandits_list-linked-features.md) - Get features linked to a Contextual Bandit
* [`add-linked-feature`](docs/growthbook_contextual-bandits_add-linked-feature.md) - Link a feature to a Contextual Bandit
* [`update-linked-feature`](docs/growthbook_contextual-bandits_update-linked-feature.md) - Replace a Contextual Bandit's rule on a linked feature
* [`delete-linked-feature`](docs/growthbook_contextual-bandits_delete-linked-feature.md) - Unlink a feature from a Contextual Bandit
* [`get`](docs/growthbook_contextual-bandits_get.md) - Get a single contextualBandit
* [`update`](docs/growthbook_contextual-bandits_update.md) - Update a single contextualBandit
* [`delete`](docs/growthbook_contextual-bandits_delete.md) - Delete a single contextualBandit
* [`create`](docs/growthbook_contextual-bandits_create.md) - Create a single contextualBandit
* [`list`](docs/growthbook_contextual-bandits_list.md) - Get all contextualBandits
* [`start`](docs/growthbook_contextual-bandits_start.md) - Start a Contextual Bandit
* [`stop`](docs/growthbook_contextual-bandits_stop.md) - Stop a Contextual Bandit
* [`refresh`](docs/growthbook_contextual-bandits_refresh.md) - Trigger a Contextual Bandit snapshot refresh
* [`update-variations`](docs/growthbook_contextual-bandits_update-variations.md) - Add or remove Contextual Bandit variations
* [`cancel`](docs/growthbook_contextual-bandits_cancel.md) - Cancel a running Contextual Bandit snapshot refresh
* [`create-visual-changeset`](docs/growthbook_contextual-bandits_create-visual-changeset.md) - Create a visual changeset for a Contextual Bandit
* [`list-visual-changesets`](docs/growthbook_contextual-bandits_list-visual-changesets.md) - List visual changesets for a Contextual Bandit

### [snapshots](docs/growthbook_snapshots.md)

* [`get-experiment`](docs/growthbook_snapshots_get-experiment.md) - Get an experiment snapshot status

### [metrics](docs/growthbook_metrics.md)

* [`list`](docs/growthbook_metrics_list.md) - Get all metrics
* [`create`](docs/growthbook_metrics_create.md) - Create a single metric
* [`get`](docs/growthbook_metrics_get.md) - Get a single metric
* [`update`](docs/growthbook_metrics_update.md) - Update a metric
* [`delete`](docs/growthbook_metrics_delete.md) - Deletes a metric
* [`list-experiments`](docs/growthbook_metrics_list-experiments.md) - Get results for all experiments that use a metric

### [usage-metrics](docs/growthbook_usage-metrics.md)

* [`get`](docs/growthbook_usage-metrics_get.md) - Get metric usage across experiments

### [segments](docs/growthbook_segments.md)

* [`list`](docs/growthbook_segments_list.md) - Get all segments
* [`create`](docs/growthbook_segments_create.md) - Create a single segment
* [`get`](docs/growthbook_segments_get.md) - Get a single segment
* [`update`](docs/growthbook_segments_update.md) - Update a single segment
* [`delete`](docs/growthbook_segments_delete.md) - Deletes a single segment

### [dimensions](docs/growthbook_dimensions.md)

* [`list`](docs/growthbook_dimensions_list.md) - Get all dimensions
* [`create`](docs/growthbook_dimensions_create.md) - Create a single dimension
* [`get`](docs/growthbook_dimensions_get.md) - Get a single dimension
* [`update`](docs/growthbook_dimensions_update.md) - Update a single dimension
* [`delete`](docs/growthbook_dimensions_delete.md) - Deletes a single dimension
* [`get-settings`](docs/growthbook_dimensions_get-settings.md) - Get a Data Source's dimension settings
* [`update-settings`](docs/growthbook_dimensions_update-settings.md) - Change a Data Source's dimension settings
* [`refresh-top-values`](docs/growthbook_dimensions_refresh-top-values.md) - Start Top Values refreshes
* [`get-top-values-refresh`](docs/growthbook_dimensions_get-top-values-refresh.md) - Get a Top Values refresh

### [projects](docs/growthbook_projects.md)

* [`list`](docs/growthbook_projects_list.md) - Get all projects
* [`create`](docs/growthbook_projects_create.md) - Create a single project
* [`get`](docs/growthbook_projects_get.md) - Get a single project
* [`update`](docs/growthbook_projects_update.md) - Edit a single project
* [`delete`](docs/growthbook_projects_delete.md) - Deletes a single project

### [environments](docs/growthbook_environments.md)

* [`list`](docs/growthbook_environments_list.md) - Get the organization's environments
* [`create`](docs/growthbook_environments_create.md) - Create a new environment
* [`update`](docs/growthbook_environments_update.md) - Update an environment
* [`delete`](docs/growthbook_environments_delete.md) - Deletes a single environment

### [attributes](docs/growthbook_attributes.md)

* [`list`](docs/growthbook_attributes_list.md) - Get the organization's attributes
* [`create`](docs/growthbook_attributes_create.md) - Create a new attribute
* [`update`](docs/growthbook_attributes_update.md) - Update an attribute
* [`delete`](docs/growthbook_attributes_delete.md) - Deletes a single attribute

### [SDK-connections](docs/growthbook_SDK-connections.md)

* [`list`](docs/growthbook_SDK-connections_list.md) - Get all sdk connections
* [`create`](docs/growthbook_SDK-connections_create.md) - Create a single sdk connection
* [`get`](docs/growthbook_SDK-connections_get.md) - Get a single sdk connection
* [`update`](docs/growthbook_SDK-connections_update.md) - Update a single sdk connection
* [`delete`](docs/growthbook_SDK-connections_delete.md) - Deletes a single SDK connection
* [`lookup`](docs/growthbook_SDK-connections_lookup.md) - Find a single sdk connection by its key

### [SDK-connection-revisions](docs/growthbook_SDK-connection-revisions.md)

* [`list`](docs/growthbook_SDK-connection-revisions_list.md) - List SDK Connection revisions across the organization
* [`list-for-SDK-connection`](docs/growthbook_SDK-connection-revisions_list-for-SDK-connection.md) - List revisions for an SDK Connection
* [`create`](docs/growthbook_SDK-connection-revisions_create.md) - Create a draft revision
* [`latest`](docs/growthbook_SDK-connection-revisions_latest.md) - Get the most recent active draft revision
* [`get`](docs/growthbook_SDK-connection-revisions_get.md) - Get a single SDK Connection revision
* [`merge-status`](docs/growthbook_SDK-connection-revisions_merge-status.md) - Get merge status for a draft revision
* [`set-settings`](docs/growthbook_SDK-connection-revisions_set-settings.md) - Update SDK Connection settings in a draft revision
* [`archive`](docs/growthbook_SDK-connection-revisions_archive.md) - Stage an archive or restore in a draft revision
* [`add-webhook`](docs/growthbook_SDK-connection-revisions_add-webhook.md) - Add a webhook in a draft revision
* [`update-webhook`](docs/growthbook_SDK-connection-revisions_update-webhook.md) - Update a webhook in a draft revision
* [`delete-webhook`](docs/growthbook_SDK-connection-revisions_delete-webhook.md) - Remove a webhook in a draft revision
* [`request-review`](docs/growthbook_SDK-connection-revisions_request-review.md) - Request review for a draft revision
* [`submit-review`](docs/growthbook_SDK-connection-revisions_submit-review.md) - Submit a review on a draft revision
* [`recall-review`](docs/growthbook_SDK-connection-revisions_recall-review.md) - Recall a review request
* [`undo-review`](docs/growthbook_SDK-connection-revisions_undo-review.md) - Retract your own review verdict
* [`reopen`](docs/growthbook_SDK-connection-revisions_reopen.md) - Reopen a discarded revision
* [`schedule-publish`](docs/growthbook_SDK-connection-revisions_schedule-publish.md) - Schedule (or cancel) a deferred publish
* [`rebase`](docs/growthbook_SDK-connection-revisions_rebase.md) - Rebase a draft revision onto the live SDK Connection
* [`publish`](docs/growthbook_SDK-connection-revisions_publish.md) - Publish a draft revision
* [`discard`](docs/growthbook_SDK-connection-revisions_discard.md) - Discard a draft revision
* [`revert`](docs/growthbook_SDK-connection-revisions_revert.md) - Revert the SDK Connection to a prior revision

### [data-sources](docs/growthbook_data-sources.md)

* [`list`](docs/growthbook_data-sources_list.md) - Get all data sources
* [`create`](docs/growthbook_data-sources_create.md) - Create a data source
* [`get`](docs/growthbook_data-sources_get.md) - Get a single data source
* [`update`](docs/growthbook_data-sources_update.md) - Update a data source
* [`delete`](docs/growthbook_data-sources_delete.md) - Delete a data source
* [`get-information-schema`](docs/growthbook_data-sources_get-information-schema.md) - Get a Data Source's Information Schema
* [`refresh-information-schema`](docs/growthbook_data-sources_refresh-information-schema.md) - Refresh a data source's information schema
* [`search-warehouse-tables`](docs/growthbook_data-sources_search-warehouse-tables.md) - Search warehouse tables
* [`get-warehouse-table-schema`](docs/growthbook_data-sources_get-warehouse-table-schema.md) - Get warehouse table schemas
* [`preview-warehouse-column-values`](docs/growthbook_data-sources_preview-warehouse-column-values.md) - Preview distinct column values
* [`run-sql-query`](docs/growthbook_data-sources_run-sql-query.md) - Execute a read-only SQL query
* [`get-information-schema-table`](docs/growthbook_data-sources_get-information-schema-table.md) - Get a single Information Schema Table by id

### [saved-groups](docs/growthbook_saved-groups.md)

* [`list`](docs/growthbook_saved-groups_list.md) - Get all saved group
* [`create`](docs/growthbook_saved-groups_create.md) - Create a single saved group
* [`get`](docs/growthbook_saved-groups_get.md) - Get a single saved group
* [`update`](docs/growthbook_saved-groups_update.md) - Partially update a single saved group
* [`delete`](docs/growthbook_saved-groups_delete.md) - Deletes a single saved group
* [`archive`](docs/growthbook_saved-groups_archive.md) - Archive a single saved group
* [`unarchive`](docs/growthbook_saved-groups_unarchive.md) - Unarchive a single saved group
* [`get-references`](docs/growthbook_saved-groups_get-references.md) - Get features, experiments, and saved groups that reference this saved group
* [`list-uploads`](docs/growthbook_saved-groups_list-uploads.md) - List the uploads of a remote saved group
* [`create-upload`](docs/growthbook_saved-groups_create-upload.md) - Upload a new version of a remote saved group's IDs
* [`create-upload-url`](docs/growthbook_saved-groups_create-upload-url.md) - Get a signed URL to upload a remote saved group CSV
* [`load-upload`](docs/growthbook_saved-groups_load-upload.md) - Report loading a remote saved group upload into a data store
* [`get-upload`](docs/growthbook_saved-groups_get-upload.md) - Get one upload of a remote saved group
* [`delete-upload`](docs/growthbook_saved-groups_delete-upload.md) - Delete an upload of a remote saved group

### [saved-group-revisions](docs/growthbook_saved-group-revisions.md)

* [`list`](docs/growthbook_saved-group-revisions_list.md) - List saved-group revisions across the organization
* [`list-for-saved-group`](docs/growthbook_saved-group-revisions_list-for-saved-group.md) - List revisions for a saved group
* [`create`](docs/growthbook_saved-group-revisions_create.md) - Create a draft revision
* [`latest`](docs/growthbook_saved-group-revisions_latest.md) - Get the most recent active draft revision
* [`get`](docs/growthbook_saved-group-revisions_get.md) - Get a single saved group revision
* [`set-metadata`](docs/growthbook_saved-group-revisions_set-metadata.md) - Update saved group metadata in a draft revision
* [`set-condition`](docs/growthbook_saved-group-revisions_set-condition.md) - Update the condition of a condition saved group draft revision
* [`set-values`](docs/growthbook_saved-group-revisions_set-values.md) - Replace the values list in a list saved group draft revision
* [`set-upload-version`](docs/growthbook_saved-group-revisions_set-upload-version.md) - Set the upload a remote saved group draft revision uses
* [`archive`](docs/growthbook_saved-group-revisions_archive.md) - Stage an archive/unarchive in a draft revision
* [`add-items`](docs/growthbook_saved-group-revisions_add-items.md) - Append items to a list saved group draft revision
* [`remove-items`](docs/growthbook_saved-group-revisions_remove-items.md) - Remove items from a list saved group draft revision
* [`request-review`](docs/growthbook_saved-group-revisions_request-review.md) - Request review for a draft revision
* [`submit-review`](docs/growthbook_saved-group-revisions_submit-review.md) - Submit a review on a draft revision
* [`recall-review`](docs/growthbook_saved-group-revisions_recall-review.md) - Recall a review request
* [`reopen`](docs/growthbook_saved-group-revisions_reopen.md) - Reopen a discarded revision
* [`schedule-publish`](docs/growthbook_saved-group-revisions_schedule-publish.md) - Schedule (or cancel) a deferred publish
* [`undo-review`](docs/growthbook_saved-group-revisions_undo-review.md) - Retract your own review verdict
* [`merge-status`](docs/growthbook_saved-group-revisions_merge-status.md) - Get merge status for a draft revision
* [`rebase`](docs/growthbook_saved-group-revisions_rebase.md) - Rebase a draft revision onto the current live saved group
* [`publish`](docs/growthbook_saved-group-revisions_publish.md) - Publish a draft revision
* [`discard`](docs/growthbook_saved-group-revisions_discard.md) - Discard a draft revision
* [`revert`](docs/growthbook_saved-group-revisions_revert.md) - Revert the saved group to a prior revision

### [constants](docs/growthbook_constants.md)

* [`list`](docs/growthbook_constants_list.md) - Get all constants
* [`create`](docs/growthbook_constants_create.md) - Create a single constant
* [`get-references`](docs/growthbook_constants_get-references.md) - Get features and constants that reference this constant
* [`get`](docs/growthbook_constants_get.md) - Get a single constant
* [`update`](docs/growthbook_constants_update.md) - Partially update a single constant
* [`delete`](docs/growthbook_constants_delete.md) - Delete a single constant
* [`archive`](docs/growthbook_constants_archive.md) - Archive a single constant
* [`unarchive`](docs/growthbook_constants_unarchive.md) - Unarchive a single constant

### [constant-revisions](docs/growthbook_constant-revisions.md)

* [`list`](docs/growthbook_constant-revisions_list.md) - List constant revisions across the organization
* [`list-for-constant`](docs/growthbook_constant-revisions_list-for-constant.md) - List revisions for a constant
* [`create`](docs/growthbook_constant-revisions_create.md) - Create a draft revision
* [`latest`](docs/growthbook_constant-revisions_latest.md) - Get the most recent active draft revision
* [`get`](docs/growthbook_constant-revisions_get.md) - Get a single constant revision
* [`set-metadata`](docs/growthbook_constant-revisions_set-metadata.md) - Update constant metadata in a draft revision
* [`set-value`](docs/growthbook_constant-revisions_set-value.md) - Update the value of a constant draft revision
* [`archive`](docs/growthbook_constant-revisions_archive.md) - Stage an archive/unarchive in a draft revision
* [`request-review`](docs/growthbook_constant-revisions_request-review.md) - Request review for a draft revision
* [`submit-review`](docs/growthbook_constant-revisions_submit-review.md) - Submit a review on a draft revision
* [`recall-review`](docs/growthbook_constant-revisions_recall-review.md) - Recall a review request
* [`reopen`](docs/growthbook_constant-revisions_reopen.md) - Reopen a discarded revision
* [`schedule-publish`](docs/growthbook_constant-revisions_schedule-publish.md) - Schedule (or cancel) a deferred publish
* [`undo-review`](docs/growthbook_constant-revisions_undo-review.md) - Retract your own review verdict
* [`merge-status`](docs/growthbook_constant-revisions_merge-status.md) - Get merge status for a draft revision
* [`rebase`](docs/growthbook_constant-revisions_rebase.md) - Rebase a draft revision onto the current live constant
* [`publish`](docs/growthbook_constant-revisions_publish.md) - Publish a draft revision
* [`discard`](docs/growthbook_constant-revisions_discard.md) - Discard a draft revision
* [`revert`](docs/growthbook_constant-revisions_revert.md) - Revert the constant to a prior revision

### [configs](docs/growthbook_configs.md)

* [`list`](docs/growthbook_configs_list.md) - Get all configs
* [`create`](docs/growthbook_configs_create.md) - Create a single config
* [`get-references`](docs/growthbook_configs_get-references.md) - Get features and configs that reference this config
* [`get-key-usage`](docs/growthbook_configs_get-key-usage.md) - Get the feature rules and default values implementing each key
* [`get-lineage`](docs/growthbook_configs_get-lineage.md) - Get the full lineage (family tree) for a config
* [`verify-schema`](docs/growthbook_configs_verify-schema.md) - Verify a config's schema against a source (drift check)
* [`get-schema`](docs/growthbook_configs_get-schema.md) - Export a config's schema
* [`get`](docs/growthbook_configs_get.md) - Get a single config
* [`update`](docs/growthbook_configs_update.md) - Partially update a single config
* [`delete`](docs/growthbook_configs_delete.md) - Delete a single config
* [`archive`](docs/growthbook_configs_archive.md) - Archive a single config
* [`unarchive`](docs/growthbook_configs_unarchive.md) - Unarchive a single config
* [`lock`](docs/growthbook_configs_lock.md) - Lock a config at its current published revision
* [`unlock`](docs/growthbook_configs_unlock.md) - Unlock a config

### [config-revisions](docs/growthbook_config-revisions.md)

* [`list`](docs/growthbook_config-revisions_list.md) - List config revisions across the organization
* [`list-for-config`](docs/growthbook_config-revisions_list-for-config.md) - List revisions for a config
* [`create`](docs/growthbook_config-revisions_create.md) - Create a draft revision
* [`latest`](docs/growthbook_config-revisions_latest.md) - Get the most recent active draft revision
* [`get`](docs/growthbook_config-revisions_get.md) - Get a single config revision
* [`set-metadata`](docs/growthbook_config-revisions_set-metadata.md) - Update config metadata in a draft revision
* [`set-value`](docs/growthbook_config-revisions_set-value.md) - Update the value of a config draft revision
* [`set-property`](docs/growthbook_config-revisions_set-property.md) - Set one property of a config draft revision's value
* [`delete-property`](docs/growthbook_config-revisions_delete-property.md) - Remove one property from a config draft revision's value
* [`set-schema`](docs/growthbook_config-revisions_set-schema.md) - Update or import the schema of a config draft revision
* [`set-projection`](docs/growthbook_config-revisions_set-projection.md) - Set (or update) a config's per-source render projection on a draft
* [`delete-projection`](docs/growthbook_config-revisions_delete-projection.md) - Remove a config's per-source render projection on a draft
* [`archive`](docs/growthbook_config-revisions_archive.md) - Stage an archive/unarchive in a draft revision
* [`request-review`](docs/growthbook_config-revisions_request-review.md) - Request review for a draft revision
* [`submit-review`](docs/growthbook_config-revisions_submit-review.md) - Submit a review on a draft revision
* [`undo-review`](docs/growthbook_config-revisions_undo-review.md) - Retract your own review verdict
* [`recall-review`](docs/growthbook_config-revisions_recall-review.md) - Recall a review request
* [`reopen`](docs/growthbook_config-revisions_reopen.md) - Reopen a discarded revision
* [`schedule-publish`](docs/growthbook_config-revisions_schedule-publish.md) - Schedule (or cancel) a deferred publish
* [`merge-status`](docs/growthbook_config-revisions_merge-status.md) - Get merge status for a draft revision
* [`rebase`](docs/growthbook_config-revisions_rebase.md) - Rebase a draft revision onto the current live config
* [`publish`](docs/growthbook_config-revisions_publish.md) - Publish a draft revision
* [`discard`](docs/growthbook_config-revisions_discard.md) - Discard a draft revision
* [`revert`](docs/growthbook_config-revisions_revert.md) - Revert the config to a prior revision

### [releases](docs/growthbook_releases.md)

* [`publish-revisions`](docs/growthbook_releases_publish-revisions.md) - Atomically publish revisions across multiple entities

### [custom-hooks](docs/growthbook_custom-hooks.md)

* [`list`](docs/growthbook_custom-hooks_list.md) - Get all custom hooks
* [`create`](docs/growthbook_custom-hooks_create.md) - Create a single custom hook
* [`test`](docs/growthbook_custom-hooks_test.md) - Dry-run hook code in the sandbox
* [`get`](docs/growthbook_custom-hooks_get.md) - Get a single custom hook
* [`update`](docs/growthbook_custom-hooks_update.md) - Partially update a single custom hook
* [`delete`](docs/growthbook_custom-hooks_delete.md) - Delete a single custom hook
* [`list-history`](docs/growthbook_custom-hooks_list-history.md) - List a custom hook's version history
* [`revert`](docs/growthbook_custom-hooks_revert.md) - Revert a custom hook to a previous version

### [organizations](docs/growthbook_organizations.md)

* [`list`](docs/growthbook_organizations_list.md) - Get all organizations (requires a super admin token on a multi-org Enterprise Plan)
* [`create`](docs/growthbook_organizations_create.md) - Create a single organization (requires a super admin token on a multi-org Enterprise Plan)
* [`update`](docs/growthbook_organizations_update.md) - Edit a single organization (requires a super admin token on a multi-org Enterprise Plan)

### [fact-tables](docs/growthbook_fact-tables.md)

* [`list`](docs/growthbook_fact-tables_list.md) - Get all fact tables
* [`create`](docs/growthbook_fact-tables_create.md) - Create a single fact table
* [`get`](docs/growthbook_fact-tables_get.md) - Get a single fact table
* [`update`](docs/growthbook_fact-tables_update.md) - Update a single fact table
* [`delete`](docs/growthbook_fact-tables_delete.md) - Deletes a single fact table
* [`list-filters`](docs/growthbook_fact-tables_list-filters.md) - Get all filters for a fact table
* [`create-filter`](docs/growthbook_fact-tables_create-filter.md) - Create a single fact table filter
* [`get-filter`](docs/growthbook_fact-tables_get-filter.md) - Get a single fact filter
* [`update-filter`](docs/growthbook_fact-tables_update-filter.md) - Update a single fact table filter
* [`delete-filter`](docs/growthbook_fact-tables_delete-filter.md) - Deletes a single fact table filter
* [`create-virtual-column`](docs/growthbook_fact-tables_create-virtual-column.md) - Create a virtual (computed) column on a fact table
* [`update-virtual-column`](docs/growthbook_fact-tables_update-virtual-column.md) - Update a virtual (computed) column on a fact table
* [`delete-virtual-column`](docs/growthbook_fact-tables_delete-virtual-column.md) - Delete a virtual (computed) column from a fact table
* [`get-aggregated`](docs/growthbook_fact-tables_get-aggregated.md) - Get the materialization status of a fact table's shared daily aggregated tables
* [`refresh-aggregated`](docs/growthbook_fact-tables_refresh-aggregated.md) - Force a refresh or full restate of a fact table's shared daily aggregated tables
* [`list-aggregated-table-runs`](docs/growthbook_fact-tables_list-aggregated-table-runs.md) - List aggregated table runs
* [`get-aggregated-table-run`](docs/growthbook_fact-tables_get-aggregated-table-run.md) - Get a single aggregated table run
* [`bulk-import`](docs/growthbook_fact-tables_bulk-import.md) - Bulk import fact tables, filters, and metrics

### [fact-metrics](docs/growthbook_fact-metrics.md)

* [`list`](docs/growthbook_fact-metrics_list.md) - Get all fact metrics
* [`create`](docs/growthbook_fact-metrics_create.md) - Create a single fact metric
* [`get`](docs/growthbook_fact-metrics_get.md) - Get a single fact metric
* [`update`](docs/growthbook_fact-metrics_update.md) - Update a single fact metric
* [`delete`](docs/growthbook_fact-metrics_delete.md) - Deletes a single fact metric
* [`create-analysis`](docs/growthbook_fact-metrics_create-analysis.md) - Create a fact metric analysis

### [code-references](docs/growthbook_code-references.md)

* [`submit`](docs/growthbook_code-references_submit.md) - Submit list of code references
* [`list`](docs/growthbook_code-references_list.md) - Get list of all code references for the current organization
* [`get-for-feature`](docs/growthbook_code-references_get-for-feature.md) - Get list of code references for a single feature id

### [members](docs/growthbook_members.md)

* [`list`](docs/growthbook_members_list.md) - Get all organization members
* [`update-role`](docs/growthbook_members_update-role.md) - Update a member's role
* [`delete`](docs/growthbook_members_delete.md) - Removes a single user from an organization

### [queries](docs/growthbook_queries.md)

* [`get-query`](docs/growthbook_queries_get-query.md) - Get a single query
* [`list-data-source`](docs/growthbook_queries_list-data-source.md) - Get a data source's 50 most recent queries
* [`cancel`](docs/growthbook_queries_cancel.md) - Cancel a running query

### [settings](docs/growthbook_settings.md)

* [`get`](docs/growthbook_settings_get.md) - Get organization settings
* [`set-approvals`](docs/growthbook_settings_set-approvals.md) - Update approval settings

### [meta](docs/growthbook_meta.md)

* [`get-version`](docs/growthbook_meta_get-version.md) - Get the GrowthBook server version and build info
* [`search-docs`](docs/growthbook_meta_search-docs.md) - Search the GrowthBook docs and REST API reference
* [`get-docs-page`](docs/growthbook_meta_get-docs-page.md) - Read a GrowthBook docs page or REST API operation
* [`list-confirmations`](docs/growthbook_meta_list-confirmations.md) - List confirmations
* [`get-confirmation`](docs/growthbook_meta_get-confirmation.md) - Get a confirmation

### [information-schema-tables](docs/growthbook_information-schema-tables.md)

* [`refresh`](docs/growthbook_information-schema-tables_refresh.md) - Refresh one table's columns

### [ramp-schedules](docs/growthbook_ramp-schedules.md)

* [`list`](docs/growthbook_ramp-schedules_list.md) - Get all rampSchedules
* [`create`](docs/growthbook_ramp-schedules_create.md) - Create a ramp schedule
* [`start`](docs/growthbook_ramp-schedules_start.md) - Start a ramp schedule
* [`pause`](docs/growthbook_ramp-schedules_pause.md) - Pause a ramp schedule
* [`resume`](docs/growthbook_ramp-schedules_resume.md) - Resume a paused ramp schedule
* [`retry`](docs/growthbook_ramp-schedules_retry.md) - Retry a ramp schedule's failed step
* [`rollback`](docs/growthbook_ramp-schedules_rollback.md) - Roll back a ramp schedule
* [`restart`](docs/growthbook_ramp-schedules_restart.md) - Restart a terminal ramp schedule
* [`jump`](docs/growthbook_ramp-schedules_jump.md) - Jump to a specific step
* [`complete`](docs/growthbook_ramp-schedules_complete.md) - Complete a ramp schedule immediately
* [`approve-step`](docs/growthbook_ramp-schedules_approve-step.md) - Approve the pending approval gate
* [`add-target`](docs/growthbook_ramp-schedules_add-target.md) - Add a target rule to a ramp schedule
* [`eject-target`](docs/growthbook_ramp-schedules_eject-target.md) - Remove a target rule from a ramp schedule
* [`api-advance`](docs/growthbook_ramp-schedules_api-advance.md) - Advance to the next step, overriding any holds
* [`get-status`](docs/growthbook_ramp-schedules_get-status.md) - Get ramp schedule status summary
* [`set-monitoring-mode`](docs/growthbook_ramp-schedules_set-monitoring-mode.md) - Set ramp monitoring mode
* [`set-auto-update`](docs/growthbook_ramp-schedules_set-auto-update.md) - Toggle automatic monitoring updates
* [`update-monitoring`](docs/growthbook_ramp-schedules_update-monitoring.md) - Update ramp monitoring configuration
* [`update-lockdown`](docs/growthbook_ramp-schedules_update-lockdown.md) - Update ramp lockdown configuration
* [`update-steps`](docs/growthbook_ramp-schedules_update-steps.md) - Update ramp schedule steps
* [`refresh-monitoring`](docs/growthbook_ramp-schedules_refresh-monitoring.md) - Trigger a manual monitoring update
* [`rollback-matching`](docs/growthbook_ramp-schedules_rollback-matching.md) - Roll back matching ramp schedules
* [`pause-matching`](docs/growthbook_ramp-schedules_pause-matching.md) - Pause matching ramp schedules
* [`get`](docs/growthbook_ramp-schedules_get.md) - Get a single rampSchedule
* [`delete`](docs/growthbook_ramp-schedules_delete.md) - Delete a single rampSchedule
* [`update`](docs/growthbook_ramp-schedules_update.md) - Update a single rampSchedule

### [reports](docs/growthbook_reports.md)

* [`list`](docs/growthbook_reports_list.md) - Get all reports
* [`create`](docs/growthbook_reports_create.md) - Create a new report
* [`get`](docs/growthbook_reports_get.md) - Get a single report
* [`refresh`](docs/growthbook_reports_refresh.md) - Refresh a report by re-running its analysis
* [`set-metadata`](docs/growthbook_reports_set-metadata.md) - Update report metadata (title, description, visibility)
* [`set-settings`](docs/growthbook_reports_set-settings.md) - Update report analysis settings

### [namespaces](docs/growthbook_namespaces.md)

* [`list`](docs/growthbook_namespaces_list.md) - Get all namespaces
* [`create`](docs/growthbook_namespaces_create.md) - Create a namespace
* [`get`](docs/growthbook_namespaces_get.md) - Get a single namespace
* [`update`](docs/growthbook_namespaces_update.md) - Update a namespace
* [`delete`](docs/growthbook_namespaces_delete.md) - Delete a namespace
* [`get-memberships`](docs/growthbook_namespaces_get-memberships.md) - Get namespace membership
* [`rotate-seed`](docs/growthbook_namespaces_rotate-seed.md) - Rotate namespace seed

### [event-webhooks](docs/growthbook_event-webhooks.md)

* [`list`](docs/growthbook_event-webhooks_list.md) - Get all event webhooks
* [`create`](docs/growthbook_event-webhooks_create.md) - Create an event webhook
* [`get`](docs/growthbook_event-webhooks_get.md) - Get a single event webhook
* [`update`](docs/growthbook_event-webhooks_update.md) - Update an event webhook
* [`delete`](docs/growthbook_event-webhooks_delete.md) - Delete an event webhook
* [`list-logs`](docs/growthbook_event-webhooks_list-logs.md) - Get the 50 most recent deliveries for an event webhook
* [`test`](docs/growthbook_event-webhooks_test.md) - Send a test event to an event webhook

### [audits](docs/growthbook_audits.md)

* [`list`](docs/growthbook_audits_list.md) - Get audit history for an entity or entity type
* [`list-events`](docs/growthbook_audits_list-events.md) - Get the organization's event log
* [`get-event`](docs/growthbook_audits_get-event.md) - Get a single event

### [dashboards](docs/growthbook_dashboards.md)

* [`get`](docs/growthbook_dashboards_get.md) - Get a single dashboard
* [`delete`](docs/growthbook_dashboards_delete.md) - Delete a single dashboard
* [`update`](docs/growthbook_dashboards_update.md) - Update a single dashboard
* [`~~create-v1~~`](docs/growthbook_dashboards_create-v1.md) - Create a single dashboard :warning: **Deprecated**
* [`list`](docs/growthbook_dashboards_list.md) - Get all dashboards
* [`create`](docs/growthbook_dashboards_create.md) - Create a single dashboard
* [`get-draft`](docs/growthbook_dashboards_get-draft.md) - Get a dashboard's draft, or the content a new draft would start from
* [`update-draft`](docs/growthbook_dashboards_update-draft.md) - Change a draft's title or dashboard-wide controls
* [`add-draft-block`](docs/growthbook_dashboards_add-draft-block.md) - Add one block to a dashboard's draft
* [`replace-draft-block`](docs/growthbook_dashboards_replace-draft-block.md) - Replace one block in a dashboard's draft
* [`remove-draft-block`](docs/growthbook_dashboards_remove-draft-block.md) - Remove one block from a dashboard's draft
* [`publish-draft`](docs/growthbook_dashboards_publish-draft.md) - Publish a dashboard's draft as its next version
* [`list-for-experiment`](docs/growthbook_dashboards_list-for-experiment.md) - Get all dashboards for an experiment

### [contextual-bandit-queries](docs/growthbook_contextual-bandit-queries.md)

* [`get`](docs/growthbook_contextual-bandit-queries_get.md) - Get a single contextualBanditQuery
* [`delete`](docs/growthbook_contextual-bandit-queries_delete.md) - Delete a single contextualBanditQuery
* [`update`](docs/growthbook_contextual-bandit-queries_update.md) - Update a single contextualBanditQuery
* [`create`](docs/growthbook_contextual-bandit-queries_create.md) - Create a single contextualBanditQuery
* [`list`](docs/growthbook_contextual-bandit-queries_list.md) - Get all contextualBanditQueries

### [interleaving-exposure-queries](docs/growthbook_interleaving-exposure-queries.md)

* [`get`](docs/growthbook_interleaving-exposure-queries_get.md) - Get a single interleavingExposureQuery
* [`delete`](docs/growthbook_interleaving-exposure-queries_delete.md) - Delete a single interleavingExposureQuery
* [`update`](docs/growthbook_interleaving-exposure-queries_update.md) - Update a single interleavingExposureQuery
* [`create`](docs/growthbook_interleaving-exposure-queries_create.md) - Create a single interleavingExposureQuery
* [`list`](docs/growthbook_interleaving-exposure-queries_list.md) - Get all interleavingExposureQueries

### [interleavings](docs/growthbook_interleavings.md)

* [`get`](docs/growthbook_interleavings_get.md) - Get a single interleaving
* [`update`](docs/growthbook_interleavings_update.md) - Update a single interleaving
* [`delete`](docs/growthbook_interleavings_delete.md) - Delete a single interleaving
* [`create`](docs/growthbook_interleavings_create.md) - Create a single interleaving
* [`list`](docs/growthbook_interleavings_list.md) - Get all interleavings
* [`start`](docs/growthbook_interleavings_start.md) - Start an interleaving experiment
* [`stop`](docs/growthbook_interleavings_stop.md) - Stop an interleaving experiment
* [`refresh`](docs/growthbook_interleavings_refresh.md) - Refresh interleaving experiment results
* [`get-results`](docs/growthbook_interleavings_get-results.md) - Get the latest interleaving experiment results
* [`get-status`](docs/growthbook_interleavings_get-status.md) - Get interleaving experiment run status
* [`list-snapshots`](docs/growthbook_interleavings_list-snapshots.md) - List interleaving experiment results snapshots
* [`get-snapshot`](docs/growthbook_interleavings_get-snapshot.md) - Get an interleaving experiment results snapshot

### [custom-fields](docs/growthbook_custom-fields.md)

* [`create`](docs/growthbook_custom-fields_create.md) - Create a single customField
* [`list`](docs/growthbook_custom-fields_list.md) - Get all custom fields
* [`delete`](docs/growthbook_custom-fields_delete.md) - Delete a single customField
* [`get`](docs/growthbook_custom-fields_get.md) - Get a single customField
* [`update`](docs/growthbook_custom-fields_update.md) - Update a single customField

### [metric-groups](docs/growthbook_metric-groups.md)

* [`get`](docs/growthbook_metric-groups_get.md) - Get a single metricGroup
* [`delete`](docs/growthbook_metric-groups_delete.md) - Delete a single metricGroup
* [`update`](docs/growthbook_metric-groups_update.md) - Update a single metricGroup
* [`create`](docs/growthbook_metric-groups_create.md) - Create a single metricGroup
* [`list`](docs/growthbook_metric-groups_list.md) - Get all metricGroups

### [teams](docs/growthbook_teams.md)

* [`get`](docs/growthbook_teams_get.md) - Get a single team
* [`update`](docs/growthbook_teams_update.md) - Update a single team
* [`delete`](docs/growthbook_teams_delete.md) - Delete a single team
* [`create`](docs/growthbook_teams_create.md) - Create a single team
* [`list`](docs/growthbook_teams_list.md) - Get all teams
* [`add-members`](docs/growthbook_teams_add-members.md) - Add members to team
* [`remove-members`](docs/growthbook_teams_remove-members.md) - Remove members from team

### [experiment-templates](docs/growthbook_experiment-templates.md)

* [`get`](docs/growthbook_experiment-templates_get.md) - Get a single experimentTemplate
* [`delete`](docs/growthbook_experiment-templates_delete.md) - Delete a single experimentTemplate
* [`update`](docs/growthbook_experiment-templates_update.md) - Update a single experimentTemplate
* [`create`](docs/growthbook_experiment-templates_create.md) - Create a single experimentTemplate
* [`list`](docs/growthbook_experiment-templates_list.md) - Get all experimentTemplates
* [`bulk-import`](docs/growthbook_experiment-templates_bulk-import.md) - Bulk create or update experiment templates

### [analytics-explorations](docs/growthbook_analytics-explorations.md)

* [`run-metric`](docs/growthbook_analytics-explorations_run-metric.md) - Create a Metric based visualization
* [`run-fact-table`](docs/growthbook_analytics-explorations_run-fact-table.md) - Run a Fact Table based visualization
* [`run-data-source`](docs/growthbook_analytics-explorations_run-data-source.md) - Create a Data Source based visualization
* [`run-sql`](docs/growthbook_analytics-explorations_run-sql.md) - Create a SQL based visualization
* [`run-funnel`](docs/growthbook_analytics-explorations_run-funnel.md) - Run a Funnel based visualization
* [`run-journey`](docs/growthbook_analytics-explorations_run-journey.md) - Run a User Journey based visualization
* [`search`](docs/growthbook_analytics-explorations_search.md) - Search Product Analytics resources
* [`get-columns`](docs/growthbook_analytics-explorations_get-columns.md) - List columns available to a Product Analytics exploration
* [`get-column-values`](docs/growthbook_analytics-explorations_get-column-values.md) - Fetch values for Product Analytics string columns
* [`get`](docs/growthbook_analytics-explorations_get.md) - Get a Product Analytics exploration

### [ramp-schedule-templates](docs/growthbook_ramp-schedule-templates.md)

* [`get`](docs/growthbook_ramp-schedule-templates_get.md) - Get a single rampScheduleTemplate
* [`delete`](docs/growthbook_ramp-schedule-templates_delete.md) - Delete a single rampScheduleTemplate
* [`update`](docs/growthbook_ramp-schedule-templates_update.md) - Update a single rampScheduleTemplate
* [`create`](docs/growthbook_ramp-schedule-templates_create.md) - Create a single rampScheduleTemplate
* [`list`](docs/growthbook_ramp-schedule-templates_list.md) - Get all rampScheduleTemplates

### [learnings](docs/growthbook_learnings.md)

* [`get`](docs/growthbook_learnings_get.md) - Get a single learning
* [`delete`](docs/growthbook_learnings_delete.md) - Delete a single learning
* [`update`](docs/growthbook_learnings_update.md) - Update a single learning
* [`create`](docs/growthbook_learnings_create.md) - Create a single learning
* [`list`](docs/growthbook_learnings_list.md) - Get all learnings
* [`search`](docs/growthbook_learnings_search.md) - Search saved Learnings by meaning rather than keyword

### [holdouts](docs/growthbook_holdouts.md)

* [`get`](docs/growthbook_holdouts_get.md) - Get a single holdout
* [`update`](docs/growthbook_holdouts_update.md) - Update a single holdout
* [`create`](docs/growthbook_holdouts_create.md) - Create a single holdout
* [`list`](docs/growthbook_holdouts_list.md) - Get all holdouts
* [`start`](docs/growthbook_holdouts_start.md) - Start the Holdout's Active Period
* [`start-analysis`](docs/growthbook_holdouts_start-analysis.md) - Start the Holdout's Analysis Period
* [`stop`](docs/growthbook_holdouts_stop.md) - Stop a Holdout

### [auto-runs](docs/growthbook_auto-runs.md)

* [`create`](docs/growthbook_auto-runs_create.md) - Create a single autoRun
* [`list`](docs/growthbook_auto-runs_list.md) - Get all autoRuns
* [`get`](docs/growthbook_auto-runs_get.md) - Get a single autoRun
* [`update`](docs/growthbook_auto-runs_update.md) - Update a single autoRun
* [`append-artifact`](docs/growthbook_auto-runs_append-artifact.md) - Record something an auto run created

### [populations](docs/growthbook_populations.md)

* [`list`](docs/growthbook_populations_list.md) - Get all populations
* [`create`](docs/growthbook_populations_create.md) - Create a single population
* [`get`](docs/growthbook_populations_get.md) - Get a single population
* [`update`](docs/growthbook_populations_update.md) - Update a single population
* [`delete`](docs/growthbook_populations_delete.md) - Delete a single population

### [webhook-secrets](docs/growthbook_webhook-secrets.md)

* [`get`](docs/growthbook_webhook-secrets_get.md) - Get a single webhookSecret
* [`delete`](docs/growthbook_webhook-secrets_delete.md) - Delete a single webhookSecret
* [`list`](docs/growthbook_webhook-secrets_list.md) - Get all webhookSecrets

### [SDK-webhooks](docs/growthbook_SDK-webhooks.md)

* [`list`](docs/growthbook_SDK-webhooks_list.md) - Get the webhooks for an SDK Connection
* [`create`](docs/growthbook_SDK-webhooks_create.md) - Add a webhook to an SDK Connection
* [`update`](docs/growthbook_SDK-webhooks_update.md) - Update an SDK webhook
* [`delete`](docs/growthbook_SDK-webhooks_delete.md) - Delete an SDK webhook
* [`test`](docs/growthbook_SDK-webhooks_test.md) - Fire an SDK webhook now

</details>
<!-- End Available Commands [operations] -->

<!-- Start Request Body Input [stdinpiping] -->
## Request Body Input

Operations that accept a request body support three input methods, with a clear priority chain:

### Individual flags (highest priority)

```bash
growthbook <command> --name "Jane" --age 30
```

### `--body` flag

Provide the entire request body as a JSON string:

```bash
growthbook <command> --body '{"name": "John", "age": 30}'
```

Individual flags override `--body` values:

```bash
# Result: {name: "Jane", age: 30}
growthbook <command> --body '{"name": "John", "age": 30}' --name "Jane"
```

### Stdin piping (lowest priority)

Pipe JSON into any command that accepts a request body:

```bash
echo '{"name": "John", "age": 30}' | growthbook <command>
```

Individual flags override stdin values:

```bash
# Result: {name: "Jane", age: 30}
echo '{"name": "John", "age": 30}' | growthbook <command> --name "Jane"
```

This is useful for chaining commands, reading from files, or scripting:

```bash
# Read body from a file
growthbook <command> < request.json

# Pipe from another command
curl -s https://example.com/data.json | growthbook <command>
```

### Priority

When multiple input methods are used, the priority is:

| Priority | Source | Description |
|----------|--------|-------------|
| 1 (highest) | Individual flags | `--name "Jane"` always wins |
| 2 | `--body` flag | Whole-body JSON via flag |
| 3 (lowest) | Stdin | Piped JSON input |
<!-- End Request Body Input [stdinpiping] -->

<!-- Start Server Selection [server] -->
## Server Selection

### Select Server by Index

Use `--server <index>` to select a server by its zero-based index (default: `0`):

| #   | Server                          | Variables | Description            |
| --- | ------------------------------- | --------- | ---------------------- |
| 0   | `https://api.growthbook.io/api` |           | GrowthBook Cloud       |
| 1   | `https://{domain}/api`          | `domain`  | Self-hosted GrowthBook |

```bash
growthbook --server <index> <command> [arguments]
```

### Server Variables

Some server URLs contain template variables (e.g., `https://{hostname}:{port}/v1`). Set these via dedicated flags:

| Variable | Flag               | Default            | Description                                 |
| -------- | ------------------ | ------------------ | ------------------------------------------- |
| `domain` | `--domain <value>` | `"localhost:3100"` | Your self-hosted GrowthBook host (and port) |

```bash
growthbook --domain value <command> [arguments]
```

Server variable flags are combined with the selected server URL to produce the final endpoint.
### Override Server URL

Use `--server-url` to override the server URL entirely, bypassing any named or indexed server selection:

```bash
growthbook --server-url https://custom-api.example.com <command> [arguments]
```

**Precedence**: `--server-url` > `--server` > default
<!-- End Server Selection [server] -->

<!-- Start Output Formats [output-formats] -->
## Output Formats

Every command supports a `--output-format` flag that controls how the response is rendered to stdout.

### Available formats

| Format | Flag | Description |
|--------|------|-------------|
| Pretty | `--output-format pretty` (default) | Aligned key-value pairs with color, nested indentation. Human-readable at a glance. |
| JSON | `--output-format json` | JSON output. Passthrough when the response is already JSON (preserves original field order and numeric precision). Falls back to typed marshaling otherwise. |
| YAML | `--output-format yaml` | YAML output via standard marshaling. |
| Table | `--output-format table` | Tabular output for array responses. |
| TOON | `--output-format toon` | [Token-Oriented Object Notation](https://github.com/toon-format/spec) — a compact, line-oriented format that typically uses 30–60% fewer tokens than JSON. Well-suited for piping responses into LLM prompts. |

```bash
# Default pretty output
growthbook <command>

# Machine-readable JSON
growthbook <command> --output-format json

# TOON for LLM-friendly compact output
growthbook <command> --output-format toon

# Pipe JSON to jq without using --output-format
growthbook <command> --output-format json | jq '.fieldName'
```

### jq filtering

Use `--jq` to filter or transform the response inline using a [jq](https://jqlang.org) expression. This always outputs JSON and overrides `--output-format`:

```bash
# Extract a single field
growthbook <command> --jq '.name'

# Filter an array
growthbook <command> --jq '.items[] | select(.active == true)'
```

### Color control

Use `--color` to control terminal colors:

| Value | Behavior |
|-------|----------|
| `auto` (default) | Color when stdout is a TTY, plain text otherwise |
| `always` | Always colorize |
| `never` | Never colorize |

The `NO_COLOR` and `FORCE_COLOR` environment variables are also respected.

### Streaming and pagination

When using `--all` (pagination) or streaming operations, output is written incrementally as items arrive:

| Format | Streaming behavior |
|--------|-------------------|
| `json` | One compact JSON object per line ([NDJSON](https://github.com/ndjson/ndjson-spec)) |
| `yaml` | YAML documents separated by `---` |
| `toon` | One TOON-encoded object per block, separated by blank lines |
| `pretty` (default) | Pretty-printed items separated by blank lines |
<!-- End Output Formats [output-formats] -->

<!-- Start Pagination [pagination] -->
## Pagination

Some operations in this CLI support automatic pagination. These operations accept `--all` to automatically fetch all pages and stream results incrementally.

### Basic usage

```bash
# Fetch a single page (default behavior)
growthbook <command> --page 1

# Automatically fetch all pages
growthbook <command> --all
```

### Limiting pages

Use `--max-pages` to cap the number of pages fetched:

```bash
# Fetch at most 5 pages
growthbook <command> --all --max-pages 5
```

### Output formats

When using `--all`, results are streamed as each page is fetched:

| Format | Behavior |
|--------|----------|
| `--output-format json` | One JSON object per line ([NDJSON](https://github.com/ndjson/ndjson-spec)) |
| `--output-format yaml` | YAML documents separated by `---` |
| `--output-format toon` | One TOON-encoded block per item, separated by blank lines |
| Default (pretty) | Pretty-printed items separated by blank lines |

```bash
# Stream all results as NDJSON
growthbook <command> --all --output-format json

# Pipe to jq for further processing
growthbook <command> --all --output-format json | jq '.fieldName'

# Use the built-in --jq flag
growthbook <command> --all --jq '.fieldName'
```

### How it works

Under the hood, `--all` calls the operation once, then follows the underlying `Next()` pagination closure to fetch subsequent pages. Results are written to stdout as they arrive rather than buffered in memory, so this works well even with large result sets.

Without `--all`, paginated operations behave like any other command — pass cursor, page, offset, or limit flags manually and get a single page of results.
<!-- End Pagination [pagination] -->

<!-- Start Error Handling [errors] -->
## Error Handling

The CLI uses standard exit codes to indicate success or failure:

| Exit Code | Meaning |
|-----------|---------|
| `0` | Success |
| `1` | Error (API error, invalid input, etc.) |

On success, the response data is printed to **stdout** as JSON. On failure, error details are printed to **stderr**.

```bash
# Capture output and handle errors
growthbook ... > output.json 2> error.log
if [ $? -ne 0 ]; then
  echo "Error occurred, see error.log"
fi
```
<!-- End Error Handling [errors] -->

### Confirmation holds

GrowthBook can hold a write until a person confirms it, which is how it puts a human in the
loop for AI agents. A held command prints the `confirmation` object on stdout, a notice with the
approval link on stderr, and exits with code **`3`**: the action has not happened yet.

Once the person has acted, check the outcome with
`growthbook meta get-confirmation --id <id> [--wait <seconds>]`. It exits `0` when the action
completed, `3` while it is still pending or running, and `1` when it was rejected, expired, or
failed.

<!-- Start Diagnostics [diagnostics] -->
## Diagnostics

The CLI includes two diagnostic flags available on all commands:

### Dry Run

Preview what would be sent without making any network calls:

```bash
growthbook <command> --dry-run
```

Output goes to stderr and includes:
- HTTP method and URL
- Request headers (sensitive values redacted)
- Request body preview (sensitive fields redacted)

The command exits successfully without contacting the API. This is useful for verifying request construction before executing.

### Debug

Log request and response diagnostics while running normally:

```bash
growthbook <command> --debug
```

Debug output goes to stderr and includes:
- Request method, URL, headers, and body preview
- Response status, headers, and body preview
- Transport errors (if any)

The command still executes normally and produces its regular output on stdout.

### Flag Precedence

If both `--dry-run` and `--debug` are set, `--dry-run` takes precedence and no network calls are made.

### Security

Sensitive information is automatically redacted in diagnostic output:
- **Headers**: `Authorization`, `Cookie`, `Set-Cookie`, `X-API-Key`, and other security headers show `[REDACTED]`
- **Body**: JSON fields named `password`, `secret`, `token`, `api_key`, `client_secret`, etc. show `[REDACTED]`

Diagnostic output should still be treated as potentially sensitive operational data.
<!-- End Diagnostics [diagnostics] -->

<!-- Placeholder for Future Speakeasy SDK Sections -->

# Development

## Maturity

This CLI follows semantic versioning and a stable command-versioning convention — see **Versioning and stability** at the top of this README. We recommend pinning to a version you have tested.

## Contributions

While we value open-source contributions to this CLI, this library is generated programmatically. Any manual changes added to internal files will be overwritten on the next generation. 
We look forward to hearing your feedback. Feel free to open a PR or an issue with a proof of concept and we'll do our best to include it in a future release. 

### CLI Created by [Speakeasy](https://www.speakeasy.com/?utm_source=github-com/growthbook/cli&utm_campaign=cli)
