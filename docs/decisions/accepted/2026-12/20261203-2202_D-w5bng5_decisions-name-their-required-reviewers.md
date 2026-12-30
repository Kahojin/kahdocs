---
id: D-w5bng5
type: decision
title: Decisions name their required reviewers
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
aliases: D0015
---
## Context

With several developers, each needs to see which decisions await their review; some decisions only need an agent review.

## Decision

`review_required:` lists handles; `reviewed_by:` is append-only, filled by `kd decision review`. Handles are declared in a `[people]` table mapping each to its git names; `agent` is a reserved handle. `review_gates = []` by default: reviews block no transition, they are a per-developer to-do list (`kd decision list --review-by me`) and appear in generated rules. The 0.3 audit field `reviewed` is renamed `audited`.

## Rejected alternatives

- Free-form names: variants of the same person, no notion of `me`.
- Reviews gating acceptance by default: the need is visibility, not blocking.
