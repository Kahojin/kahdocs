---
id: D-avaow6
type: decision
title: Drift is measured from the last history entry, not the last commit
author: Kahojin
created: 2026-12-03T22:02+01:00
status: implemented
status_at: 2026-12-19T23:00+01:00
priority: high
targets:
plan: go-cli
supersedes:
superseded_by:
implemented_at: 2026-12-19T23:00+01:00
approved_by: migrated
approved_at: 2026-12-19T00:00+01:00
audited:
aliases: D0010
---
## Context

In 0.3 any commit touching the spec, a typo fix included, clears the drift signal on unrelated code.

## Decision

A spec's sync point is its newest history entry, either a link change or a `verified` line. Covered files committed after it flag the spec. Prose-only edits no longer clear drift.

## Rejected alternatives

- Last commit of the spec (0.3): cleared by any edit.
- A separate `verified` header field: duplicates what the history already records.
