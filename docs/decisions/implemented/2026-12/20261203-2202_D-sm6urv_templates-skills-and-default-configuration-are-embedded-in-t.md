---
id: D-sm6urv
type: decision
title: Templates, skills and default configuration are embedded in the binary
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
aliases: D0003
---
## Context

0.3 skills hard-code `docs/_meta/engine/docs.py` (including in `allowed-tools`), so a project installed with another docs root or meta dir gets broken skills.

## Decision

Templates, skills and the default configuration are embedded with Go `embed`. `init`, `upgrade` and `sync` generate skills and rules from them, templated with the project's actual paths and command name.

## Rejected alternatives

- Ship assets as loose files next to the binary: breaks the single-binary distribution.
- Keep static skills with fixed paths: the current bug.
