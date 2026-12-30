---
id: D-fu5tbi
type: decision
title: Spec history stays in the file with dated entries and a history-aware merge driver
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
aliases: D0009
---
## Context

Git alone does not preserve the decision-link history of a spec: squash and rebase drop intermediate states, renames need `--follow`, a line diff does not carry intent, and readers without git lose it. In 0.3 the conflicts come from sequential version numbers (two branches both write v15).

## Decision

The history section stays in the spec and replayable. Entries are dated to the minute and carry no version number; replay orders entries by date. `.gitattributes` sets `merge=kahdocs` on the docs root (written by `kd init`); the `kahdocs` merge driver, declared in the local git config by `kd init` and `kd sync`, runs a regular three-way merge on the document and a union merge on the history section only. Where the driver is not configured, git falls back to its text merge: history conflicts become visible, nothing is lost. The `version` header field is removed and markers carry `@<timestamp>` of their last link change instead of `@vN`.

## Rejected alternatives

- Drop the stored history and derive it from git: loses data on squash and outside git.
- Keep sequential versions: guaranteed conflicts between branches.
- `merge=union` on the whole file: union applies to prose too, concurrent edits of a section would be concatenated silently.
