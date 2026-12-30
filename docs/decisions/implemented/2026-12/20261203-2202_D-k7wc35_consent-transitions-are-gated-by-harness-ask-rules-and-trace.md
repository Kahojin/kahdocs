---
id: D-k7wc35
type: decision
title: Consent transitions are gated by harness ask rules and traced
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
aliases: D0013
---
## Context

In 0.3 consent is declarative: an agent can set `status: accepted` itself, and a decision can be created already accepted. Nothing records who approved.

## Decision

`kd sync` generates `ask` permission rules in `.claude/settings.json` for the commands performing consent transitions, so the harness asks the user each time. The engine writes `approved_by` and `approved_at`, and a commit trailer `Approved-by:` that `check --base` verifies. `accepted` is removed from the default initial statuses.

## Rejected alternatives

- Rely on skill instructions only (0.3): not enforced.
- Filter file edits that change `status:` with hooks: fragile semantic parsing of edits.
