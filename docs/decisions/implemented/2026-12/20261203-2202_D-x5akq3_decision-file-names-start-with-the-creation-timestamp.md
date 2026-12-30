---
id: D-x5akq3
type: decision
title: Decision file names start with the creation timestamp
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
aliases: D0005
---
## Context

Random ids do not sort; humans browsing the decision folders need a chronological order.

## Decision

A decision file is named `<YYYYMMDD-HHMM>_<id>_<slug>.md`, built by the engine from the `created` header field (ISO timestamp with offset, e.g. `created: 2026-11-15T22:31+01:00`). The time zone comes from `timezone` in the configuration, defaulting to the system local zone.

## Rejected alternatives

- Id-only file names: no chronological browsing without a tool.
- UTC only: day and month folders would not match the team's calendar.
