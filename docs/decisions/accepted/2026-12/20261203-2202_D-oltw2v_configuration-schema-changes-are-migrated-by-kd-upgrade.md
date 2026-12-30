---
id: D-oltw2v
type: decision
title: Configuration schema changes are migrated by kd upgrade
author: Kahojin
created: 2026-12-03T22:02+01:00
status: accepted
status_at: 2026-12-19T00:00+01:00
priority: medium
targets:
plan: go-cli
supersedes:
superseded_by:
implemented_at:
approved_by: migrated
approved_at: 2026-12-19T00:00+01:00
audited:
aliases: D0025
---
## Context

0.3 upgrade only reports missing or unknown configuration keys.

## Decision

The configuration carries `schema_version`; the binary embeds an idempotent chain of migrations applied by `kd upgrade`, with `--dry-run`.

## Rejected alternatives

- Manual edits guided by a report (0.3): error-prone across many projects.
