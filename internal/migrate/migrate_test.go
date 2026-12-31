package migrate_test

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/kahojin/kahdocs/internal/cli"
	"github.com/kahojin/kahdocs/internal/testrepo"
)

func kd(t *testing.T, r *testrepo.Repo, args ...string) (int, string) {
	t.Helper()
	t.Setenv("KD_NOW", "2026-12-19T15:00")
	var out, errb bytes.Buffer
	code := cli.RunIn(r.Root, args, &out, &errb)
	return code, out.String() + errb.String()
}

const decisionV03 = `---
id: %s
type: decision
title: %s
author: kahojin
date: 2026-11-10
status: %s
status_date: %s
priority: high
targets: billing/payouts
plan: p1
supersedes: %s
superseded_by: %s
implemented_date: %s
reviewed:
---
## Context

See %s.

## Decision

Text.
`

func decision(id, title, status, statusDate, supersedes, supersededBy, impl, mention string) string {
	vals := []string{id, title, status, statusDate, supersedes, supersededBy, impl, mention}
	out := decisionV03
	for _, v := range vals {
		out = strings.Replace(out, "%s", v, 1)
	}
	return out
}

func TestMigrateFromV03(t *testing.T) {
	r := testrepo.New(t)
	cfg, err := os.ReadFile("testdata/docs-v0.3.toml")
	if err != nil {
		t.Fatal(err)
	}
	r.Write("docs/_meta/docs.toml", string(cfg))
	r.Write("docs/decisions/D0000-D0099/D0001_old-gate.md", decision("D0001", "Old gate", "implemented", "2026-11-10", "", "", "2026-11-10", "nothing"))
	r.Write("docs/decisions/D0000-D0099/D0002_pending-idea.md", decision("D0002", "Pending idea", "accepted", "2026-11-12", "", "", "", "D0001"))
	r.Write("docs/specs/billing/payouts.md", `---
id: billing/payouts
type: spec
title: Payouts
version: 2
code: backend/**
---

# Payouts

## Gate
KHD:Decisions:gate D0001 @v2

Relies on D0002 later.

## History
- v2 ; TODAY ; kahojin ; ++ gate>D0001
- v1 ; 2026-11-10 ; kahojin
`)
	// the entry's day in the project zone, like the commit time the migration compares it with
	// (a runner in UTC crosses midnight one hour before Paris)
	paris, _ := time.LoadLocation("Europe/Paris")
	r.Replace("docs/specs/billing/payouts.md", "TODAY", time.Now().In(paris).Format("2006-01-02"))
	r.Write("backend/pay.py", "# TODO(D0002) gate\n# D00099 is not an id\n")
	r.Write("env/app.env.example", "# value from D0002\n")
	r.Write("CLAUDE.md", "Docs: run `python docs/_meta/engine/docs.py check`.\nNothing here.\n")
	r.Commit("0.3 project")
	r.Write("backend/pay.py", "# TODO(D0002) gate\n# D00099 is not an id\n# changed after the spec\n")
	r.Commit("code drifts from the spec")

	code, out := kd(t, r, "migrate", "--from", "v0.3", "--dry-run", "--json")
	if code != 0 {
		t.Fatal(out)
	}
	if r.Exists(".kahdocs/config.toml") {
		t.Fatal("dry run wrote files")
	}
	r.Write("backend/wip.py", "x\n")
	if code, out := kd(t, r, "migrate", "--from", "v0.3"); code == 0 || !strings.Contains(out, "uncommitted changes") {
		t.Fatalf("dirty tree accepted: %s", out)
	}
	r.Commit("wip")
	code, out = kd(t, r, "migrate", "--from", "v0.3", "--timezone", "Europe/Paris", "--json")
	if code != 0 {
		t.Fatal(out)
	}
	var plan struct {
		Decisions []struct{ Old, New, To string }
		Rewritten []string
		Stale     []string
	}
	if err := json.Unmarshal([]byte(out), &plan); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if len(plan.Stale) != 1 || plan.Stale[0] != "CLAUDE.md:1" {
		t.Fatalf("stale mentions: %v", plan.Stale)
	}
	ids := map[string]string{}
	files := map[string]string{}
	for _, m := range plan.Decisions {
		ids[m.Old], files[m.Old] = m.New, m.To
	}
	d1, d2 := ids["D0001"], ids["D0002"]
	if !strings.HasPrefix(files["D0001"], "docs/decisions/implemented/2026-11/20261110-") || r.Exists("docs/decisions/D0000-D0099") {
		t.Fatalf("layout: %v", files)
	}
	dec := r.Read(files["D0002"])
	for _, want := range []string{"id: " + d2, "aliases: D0002", "approved_by: migrated", "status_at: 2026-11-12T00:00+01:00", "See " + d1 + "."} {
		if !strings.Contains(dec, want) {
			t.Fatalf("decision lacks %q:\n%s", want, dec)
		}
	}
	// the converted entry carries the time of the commit that wrote it (same day)
	committed := strings.TrimSpace(r.Git("log", "-1", "--format=%cI", "--", "docs/specs/billing/payouts.md"))
	ct, _ := time.Parse(time.RFC3339, committed)
	stamp := ct.In(paris).Format("2006-01-02T15:04")
	spec := r.Read("docs/specs/billing/payouts.md")
	for _, want := range []string{"KHD:Decisions:gate " + d1 + " @" + stamp, "- " + stamp + " ; kahojin ; ++ gate>" + d1, "- 2026-11-10T00:00 ; kahojin", "Relies on " + d2} {
		if !strings.Contains(spec, want) {
			t.Fatalf("spec lacks %q:\n%s", want, spec)
		}
	}
	if !strings.Contains(r.Read(".kahdocs/config.toml"), "timezone = 'Europe/Paris'") {
		t.Fatal(r.Read(".kahdocs/config.toml"))
	}
	if strings.Contains(spec, "version:") {
		t.Fatal("version kept")
	}
	if code := r.Read("backend/pay.py"); !strings.Contains(code, "TODO("+d2+")") || !strings.Contains(code, "D00099") {
		t.Fatalf("code refs:\n%s", code)
	}
	if got := r.Read("env/app.env.example"); !strings.Contains(got, "D0002") {
		t.Fatalf("sensitive file rewritten: %s", got)
	}
	// the decision keeps answering to its old id
	if code, out := kd(t, r, "decision", "show", "D0002"); code != 0 || !strings.Contains(out, d2) {
		t.Fatalf("alias lookup: %s", out)
	}
	// only the legacy meta folder remains to be removed
	_, out = kd(t, r, "check")
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, "ERROR") && !strings.Contains(l, "docs/_meta/") {
			t.Fatalf("unexpected error after migration:\n%s", out)
		}
	}
	// drift existing before the migration survives the migration commit, whose reference
	// rewrites in code are not drift
	r.Commit("migrate")
	r.Write("backend/other.py", "# cites "+d1+"\n")
	r.Commit("unrelated")
	if _, out := kd(t, r, "check"); !strings.Contains(out, "drift: 3 covered file(s) changed since the last history entry (backend/other.py, backend/pay.py, backend/wip.py)") {
		t.Fatalf("drift lost by the migration:\n%s", out)
	}
	if code, _ := kd(t, r, "migrate", "--from", "v0.3"); code == 0 {
		t.Fatal("second migration accepted")
	}
}
