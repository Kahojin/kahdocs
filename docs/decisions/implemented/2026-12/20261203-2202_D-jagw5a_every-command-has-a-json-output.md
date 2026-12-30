---
id: D-jagw5a
type: decision
title: Every command has a JSON output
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
aliases: D0021
---
## Context

Agents and CI parse the text output of 0.3.

## Decision

Every read command accepts `--json` with a documented schema; exit codes are documented.

## Rejected alternatives

- Text only: brittle parsing.
