---
id: checks
type: spec
title: Coherence checks
code: internal/checks/**
---

# Coherence checks

`kd check` (`internal/checks`) never writes. A finding carries a level, a file, a line, a stable
`code` and a message.

## Per-document checks

Headers per type, ids and duplicates, locations, markers against the replayed history, marker
stamps, citations of non-citable decisions, decision fields and timestamps, supersession links in
both directions, references, consent rules missing from `.claude/settings.json`, an unreadable `.kahdocs/ignore.toml`
(error) and its entries whose file is gone or no longer contains the id (`ignore.stale`).

## Lifecycle
KHD:Decisions:lifecycle D-k7wc35 D-vg3jz3 @2026-12-19T23:00

The working tree is compared with HEAD; with `--base <ref>` every commit since the merge-base is
compared with its first parent. Checked: allowed transitions, immutable and frozen fields, frozen
bodies and, for commits, an `Approved-by: … (<id>)` trailer on each consent transition. A decision
created and moved on before any commit is accepted when its approval is recorded; a decision whose
alias existed before is the migration step and is skipped.

## Drift and impact
KHD:Decisions:drift D-avaow6 @2026-12-19T23:00

A spec's sync point is the commit of its newest committed history entry (`blame` on the entry);
covered files changed since flag it. The commit that added `.kahdocs/config.toml` is ignored by both
(`--ignore-rev`): a migration rewrites every history line and the decision ids cited in code. Impact compares a referenced doc's last link change with this
doc's newest history entry, at minute precision.

## Merge conflicts
KHD:Decisions:conflicts D-nbc27f @2026-12-19T23:00

Duplicate decision ids are reported as a probable merge conflict, status/folder mismatches as a lost
move, replay errors as possibly merged concurrent entries.

## History
- 2027-01-01T21:19 ; Kahojin ; verified
- 2026-12-30T20:18 ; Kahojin ; verified
- 2026-12-30T14:29 ; Kahojin ; verified
- 2026-12-30T14:28 ; Kahojin ; verified
- 2026-12-19T23:00 ; Kahojin ; + conflicts>D-nbc27f
- 2026-12-19T23:00 ; Kahojin ; + drift>D-avaow6
- 2026-12-19T23:00 ; Kahojin ; + lifecycle>D-vg3jz3
- 2026-12-19T23:00 ; Kahojin ; + lifecycle>D-k7wc35
- 2026-12-19T23:00 ; Kahojin ; ++ conflicts ; ++ drift ; ++ lifecycle
- 2026-12-19T22:59 ; Kahojin
