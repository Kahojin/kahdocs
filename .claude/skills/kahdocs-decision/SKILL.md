---
name: kahdocs-decision
description: Create or change Kahdocs decisions — record a problem (open) or a proposed choice, get a decision accepted, supersede or split a decision, revoke one, or refine a pending one. Use whenever a design choice is made or discussed in a project using Kahdocs, or when the user asks to accept, replace or drop a decision.
argument-hint: "new|accept|supersede|split|revoke|edit [<id> …] [title or context]"
allowed-tools: Read, Glob, Grep, Edit, AskUserQuestion, Bash(.kahdocs/kd *), Bash(kd *)
---

# Kahdocs — decisions

Arguments: **$ARGUMENTS**

Mechanisms: `.kahdocs/system.md` §4. Configuration in force: `.kahdocs/kd config`. Every transition goes
through `.kahdocs/kd`: never edit `status`, dates, `approved_*`, `supersedes`/`superseded_by` or move
decision files by hand.

Mode = first argument; infer it from the request when absent.

## Writing a decision

- **One choice per decision.** Could part of it be revoked while the rest stands? Write several.
- Body: `## Context` (the problem as it stands, why a decision is needed), `## Decision` (the
  choice, stated so it can be checked in code or review), `## Rejected alternatives` (each with
  the reason it was not retained).
- `--targets <doc ids>` — specs or conventions where it will land (a doc not created yet is
  allowed: `.kahdocs/kd check` only warns). `--priority` — importance, independent of certainty.
  `--plan` — label grouping the decisions of one piece of work.

## Approval — the rule that is never bent

`.kahdocs/kd decision accept`, `supersede` and `revoke` happen **only after the user explicitly approves
them**. Ask with AskUserQuestion, showing each decision's id, title and the gist of its choice;
batch the decisions of one discussion in one question. A question from the user, or agreement on
a direction, is **not** approval of a specific decision. Claude Code also asks the user to
confirm each of these commands: never work around that prompt.

## Modes

- **new** — `.kahdocs/kd decision new "<title>" --targets … [--plan …] [--priority …] [--status proposed]`
  (`open` = problem identified, nothing chosen). Fill the body with Edit. Several decisions from
  one discussion: create them all, `.kahdocs/kd check`, one commit.
- **accept** — after approval: `.kahdocs/kd decision accept <id>…`. Pending decisions they supersede are
  superseded at the same time.
- **edit** — header (except immutable fields) and body, only while not implemented. An
  implemented decision is never edited: write a new one that supersedes it.
- **supersede** — `.kahdocs/kd decision new "<title>" --supersedes <old>` (or, for existing decisions,
  `.kahdocs/kd decision supersede <old> --by <id>…` after approval). The replacement takes effect when it
  is accepted (old still pending) or implemented (old implemented — `kahdocs-spec-update`).
- **split** — `.kahdocs/kd decision split <id> --into "<title>" --into "<title>"`; fill the new bodies;
  accept them through the approval rule.
- **revoke** — after approval: `.kahdocs/kd decision revoke <id>…`. An implemented decision is removed
  from the sections citing it; the code it put in place must be removed in the same commit.

## After any mode

- Code waiting for a pending decision carries `TODO(<id>)`; remove it when the decision is
  implemented, superseded or revoked.
- `.kahdocs/kd check` must report no error. Commit by unit; the hook adds the `Decisions:` and
  `Approved-by:` trailers. Follow the project's commit policy.
