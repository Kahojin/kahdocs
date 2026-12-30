---
id: formats
type: spec
title: Document formats
code: internal/{frontmatter,markers,history,index,refs,glob,gitx}/**
---

# Document formats

## Front-matter

`internal/frontmatter`: `key: value` lines between two delimiters, no nesting; readers split list
fields on whitespace. `Set` rewrites or inserts a field in place. A UTF-8 byte order mark is
reported, and dropped when the engine rewrites the file (`internal/index`).

## Markers
KHD:Decisions:markers @2026-12-19T23:00

`KHD:Decisions:<key> <ids…> @<stamp>`, inline or in an HTML comment (`[marker].style`). The stamp
is optional until `kd spec record` sets it. Markers inside fenced blocks are ignored; a fence
closes on a run of the same character at least as long as the opening one.

## History
KHD:Decisions:history D-fu5tbi @2026-12-19T23:00

Entries `- <stamp> ; <author> [; verified | ; <op>…]`, written newest first, without version
numbers. `history.Replay` orders entries by stamp (file order breaks ties), so entries merged from
several branches replay in time order; it rebuilds the live keys, the retired keys and the date of
each key's last link change. `history.Diff` returns the ops turning the replay into the markers.

## Index and references

`internal/index` loads every `.md` under the docs root, tracked or not. `internal/refs` finds
`spec:<id>#<key>`, decision ids and `TODO(<id>)` in document bodies (fenced blocks, code spans,
markers and history entries excluded) and in tracked code outside the docs root, the rules folder
and `.kahdocs/` (`[refs].scan_exclude` applied, binaries and files over 1 MB skipped).

## Git access

`internal/gitx` reads blobs of other revisions with one `cat-file --batch`, a commit range with one
`log` (renames as their old and new paths), and the commit of a line with `blame` (revisions can be ignored, as with `--ignore-rev`). Globs follow
git `:(glob)` semantics with brace expansion (`internal/glob`).

## History
- 2026-12-30T20:18 ; Kahojin ; verified
- 2026-12-30T14:29 ; Kahojin ; verified
- 2026-12-30T14:28 ; Kahojin ; verified
- 2026-12-19T23:00 ; Kahojin ; + history>D-fu5tbi
- 2026-12-19T23:00 ; Kahojin ; ++ history ; ++ markers
- 2026-12-19T22:59 ; Kahojin
