---
id: D-ry4hdo
type: decision
title: Decision lifecycle changes go through engine commands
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
aliases: D0011
---
## Context

A decision transition touches several files at once (status and dates, folder move, `supersedes` and `superseded_by` on both sides, markers in several specs, their history). Done by hand, steps are forgotten and only `check` catches them afterwards.

## Decision

`kd decision new | propose | accept | implement | supersede | split | revoke | review` validate before writing and apply every file change of the transition at once. `implement --in <spec>#<key>` adds the id to an existing marker and fails if the key does not exist. The engine never commits. Direct edits stay possible; history replay and `check` remain the safety net.

## Rejected alternatives

- Hand edits plus `check` (0.3): multi-file steps forgotten, invalid states written first.
- Commands that also commit: breaks the single commit code + spec + decisions.
