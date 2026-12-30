---
id: D-fm6mtv
type: decision
title: The engine never calls an LLM
author: Kahojin
created: 2026-12-03T22:02+01:00
status: accepted
status_at: 2026-12-19T00:00+01:00
priority: high
targets:
plan: go-cli
supersedes:
superseded_by:
implemented_at:
approved_by: migrated
approved_at: 2026-12-19T00:00+01:00
audited:
aliases: D0027
---
## Context

Keeping specs in sync with code needs prose written by a model, but an engine calling one becomes non-deterministic and tied to a provider.

## Decision

The engine is deterministic. `kd spec stale --json` produces a work order (drifting specs, covered diff since the sync point, decisions concerned); a Claude Code hook feeds it back to the agent, a skill processes it, and the pre-commit check blocks until it is done.

## Rejected alternatives

- Built-in LLM calls: non-deterministic checks, provider lock-in, cost on every run.
