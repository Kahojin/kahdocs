---
name: kahdocs-spec-update
description: Update specs and decision statuses after implementing a code change in an area covered by a Kahdocs spec or convention (a khd-* rule was loaded for the files touched), or when asked to align a spec with the code, or when `.kahdocs/kd check` reports drift. Marks decisions implemented, records markers, runs check, prepares the single commit code + spec + decisions.
argument-hint: "[spec-id …] [short description of the change]"
allowed-tools: Read, Glob, Grep, Edit, AskUserQuestion, Bash(.kahdocs/kd *), Bash(kd *), Bash(git diff *), Bash(git status *)
---

# Kahdocs — spec update

Arguments: **$ARGUMENTS**

Mechanisms: `.kahdocs/system.md` §3–4. Goal: the spec describes the code **as it is after this
change**, its markers cite the decisions this code implements, and code + spec + decision
statuses land in one commit.

## 1. Find the specs concerned

1. Specs named in the arguments; otherwise the `khd-*` rules loaded for the files you touched;
   otherwise `git diff --name-only` (and `git status`) against the specs' `code:` globs.
2. List them before editing. A change covered by no spec is a documentation gap: say so.

## 2. Find the decisions this change implements

- `.kahdocs/kd decision list --status pending --scope <spec-id>` for each spec.
- For each decision the change carries out:
  - the code matches its text → it will be implemented (step 4);
  - the code **diverged** → correct the decision body first (editable until implemented);
  - only **part** of it is done → `.kahdocs/kd decision split` (kahdocs-decision): the done part becomes
    its own decision, the rest stays pending.
- A non-obvious choice with no recorded decision: create one (kahdocs-decision) and get it
  accepted before implementing it.

## 3. Edit the spec

- Describe the code **as it is** — never what it will be (that lives in pending decisions).
- State invariants, flows and choices; point to files instead of enumerating what they hold;
  reference other specs (`spec:<id>#<key>` in plain text) instead of restating them.
- A new section deriving from decisions gets a marker under its heading with a **new key**:
  `KHD:Decisions:<key>` (no ids, no stamp). Never rename or reuse a key. A removed section
  loses its marker. A section referenced from elsewhere keeps at least an empty marker.

## 4. Implement the decisions

`.kahdocs/kd decision implement <id> --in <spec-id>#<key>` for each decision (repeat `--in` for several
sections). It marks the decision implemented, adds its id to the markers, completes the
supersession of the decisions it replaces (their citations move to it when `--in` is omitted)
and records the specs' history.

## 5. Record and verify

1. `.kahdocs/kd spec record <spec-id>` for every spec whose markers you changed by hand.
2. Drift reported on a spec that is still accurate → `.kahdocs/kd spec verify <spec-id>`.
3. `.kahdocs/kd check` — fix every error, re-run until clean. Report the remaining warnings in one short
   list.

## 6. Commit

One unit: code + spec + decisions, message `<type>(<spec-id>): <summary>` (the hook adds the
trailers). Commit only if the project's commit policy allows it; otherwise show the message and
the file list and let the user decide.

## Never

- Write target text in a spec, or cite a decision that is not implemented.
- Edit history lines, marker stamps, decision statuses or dates by hand — `.kahdocs/kd` writes them.
- Edit `khd-*` rules or `kahdocs-*` skills — `.kahdocs/kd sync` regenerates them.
- Run `.kahdocs/kd decision accept`, `supersede` or `revoke` without the user's explicit approval.
