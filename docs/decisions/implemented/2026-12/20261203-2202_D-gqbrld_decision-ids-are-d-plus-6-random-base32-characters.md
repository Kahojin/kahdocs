---
id: D-gqbrld
type: decision
title: Decision ids are D- plus 6 random base32 characters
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
aliases: D0004
---
## Context

Sequential ids (`D0042`) collide as soon as two branches or parallel agents create decisions, and `renumber` must rewrite references afterwards. On a large project a sequential number is not more readable than a random one.

## Decision

A decision id is `D-` followed by 6 random lowercase base32 characters (about 1e9 values), e.g. `D-k3f7qa`. The prefix keeps a non-ambiguous regex for references in code, markers and commits. The id carries no date.

## Rejected alternatives

- Sequential ids with automatic renumbering on merge: fragile, rewrites references in code.
- 5 characters: 33M values, too tight a margin.
- Date inside the id: makes every citation (`TODO(...)`, markers, trailers) long.
