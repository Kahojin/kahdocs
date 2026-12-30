---
id: D-7weyxd
type: decision
title: Migration from 0.3 keeps old ids as aliases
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
aliases: D0024
---
## Context

Projects using 0.3 have sequential ids cited in code, commits and histories, versioned histories and id-range folders.

## Decision

`kd migrate --from v0.3` gives each decision a new id and keeps the old one in `aliases:`, rewrites references in code and docs, converts histories (versions to timestamps), moves files to the status layout, with `--dry-run` and a report, applied in one dedicated commit.

## Rejected alternatives

- Keep old ids forever: two id formats in force.
- Rewrite without aliases: `git log --grep D0042` stops working.
