---
id: D-h3gj5c
type: decision
title: kd is distributed through public releases and a pinned launcher per project
author: Kahojin
created: 2026-12-30T15:16+01:00
status: implemented
status_at: 2026-12-30T20:18+01:00
priority: high
targets: integration cli
plan: publication
supersedes:
superseded_by:
implemented_at: 2026-12-30T20:18+01:00
approved_by: Kahojin
approved_at: 2026-12-30T19:10+01:00
audited:
---
## Context

A collaborator who pulls a branch of a project using Kahdocs has no kd: the SessionStart hook fails, no rules are generated, skills cannot run and CI cannot check. Committing binaries in every project would bloat repositories with opaque executables (about 5 MB per platform and version, kept forever) and contradicts D-3m3k5k.

## Decision

Each tagged version of Kahdocs is built by CI into public release binaries (Windows, macOS, Linux) with checksums. A project versions a small launcher (`.kahdocs/kd` and `.kahdocs/kd.cmd`) and the exact version in `.kahdocs/config.toml`; on first use the launcher downloads that version, verifies its checksum and caches it per user, then runs it. Hooks, the merge driver and CI call the launcher, not a `kd` from PATH. A missing network or launcher degrades with a clear message, never by blocking a commit.

## Rejected alternatives

- Binaries committed in each project: repository bloat, unreviewable executables, an upgrade commit per project and platform.
- `kd` on PATH only (current state): every collaborator installs and upgrades it by hand, and versions drift between machines.
- `go install` only: requires the Go toolchain on every machine and CI.
