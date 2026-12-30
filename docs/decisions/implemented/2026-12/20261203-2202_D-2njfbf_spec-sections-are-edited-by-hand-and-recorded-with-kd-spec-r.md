---
id: D-2njfbf
type: decision
title: Spec sections are edited by hand and recorded with kd spec record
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
aliases: D0012
---
## Context

Section order and prose belong to the writer; a command adding sections would be append-only or need positional arguments, a poor abstraction for prose.

## Decision

The writer places headings and markers in the spec. `kd spec record <id>` (0.3 `bump`) diffs markers against the replayed history, writes the history entry and dates the touched markers.

## Rejected alternatives

- `kd spec section add --after <key>`: positional editing of prose through a CLI.
