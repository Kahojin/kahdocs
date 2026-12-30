---
id: config
type: spec
title: Configuration
code: internal/config/** internal/assets/defaults/**
---

# Configuration

## Project configuration
KHD:Decisions:project-config D-3m3k5k @2026-12-19T23:00

Defaults are embedded (`internal/assets/defaults/config.toml`); a project holds only
`.kahdocs/config.toml` with its overrides: tables merge key by key, other values replace the
default (`config.Build`), unknown keys are refused. The `kahdocs` key pins the engine version:
`config.Load` refuses to run outside the constraint (`internal/version`). `kd config` prints the
merged tree. The repository root is the git top level; without `.kahdocs/config.toml` the
repository is not a project.

## Pinning
KHD:Decisions:pinning D-h3gj5c @2026-12-30T20:18

`kahdocs` is a constraint the running binary must satisfy; `kd_version` is the exact version the
project launcher runs (spec:integration#distribution). `kd init` and `kd migrate` write both;
`kd pin [<version>]` rewrites `kd_version` in place (`config.SetTopLevel`) and refuses a version
outside the constraint. The binary's version is set at release build time
(`internal/version.Version`); `kd check` warns when `kd_version` is missing or differs from it.

## Timestamps
KHD:Decisions:timestamps D-ae7eil @2026-12-19T23:00

Every time written by the engine has minute precision in `[project].timezone` (system zone when
empty; the zone database is embedded for Windows). Two forms (`internal/config/time.go`): a stamp
`YYYY-MM-DDTHH:MM` for history entries and markers, an instant with offset for decision headers.
`KD_NOW` (a stamp) replaces the clock, for tests.

## Derived values

Regexes for decision ids (prefix + `id_length` characters of `id_alphabet`), marker keys, spec
references and `TODO(<id>)` are built once from the configuration (`derive`). Exactly one type
sets `decision = true`.

## History
- 2026-12-30T20:18 ; Kahojin ; + pinning>D-h3gj5c
- 2026-12-30T20:18 ; Kahojin ; ++ pinning
- 2026-12-19T23:00 ; Kahojin ; + timestamps>D-ae7eil
- 2026-12-19T23:00 ; Kahojin ; + project-config>D-3m3k5k
- 2026-12-19T23:00 ; Kahojin ; ++ project-config ; ++ timestamps
- 2026-12-19T22:59 ; Kahojin
