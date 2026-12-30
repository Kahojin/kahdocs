---
id: decisions
type: spec
title: Decisions and write operations
code: internal/{decisions,engine}/**
---

# Decisions and write operations

`internal/engine` performs every write: it validates before writing, reports each file change and
never commits.

## Identity
KHD:Decisions:identity D-gqbrld @2026-12-19T23:00

Ids are drawn with `crypto/rand` from `[decision].id_alphabet` (`decisions.NewID`) and redrawn when
taken by another decision or alias. Ids carried over by a migration stay resolvable through
`aliases` (`Engine.Decision`).

## Layout
KHD:Decisions:layout D-x5akq3 D-wknszk D-pryekm @2026-12-19T23:00

A decision lives at `<decisions>/<status>/<YYYY-MM>/<YYYYMMDD-HHMM>_<id>_<slug>.md`, month and
timestamp from `created` (`decisions.Dir`, `decisions.FileName`). A status change moves the file
(`git mv` when tracked) and removes the folders it leaves empty, up to the decision folder;
`kd clean --empty` removes the others.

## Lifecycle
KHD:Decisions:lifecycle D-ry4hdo D-k7wc35 @2026-12-19T23:00

`kd decision new|propose|accept|implement|supersede|split|revoke`. Transitions follow
`[decision.transitions]`; consent statuses write `approved_by` (the author identity) and
`approved_at`; `implemented` writes `implemented_at`. `accept` supersedes the pending decisions
listed in `supersedes`. `implement` adds the id to existing markers (`--in <doc>#<key>`),
supersedes the decisions it replaces and moves their citations to it, then records the touched
docs. `revoke` removes an implemented decision from the markers citing it.

## Spec record
KHD:Decisions:record D-2njfbf @2026-12-19T23:00

`kd spec record <id>` diffs the markers against the replayed history, writes one entry on top (never
older than the newest entry) and stamps the touched markers; with nothing to record it only
restamps markers whose stamp disagrees with the history. `kd spec verify` writes a `verified` entry
and refuses unrecorded marker changes.

## History
- 2026-12-30T20:18 ; Kahojin ; verified
- 2026-12-19T23:00 ; Kahojin ; + lifecycle>D-k7wc35
- 2026-12-19T23:00 ; Kahojin ; + record>D-2njfbf
- 2026-12-19T23:00 ; Kahojin ; + lifecycle>D-ry4hdo
- 2026-12-19T23:00 ; Kahojin ; + layout>D-pryekm
- 2026-12-19T23:00 ; Kahojin ; + layout>D-wknszk
- 2026-12-19T23:00 ; Kahojin ; + layout>D-x5akq3
- 2026-12-19T23:00 ; Kahojin ; + identity>D-gqbrld
- 2026-12-19T23:00 ; Kahojin ; ++ identity ; ++ layout ; ++ lifecycle ; ++ record
- 2026-12-19T22:59 ; Kahojin
