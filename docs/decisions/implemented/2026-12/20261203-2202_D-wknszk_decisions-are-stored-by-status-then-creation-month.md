---
id: D-wknszk
type: decision
title: Decisions are stored by status then creation month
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
aliases: D0007
---
## Context

Finding open or accepted decisions should not require the CLI or a dedicated viewer: a developer should see them by browsing the tree.

## Decision

Decisions live in `decisions/<status>/<YYYY-MM>/`, the month being the creation month. A file moves only when its status changes; `superseded/` and `revoked/` replace `_archive`. The status is kept both in the folder and in the header so a file read alone stays self-describing; the engine updates both in one operation and `check` reports any mismatch.

## Rejected alternatives

- Folders per day: one to three files per folder, tedious to browse.
- Two-digit years: ambiguous and sorts badly.
- Status in the folder only: a file read alone no longer says its status.
- Id-range buckets (0.3): no meaning for a reader.
