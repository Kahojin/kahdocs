---
id: D-thyc2t
type: decision
title: Projects keep a versioned list of ignored references
author: Kahojin
created: 2027-01-01T21:16+01:00
status: implemented
status_at: 2027-01-01T21:19+01:00
priority: medium
targets: checks formats
plan:
supersedes:
superseded_by:
implemented_at: 2027-01-01T21:19+01:00
approved_by: Kahojin
approved_at: 2027-01-01T21:16+01:00
audited:
---
## Context

Decision ids are `D-` plus 6 base32 characters, so a word of 6 letters after `D-` in code reads as a
decision reference: after migrating a project, `D-serial` (a field name) is reported as an unknown
decision. The id format must stay as it is, and the false positive is specific to one file.

## Decision

A project keeps the references that are not decisions in `.kahdocs/ignore.toml`, versioned and
written only by `kd ignore <id> <file> [--reason …]` (also `--list`, `--remove`). An entry drops the
decision and TODO references of that id in that file from the reference scan; the id is still
reported everywhere else. `kd ignore` refuses a file git does not track, or an id kd does not detect
in it. `kd check` reports entries that no longer match (file gone, id absent).

## Rejected alternatives

- Ids with at least one digit: changes the id format and every existing id, for a rare case.
- Excluding the whole file (`[refs].scan_exclude`): hides its real references too.
- An inline comment in the code: touches project code for a documentation tool, per language syntax.
- A machine-local list: collaborators and CI would keep seeing the false positive.
