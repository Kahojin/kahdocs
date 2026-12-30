---
id: D-ae7eil
type: decision
title: Engine timestamps have minute precision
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
aliases: D0006
---
## Context

0.3 stores days only: two changes on the same day are not ordered, which already breaks the impact signal, and history entries merged from two branches need an order.

## Decision

Every timestamp written by the engine (decision `created` and status dates, history entries, section marker dates) has minute precision, in the configured time zone.

## Rejected alternatives

- Day precision: same-day ambiguity.
- Second precision: noise with no practical gain.
