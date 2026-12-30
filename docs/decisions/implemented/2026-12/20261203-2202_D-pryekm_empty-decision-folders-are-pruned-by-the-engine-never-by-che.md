---
id: D-pryekm
type: decision
title: Empty decision folders are pruned by the engine, never by check
author: Kahojin
created: 2026-12-03T22:02+01:00
status: implemented
status_at: 2026-12-19T23:00+01:00
priority: medium
targets:
plan: go-cli
supersedes:
superseded_by:
implemented_at: 2026-12-19T23:00+01:00
approved_by: migrated
approved_at: 2026-12-19T00:00+01:00
audited:
aliases: D0008
---
## Context

Status folders empty out when decisions move (e.g. the last open decision of a month becomes proposed). Git does not track empty folders, but they stay in working trees.

## Decision

Transition commands remove the source folder when it becomes empty. `kd clean --empty` removes the ones left by manual moves. `check` stays read-only: it only warns about empty folders.

## Rejected alternatives

- Pruning inside `check`: a checker that writes is unreliable in CI and pre-commit.
- No pruning: stale empty folders clutter the browsing the status layout is meant for.
