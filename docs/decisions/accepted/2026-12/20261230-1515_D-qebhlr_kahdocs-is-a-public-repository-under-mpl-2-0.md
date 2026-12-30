---
id: D-qebhlr
type: decision
title: Kahdocs is a public repository under MPL-2.0
author: Kahojin
created: 2026-12-30T15:15+01:00
status: accepted
status_at: 2026-12-30T15:25+01:00
priority: high
targets:
plan: publication
supersedes:
superseded_by:
implemented_at:
approved_by: Kahojin
approved_at: 2026-12-30T15:25+01:00
audited:
---
## Context

Collaborators and their CI must obtain kd without an account on a private repository, and must be able to read the code their git hooks and agent sessions execute. Kahdocs holds no business secret. kd copies files (skills, system doc, templates) into the projects that use it, so its licence also applies to those copies.

## Decision

The Kahdocs repository is public, licensed under the Mozilla Public License 2.0 (`LICENSE`). Modified Kahdocs files must stay available under the MPL when distributed; projects using kd, and the files kd generates in them, are not constrained. The public history starts from a single initial commit.

## Rejected alternatives

- Private repository with public releases in a separate repository: the binary is decompilable anyway, `go install` is lost, and collaborators run code they cannot read.
- Private repository: every collaborator and CI needs access to it.
- MIT or Apache-2.0: improvements made by others to kd itself could be kept closed.
- GPL-3.0 or AGPL-3.0: the files kd copies into projects would carry a strong copyleft licence; AGPL targets network services, not a CLI.
- No licence: nobody may legally reuse or fork the code.
