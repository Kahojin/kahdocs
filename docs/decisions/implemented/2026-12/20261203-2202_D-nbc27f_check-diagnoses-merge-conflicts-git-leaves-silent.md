---
id: D-nbc27f
type: decision
title: check diagnoses merge conflicts git leaves silent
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
aliases: D0017
---
## Context

Status moves and union-merged histories can produce inconsistent states without a git conflict (failed rename detection, incompatible history ops).

## Decision

The engine detects, without resolving: the same decision id in two files, status/folder mismatch, frozen body changed (`--base`), incompatible union-merged history ops, markers not matching the replay. When they appear together it reports a probable merge conflict naming the files.

## Rejected alternatives

- Automatic resolution: guesses on the intent of two branches.
