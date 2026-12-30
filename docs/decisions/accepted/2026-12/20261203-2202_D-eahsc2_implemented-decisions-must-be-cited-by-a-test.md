---
id: D-eahsc2
type: decision
title: Implemented decisions must be cited by a test
author: Kahojin
created: 2026-12-03T22:02+01:00
status: accepted
status_at: 2026-12-19T00:00+01:00
priority: medium
targets:
plan: go-cli
supersedes:
superseded_by:
implemented_at:
approved_by: migrated
approved_at: 2026-12-19T00:00+01:00
audited:
aliases: D0018
---
## Context

The system says tests cite the decision they enforce, but nothing checks it: the code-to-decision link is weak.

## Decision

Test files are declared by globs in the configuration. `check` warns about implemented decisions cited by no test file.

## Rejected alternatives

- An error instead of a warning: some decisions (conventions, process) have no test.
