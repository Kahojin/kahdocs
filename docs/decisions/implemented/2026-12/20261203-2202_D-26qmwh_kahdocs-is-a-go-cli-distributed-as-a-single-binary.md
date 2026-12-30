---
id: D-26qmwh
type: decision
title: Kahdocs is a Go CLI distributed as a single binary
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
aliases: D0001
---
## Context

The 0.3 engine is a Python script vendored in each project: it needs Python >= 3.11 on every machine, the `python` vs `python3` name breaks skill permissions, interpreter start-up and one git subprocess per file make `check` too slow for a pre-commit hook on large repositories, especially on Windows.

## Decision

Rewrite the engine as a Go command-line tool shipped as one static binary per platform (Windows, macOS, Linux). The Python 0.3 engine stays the reference implementation until parity.

## Rejected alternatives

- Python package installed with `uv tool install`: keeps the interpreter dependency and the start-up cost; acceptable only as an intermediate step.
- Rust: stronger typing and gitoxide, but a much higher development cost for a tool of this size.
