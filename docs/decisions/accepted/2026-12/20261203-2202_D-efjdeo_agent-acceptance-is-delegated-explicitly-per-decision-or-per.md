---
id: D-efjdeo
type: decision
title: Agent acceptance is delegated explicitly, per decision or per priority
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
aliases: D0014
---
## Context

Some decisions are minor enough for an agent to accept, but consent must stay the rule and an agent must never grant itself that right.

## Decision

Consent is required by default. Delegation: `agent_can_accept: true` set at creation only (`kd decision new --agent-can-accept`, behind the same `ask` rule as `accept`), immutable afterwards; or `agent_accept_priorities` in the configuration (empty by default). An agent acceptance records `approved_by: agent`. `check --base` warns when `agent_accept_priorities` changes.

## Rejected alternatives

- A mutable `agent_can_accept`: an agent could flip it and accept.
- No delegation: every minor decision blocks on the user.
