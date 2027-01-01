package cli_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kahojin/kahdocs/internal/cli"
	"github.com/kahojin/kahdocs/internal/testrepo"
	"github.com/kahojin/kahdocs/internal/version"
)

const spec = "docs/specs/billing/payouts.md"

type env struct {
	*testrepo.Repo
	minute int
}

func newRepo(t *testing.T) *testrepo.Repo { return testrepo.New(t) }

func setup(t *testing.T) *env {
	t.Helper()
	r := testrepo.New(t)
	r.Write(".kahdocs/config.toml", "kd_version = \""+version.Release()+"\"\n[project]\ntimezone = \"Europe/Paris\"\n")
	r.Write("backend/payouts/service.py", "def pay():\n    return 1\n")
	e := &env{Repo: r}
	e.ok("sync")
	r.Commit("init")
	return e
}

// kd runs a command one minute after the previous one.
func (e *env) kd(args ...string) (int, string) {
	e.T.Helper()
	e.minute++
	e.T.Setenv("KD_NOW", fmt.Sprintf("2026-12-19T%02d:%02d", 10+e.minute/60, e.minute%60))
	var out, errOut bytes.Buffer
	code := cli.RunIn(e.Root, args, &out, &errOut)
	return code, out.String() + errOut.String()
}

func (e *env) ok(args ...string) string {
	e.T.Helper()
	code, out := e.kd(args...)
	if code != 0 {
		e.T.Fatalf("kd %s: exit %d\n%s", strings.Join(args, " "), code, out)
	}
	return out
}

func (e *env) fails(code int, args ...string) string {
	e.T.Helper()
	got, out := e.kd(args...)
	if got != code {
		e.T.Fatalf("kd %s: exit %d, want %d\n%s", strings.Join(args, " "), got, code, out)
	}
	return out
}

func (e *env) check(args ...string) (errs, warns []string) {
	e.T.Helper()
	_, out := e.kd(append([]string{"check"}, args...)...)
	for _, l := range strings.Split(out, "\n") {
		switch {
		case strings.HasPrefix(l, "ERROR"):
			errs = append(errs, l)
		case strings.HasPrefix(l, "WARNING"):
			warns = append(warns, l)
		}
	}
	return
}

func (e *env) clean() {
	e.T.Helper()
	if errs, _ := e.check(); len(errs) > 0 {
		e.T.Fatalf("unexpected errors:\n%s", strings.Join(errs, "\n"))
	}
}

func (e *env) newDecision(title string, extra ...string) string {
	e.T.Helper()
	out := e.ok(append([]string{"decision", "new", title, "--json"}, extra...)...)
	var res struct {
		Created []struct{ ID, File string } `json:"created"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil || len(res.Created) != 1 {
		e.T.Fatalf("decision new output: %v\n%s", err, out)
	}
	return res.Created[0].ID
}

func (e *env) file(id string) string {
	e.T.Helper()
	out := e.ok("decision", "show", id, "--json")
	var v struct{ File string }
	if err := json.Unmarshal([]byte(out), &v); err != nil {
		e.T.Fatal(err)
	}
	return v.File
}

func (e *env) newSpec() {
	e.T.Helper()
	e.ok("doc", "new", "spec", "billing/payouts", "Payouts", "--code", "backend/payouts/**")
}

// section appends a section with a bare marker before the history heading.
func (e *env) section(key, text string) {
	e.T.Helper()
	e.Replace(spec, "## History", fmt.Sprintf("## %s\nKHD:Decisions:%s\n\n%s\n\n## History", key, key, text))
}

// implemented creates a decision, commits it, accepts it (committed), implements it into key.
func (e *env) implemented(title, key string) string {
	e.T.Helper()
	id := e.newDecision(title, "--targets", "billing/payouts")
	e.Commit("open " + id)
	e.ok("decision", "accept", id)
	e.Commit("accept " + id + "\n\nApproved-by: tester (" + id + ")")
	e.ok("decision", "implement", id, "--in", "billing/payouts#"+key)
	return id
}

func contains(t *testing.T, lines []string, want string) {
	t.Helper()
	for _, l := range lines {
		if strings.Contains(l, want) {
			return
		}
	}
	t.Fatalf("no line contains %q:\n%s", want, strings.Join(lines, "\n"))
}

// ── tests ────────────────────────────────────────────────────────────────

func TestNewDocumentsPassCheck(t *testing.T) {
	e := setup(t)
	e.newSpec()
	id := e.newDecision("Payability is checked at payout only", "--targets", "billing/payouts", "--priority", "high")
	if !strings.HasPrefix(e.file(id), "docs/decisions/open/2026-12/20261219-") {
		t.Fatalf("layout: %s", e.file(id))
	}
	e.clean()
	e.fails(2, "decision", "new", "Accepted at birth", "--status", "accepted")
	e.fails(2, "doc", "new", "spec", "Bad_Id", "x", "--code", "a/**")
	e.fails(2, "doc", "new", "spec", "billing/payouts", "dup", "--code", "a/**")
	e.ok("doc", "new", "spec", "billing/invoices", "Invoices", "--code", "backend/{invoices,credits}/**", "--code", "web/invoices/**")
	if !strings.Contains(e.Read("docs/specs/billing/invoices.md"), "title: Invoices\ncode: backend/{invoices,credits}/** web/invoices/**\n") {
		t.Fatal(e.Read("docs/specs/billing/invoices.md"))
	}
}

func TestRecordCycle(t *testing.T) {
	e := setup(t)
	e.newSpec()
	e.section("overview", "Descriptive.")
	errs, _ := e.check()
	contains(t, errs, "markers differ from history (add_section overview)")
	e.ok("spec", "record", "billing/payouts")
	e.clean()
	if !strings.Contains(e.Read(spec), "KHD:Decisions:overview @2026-12-19T") {
		t.Fatalf("marker not stamped:\n%s", e.Read(spec))
	}
	if out := e.ok("spec", "record", "billing/payouts"); !strings.Contains(out, "nothing to record") {
		t.Fatal(out)
	}
	id := e.implemented("Gate", "overview")
	e.clean()
	hist := e.ok("spec", "history", "billing/payouts")
	if !strings.Contains(hist, "add_link overview "+id) {
		t.Fatal(hist)
	}
	// remove the section, then try to reuse its key
	text := e.Read(spec)
	start := strings.Index(text, "## overview")
	end := strings.Index(text, "## History")
	e.Write(spec, text[:start]+text[end:])
	e.ok("spec", "record", "billing/payouts")
	if !strings.Contains(e.Read(spec), "-- overview>"+id) {
		t.Fatal(e.Read(spec))
	}
	e.section("overview", "Back.")
	e.fails(2, "spec", "record", "billing/payouts")
	errs, _ = e.check()
	contains(t, errs, "was retired and cannot be reused")
}

func TestMarkerCannotCitePendingDecision(t *testing.T) {
	e := setup(t)
	e.newSpec()
	id := e.newDecision("Pending")
	e.Replace(spec, "## History", "## Gate\nKHD:Decisions:gate "+id+"\n\n## History")
	e.ok("spec", "record", "billing/payouts")
	errs, _ := e.check()
	contains(t, errs, "with status 'open'")
}

func TestHandEditedLifecycle(t *testing.T) {
	e := setup(t)
	id := e.newDecision("Choice")
	e.Commit("open")
	f := e.file(id)
	e.Replace(f, "status: open", "status: implemented")
	errs, _ := e.check()
	contains(t, errs, "transition 'open' -> 'implemented' is not allowed")
	contains(t, errs, "file must be in docs/decisions/implemented/2026-12/")
	e.Replace(f, "status: implemented", "status: accepted")
	errs, _ = e.check()
	contains(t, errs, "requires approved_by")
	e.Replace(f, "status: accepted", "status: open")
	e.Replace(f, "author: tester", "author: someone")
	errs, _ = e.check()
	contains(t, errs, "field 'author' never changes")
}

func TestFrozenAfterImplemented(t *testing.T) {
	e := setup(t)
	e.newSpec()
	e.section("gate", "Gate.")
	e.ok("spec", "record", "billing/payouts")
	id := e.implemented("Gate", "gate")
	e.clean()
	e.Commit("implement\n\nDecisions: " + id)
	f := e.file(id)
	e.Replace(f, "## Decision\n", "## Decision\n\nReworded.\n")
	e.Replace(f, "priority: medium", "priority: low")
	errs, _ := e.check()
	contains(t, errs, "body is frozen since status 'implemented'")
	contains(t, errs, "field 'priority' is frozen")
}

func TestSupersession(t *testing.T) {
	e := setup(t)
	e.newSpec()
	e.section("gate", "Gate.")
	e.ok("spec", "record", "billing/payouts")
	old := e.implemented("Old gate", "gate")
	e.Commit("implement old")

	// pending replaced at acceptance
	pend := e.newDecision("Pending idea")
	repl := e.newDecision("Better idea", "--supersedes", pend)
	e.Commit("ideas")
	e.ok("decision", "accept", repl)
	if !strings.HasPrefix(e.file(pend), "docs/decisions/superseded/") {
		t.Fatalf("pending not superseded: %s", e.file(pend))
	}
	if !strings.Contains(e.Read(e.file(pend)), "superseded_by: "+repl) {
		t.Fatal(e.Read(e.file(pend)))
	}
	e.clean()
	e.Commit("accept\n\nApproved-by: tester (" + repl + " " + pend + ")")

	// implemented replaced at implementation; citations move without --in
	newer := e.newDecision("New gate")
	e.ok("decision", "supersede", old, "--by", newer)
	e.Commit("new gate")
	e.ok("decision", "accept", newer)
	if strings.HasPrefix(e.file(old), "docs/decisions/superseded/") {
		t.Fatal("implemented decision superseded before its replacement is implemented")
	}
	e.Commit("accept new\n\nApproved-by: tester (" + newer + ")")
	e.ok("decision", "implement", newer)
	text := e.Read(spec)
	if !strings.Contains(text, "KHD:Decisions:gate "+newer+" @") || strings.Contains(text, "gate "+old+" ") {
		t.Fatalf("markers not switched:\n%s", text)
	}
	if !strings.Contains(text, "+ gate>"+newer+" ; - gate>"+old) {
		t.Fatalf("history:\n%s", text)
	}
	e.clean()
	e.Commit("implement new\n\nApproved-by: tester (" + old + ")")
	if errs, _ := e.check("--base", "main~6"); len(errs) > 0 {
		t.Fatalf("range errors:\n%s", strings.Join(errs, "\n"))
	}
}

func TestRevokeImplemented(t *testing.T) {
	e := setup(t)
	e.newSpec()
	e.section("gate", "Gate.")
	e.ok("spec", "record", "billing/payouts")
	id := e.implemented("Gate", "gate")
	e.Commit("implement")
	e.ok("decision", "revoke", id)
	if strings.Contains(e.Read(spec), "gate "+id) || !strings.HasPrefix(e.file(id), "docs/decisions/revoked/") {
		t.Fatal(e.Read(spec))
	}
	e.clean()
}

func TestReferences(t *testing.T) {
	e := setup(t)
	e.newSpec()
	pending := e.newDecision("Pending")
	e.Write("docs/specs/billing/invoices.md", "---\nid: billing/invoices\ntype: spec\ntitle: Invoices\ncode: backend/invoices/**\n---\n\n"+
		"Relies on spec:billing/payouts#nope and spec:users/org, see D-zzzzzz.\n`spec:example/only` is an example.\n\n## History\n- 2026-12-19T09:00 ; tester\n")
	e.Write("backend/payouts/service.py", "# TODO("+pending+") later\n# TODO(D-yyyyyy)\n")
	errs, warns := e.check()
	contains(t, errs, "no key 'nope' in 'billing/payouts'")
	contains(t, errs, "no document 'users/org'")
	contains(t, errs, "unknown decision D-zzzzzz")
	contains(t, warns, "TODO cites unknown decision D-yyyyyy")
	for _, l := range append(errs, warns...) {
		if strings.Contains(l, "example/only") {
			t.Fatal("code span read as a reference")
		}
	}
	e.ok("decision", "revoke", pending)
	_, warns = e.check()
	contains(t, warns, "stale TODO: "+pending+" is 'revoked'")
}

func TestDriftAndVerify(t *testing.T) {
	e := setup(t)
	e.newSpec()
	e.Commit("spec")
	e.Write("backend/payouts/service.py", "def pay():\n    return 2\n")
	e.Commit("code change")
	_, warns := e.check()
	contains(t, warns, "drift: 1 covered file(s) changed")
	e.Replace(spec, "# Payouts", "# Payouts\n\nTypo fixed.")
	e.Commit("prose only")
	_, warns = e.check()
	contains(t, warns, "drift:") // prose edits do not clear drift
	e.ok("spec", "verify", "billing/payouts")
	_, warns = e.check()
	contains(t, warns, "drift:") // verify not committed yet
	e.Commit("verified")
	if _, warns := e.check(); len(warns) > 0 {
		t.Fatalf("drift not cleared:\n%s", strings.Join(warns, "\n"))
	}
}

func TestConsentTrailer(t *testing.T) {
	e := setup(t)
	id := e.newDecision("Choice")
	e.Commit("open")
	e.ok("decision", "accept", id)
	e.Git("add", "-A")
	e.Git("-c", "core.hooksPath=no-hooks", "commit", "-q", "-m", "accept without trailer")
	errs, _ := e.check("--base", "main~1")
	contains(t, errs, "without an `Approved-by: … ("+id+")` trailer")
	e.Git("-c", "core.hooksPath=no-hooks", "commit", "-q", "--amend", "-m", "accept\n\nApproved-by: tester ("+id+")")
	if errs, _ := e.check("--base", "main~1"); len(errs) > 0 {
		t.Fatal(strings.Join(errs, "\n"))
	}
}

func TestMergeConflictDiagnosis(t *testing.T) {
	e := setup(t)
	id := e.newDecision("Choice")
	e.Commit("open")
	f := e.file(id)
	dup := strings.Replace(f, "/open/", "/proposed/", 1)
	e.Write(dup, strings.Replace(e.Read(f), "status: open", "status: proposed", 1))
	errs, _ := e.check()
	contains(t, errs, "probable merge conflict")
	e.fails(2, "decision", "accept", id)
}

func TestCleanEmpty(t *testing.T) {
	e := setup(t)
	if err := os.MkdirAll(filepath.Join(e.Root, "docs", "decisions", "open", "2026-01"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, warns := e.check()
	contains(t, warns, "empty decision folder")
	out := e.ok("clean", "--empty")
	if !strings.Contains(out, "removed-dir docs/decisions/open/2026-01") || e.Exists("docs/decisions/open") {
		t.Fatal(out)
	}
}

func TestListFilters(t *testing.T) {
	e := setup(t)
	a := e.newDecision("A", "--targets", "billing/payouts", "--plan", "p1", "--priority", "low")
	b := e.newDecision("B", "--targets", "billing", "--plan", "p1", "--priority", "high", "--status", "proposed")
	e.newDecision("C", "--targets", "users", "--plan", "p2")
	out := e.ok("decision", "list", "--scope", "billing/payouts", "--json")
	var rows []struct{ ID string }
	if err := json.Unmarshal([]byte(out), &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].ID != b || rows[1].ID != a {
		t.Fatalf("scope/order: %s", out)
	}
	if out := e.ok("decision", "list", "--plan", "p2", "--status", "pending"); !strings.HasPrefix(out, "1 decision(s)") {
		t.Fatal(out)
	}
}

func TestIgnoreReferences(t *testing.T) {
	e := setup(t)
	e.Write("backend/models.py", "serial = Field()  # UPC/D-serial\n")
	e.Write("backend/other.py", "# D-serial here too\n")
	e.Commit("code")
	_, warns := e.check()
	contains(t, warns, "backend/models.py:1  unknown decision D-serial")

	e.fails(2, "ignore", "D-aaaaaa", "backend/models.py") // not in the file
	e.Write("backend/untracked.py", "# D-serial\n")
	e.fails(2, "ignore", "D-serial", "backend/untracked.py") // not tracked
	out := e.ok("ignore", "D-serial", "backend/models.py", "--reason", "field name")
	if !strings.Contains(out, "D-serial  backend/models.py  — field name") {
		t.Fatal(out)
	}
	if out := e.ok("ignore", "D-serial", "backend/models.py"); !strings.Contains(out, "already ignored") {
		t.Fatal(out)
	}
	if !strings.Contains(e.Read(".kahdocs/ignore.toml"), "id = 'D-serial'") {
		t.Fatal(e.Read(".kahdocs/ignore.toml"))
	}
	_, warns = e.check()
	for _, w := range warns {
		if strings.Contains(w, "backend/models.py") {
			t.Fatalf("ignored reference still reported: %s", w)
		}
	}
	contains(t, warns, "backend/other.py:1  unknown decision D-serial") // only that file is ignored

	var res struct{ Ignored []map[string]string }
	if err := json.Unmarshal([]byte(e.ok("ignore", "--list", "--json")), &res); err != nil || len(res.Ignored) != 1 {
		t.Fatalf("list: %v %v", err, res)
	}

	// the file changes: the entry is stale
	e.Write("backend/models.py", "serial = Field()\n")
	e.Commit("rename")
	_, warns = e.check()
	contains(t, warns, "D-serial no longer appears in backend/models.py")
	e.ok("ignore", "--remove", "D-serial", "backend/models.py")
	e.fails(2, "ignore", "--remove", "D-serial", "backend/models.py")
	_, warns = e.check()
	for _, w := range warns {
		if strings.Contains(w, "ignore") {
			t.Fatalf("stale entry left: %s", w)
		}
	}
}
