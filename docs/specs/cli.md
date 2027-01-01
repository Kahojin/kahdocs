---
id: cli
type: spec
title: Command-line interface
code: cmd/** internal/cli/** internal/version/**
---

# Command-line interface

`kd` is one Go binary (`cmd/kd`); commands are wired with cobra in `internal/cli`. Each command
produces a value rendered as text or, with the global `--json` flag, as indented JSON.

## Distribution
KHD:Decisions:distribution D-26qmwh @2026-12-19T23:00

One static binary per platform, built from module `github.com/kahojin/kahdocs`; the only
dependencies are cobra and go-toml (`go.mod`). Templates, skills, default configuration and the
system doc are embedded (spec:integration#assets).

## Output and exit codes
KHD:Decisions:output D-jagw5a @2026-12-19T23:00

Every command emits through `app.emit`: a `Texter` value prints its `Text()`, `--json` encodes the
same value. Exit codes (`internal/cli/root.go`): 0 success; 1 a check failed (`kd check` with
errors, or warnings under `--strict`) or the merge driver left conflicts; 2 usage, configuration
or refused operation.

## Command surface

Write commands (`decision`, `doc new`, `spec record|verify`, `clean`) go through `app.mutate`:
open the engine, apply, regenerate the rules (spec:integration#rules), report the changes. Read
commands: `config`, `decision list|show`, `spec history`, `check`, `version`. Setup: `init`,
`sync`, `migrate`, `pin`, `ignore`. Called by git: `merge-driver`, `hook prepare-commit-msg` (hidden).

## History
- 2027-01-01T21:47 ; Kahojin ; verified
- 2027-01-01T21:19 ; Kahojin ; verified
- 2026-12-31T13:24 ; Kahojin ; verified
- 2026-12-30T20:18 ; Kahojin ; verified
- 2026-12-30T14:28 ; Kahojin ; verified
- 2026-12-30T14:14 ; Kahojin ; verified
- 2026-12-30T14:05 ; Kahojin ; verified
- 2026-12-19T23:00 ; Kahojin ; + output>D-jagw5a
- 2026-12-19T23:00 ; Kahojin ; + distribution>D-26qmwh
- 2026-12-19T23:00 ; Kahojin ; ++ distribution ; ++ output
- 2026-12-19T22:59 ; Kahojin
