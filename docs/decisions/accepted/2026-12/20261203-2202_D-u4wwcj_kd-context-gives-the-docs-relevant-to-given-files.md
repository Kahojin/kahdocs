---
id: D-u4wwcj
type: decision
title: kd context gives the docs relevant to given files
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
aliases: D0022
---
## Context

Routing docs to agents relies on Claude Code rules only; other agents get nothing.

## Decision

`kd context <file…>` returns the specs and conventions covering the files, their pending decisions and related docs (text or `--json`).

## Rejected alternatives

- Generate per-tool rule formats for every agent: unbounded maintenance.
