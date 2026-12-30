---
id: D-ooxz73
type: decision
title: The engine exposes its operations as an MCP server
author: Kahojin
created: 2026-12-03T22:02+01:00
status: accepted
status_at: 2026-12-19T00:00+01:00
priority: low
targets:
plan: go-cli
supersedes:
superseded_by:
implemented_at:
approved_by: migrated
approved_at: 2026-12-19T00:00+01:00
audited:
aliases: D0023
---
## Context

Agents calling typed tools are more reliable than agents running shell commands, and MCP elicitation can carry consent.

## Decision

`kd mcp` serves the engine operations as MCP tools. Planned after CLI parity.

## Rejected alternatives

- CLI only: agents keep building shell commands.
