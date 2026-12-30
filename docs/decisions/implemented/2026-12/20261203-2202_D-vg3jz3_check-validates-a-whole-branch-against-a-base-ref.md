---
id: D-vg3jz3
type: decision
title: check validates a whole branch against a base ref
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
aliases: D0016
---
## Context

0.3 checks lifecycle and frozen fields against HEAD only: in CI the working tree equals HEAD so these checks always pass, and steps skipped across several commits go unnoticed.

## Decision

`kd check --base <ref>` checks every decision transition, frozen field, consent trailer and configuration change between the merge-base with `<ref>` and the working tree.

## Rejected alternatives

- HEAD-only checks (0.3): void in CI.
