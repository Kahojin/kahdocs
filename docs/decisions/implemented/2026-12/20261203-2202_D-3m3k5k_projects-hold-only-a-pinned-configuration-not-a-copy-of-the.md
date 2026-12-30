---
id: D-3m3k5k
type: decision
title: Projects hold only a pinned configuration, not a copy of the engine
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
aliases: D0002
---
## Context

0.3 copies the engine into `<docs>/_meta/engine` of each project. Upgrades replace files in every repository and the engine code pollutes the project tree and greps.

## Decision

A project contains `.kahdocs/config.toml` with a version constraint (e.g. `kahdocs = ">=0.4,<0.5"`). The binary refuses to run outside the constraint, so each repository stays pinned to a compatible engine without vendoring it.

## Rejected alternatives

- Keep vendoring: guarantees the version but keeps every drawback above.
- No version constraint: collaborators with different binaries would get different check results.
