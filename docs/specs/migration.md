---
id: migration
type: spec
title: Migration from Kahdocs 0.3
code: internal/migrate/**
---

# Migration from Kahdocs 0.3

## Migration
KHD:Decisions:migrate D-7weyxd @2026-12-19T23:00

`kd migrate --from v0.3 [--dry-run] [--timezone <zone>]` reads the 0.3 `docs.toml` and plans every
change before writing; a real run refuses a working tree with uncommitted changes, so the
migration is one reviewable commit. It writes:

- new ids, the old one kept in `aliases`;
- `created` from the header date and the time of the commit adding the file (one `git log` walk,
  renames followed); other dates as instants, in the `--timezone` zone (written to the
  configuration) or the system zone; `approved_by: migrated` on consent statuses;
- files moved to the status layout (renames staged in one `git add`);
- versioned history entries turned into stamps: the time of the commit that wrote the line when it
  is the entry's day, otherwise midnight, strictly increasing within the doc; `@vN` dropped, then
  markers stamped by `kd spec record`;
- old ids rewritten in docs and tracked code (`scan_exclude` applied); sensitive files (`.env*`,
  keys, secrets, credentials, tokens) are never rewritten, only reported;
- the 0.3 settings that differ from the defaults, in `.kahdocs/config.toml`.

Lines of other tracked files still describing the 0.3 engine (its commands, meta folder, date
fields) are reported as `stale`, not rewritten. The 0.3 meta folder is left in place.

## History
- 2026-12-31T13:24 ; Kahojin ; verified
- 2026-12-30T20:18 ; Kahojin ; verified
- 2026-12-30T14:29 ; Kahojin ; verified
- 2026-12-30T14:28 ; Kahojin ; verified
- 2026-12-30T14:14 ; Kahojin ; verified
- 2026-12-30T14:05 ; Kahojin ; verified
- 2026-12-19T23:00 ; Kahojin ; + migrate>D-7weyxd
- 2026-12-19T23:00 ; Kahojin ; ++ migrate
- 2026-12-19T22:59 ; Kahojin
