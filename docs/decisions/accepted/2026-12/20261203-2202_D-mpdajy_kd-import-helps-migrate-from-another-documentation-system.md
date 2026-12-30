---
id: D-mpdajy
type: decision
title: kd import helps migrate from another documentation system
author: Kahojin
created: 2026-12-03T22:02+01:00
status: accepted
status_at: 2026-12-19T00:00+01:00
priority: low
targets:
plan: go-cli
supersedes:
superseded_by:
implemented_at:
approved_by: migrated
approved_at: 2026-12-19T00:00+01:00
audited:
aliases: D0026
---
## Context

Projects come with their own legacy documentation (session notes, ad-hoc specs, progress files).

## Decision

`kd import` inventories legacy citations through `legacy_patterns` and rewrites references; the content migration itself is done by an agent.

## Rejected alternatives

- Fully automatic import: legacy formats are too varied.
