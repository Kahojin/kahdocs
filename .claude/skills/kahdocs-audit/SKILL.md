---
name: kahdocs-audit
description: Periodic review of a Kahdocs documentation set — decisions not audited for long, spec drift against code, impact of changed specs, orphan decisions, stale TODOs, missing targets, oversized specs, empty decision folders. Use when the user asks for a doc audit or review, or when `.kahdocs/kd check` shows audit, drift or orphan warnings worth processing.
argument-hint: "[doc id prefix to limit the scope]"
allowed-tools: Read, Glob, Grep, Edit, AskUserQuestion, Bash(.kahdocs/kd *), Bash(kd *), Bash(git diff *), Bash(git log *)
---

# Kahdocs — audit

Arguments: **$ARGUMENTS** (optional scope: a doc id prefix such as `billing`).

Mechanisms: `.kahdocs/system.md` §3 (drift), §4 (computed validity), §5 (impact).

## 1. Collect

- `.kahdocs/kd check --json` — errors first: an audit starts from a clean state; fix errors (or report
  them) before reviewing warnings.
- `.kahdocs/kd decision list --status pending [--scope <scope>]`.
- Group the warnings by `code`: audit · drift · impact · orphan · todo.stale · ref.unknown-decision ·
  decision.target · size · empty-dir. Show the user the counts per group before going further.

## 2. Decisions not audited

Batch them in AskUserQuestion (several per question when they share a plan or a scope), each with
id, title, priority, age. Options per decision:

- **keep** → set `audited:` to the current time (`YYYY-MM-DDTHH:MM+hh:mm`) with Edit;
- **reprioritise** → new `priority` and `audited:` (editable while not implemented);
- **supersede** or **revoke** → follow `kahdocs-decision` (approval is the answer itself).

Never decide on the user's behalf.

## 3. Drift

For each drifting spec, read the covered files changed since its sync point (`git log` on the
spec's history entry, then `git diff <commit> HEAD -- <globs>`).

- Still accurate → `.kahdocs/kd spec verify <spec-id>`.
- Wrong → update it through `kahdocs-spec-update`.

## 4. Impact

A referenced doc changed its decision links after this doc's last history entry: read the
referenced sections; adjust this doc if needed, then `.kahdocs/kd spec verify` it.

## 5. Orphans, stale TODOs, unknown ids, targets

- Orphan implemented decision: find the section it shapes and cite it
  (`.kahdocs/kd decision implement` cannot apply twice: add the id to the marker, then `.kahdocs/kd spec record`),
  or ask the user whether it should be revoked.
- Stale `TODO(<id>)`: remove it, or point it to the decision that replaced it.
- Unknown id in code: a typo or a decision never recorded — ask.
- Target not created yet: fine while the decision is pending; create the spec when it lands.

## 6. Finish

`.kahdocs/kd clean --empty` if empty decision folders were reported. `.kahdocs/kd check` with no error, a short
summary to the user, one commit per unit (verifications, decision reviews).
