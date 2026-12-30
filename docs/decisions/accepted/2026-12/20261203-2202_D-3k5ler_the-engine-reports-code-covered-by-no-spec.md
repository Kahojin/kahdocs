---
id: D-3k5ler
type: decision
title: The engine reports code covered by no spec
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
aliases: D0019
---
## Context

Code touched by an agent and covered by no spec loads no rule; these documentation gaps are invisible.

## Decision

`kd coverage` lists tracked files matched by no `code:` glob, after `[code].exclude`.

## Rejected alternatives

- Leave coverage to reviewers: gaps grow unnoticed.
