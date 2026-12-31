package cli_test

import (
	"encoding/json"
	"github.com/kahojin/kahdocs/internal/version"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestMain builds kd and puts it on PATH: git hooks and the merge driver call it.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "kd-bin-*")
	if err != nil {
		panic(err)
	}
	bin := filepath.Join(dir, "kd")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	build := exec.Command("go", "build", "-o", bin, "github.com/kahojin/kahdocs/cmd/kd")
	build.Stdout, build.Stderr = os.Stdout, os.Stderr
	if err := build.Run(); err != nil {
		panic(err)
	}
	os.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	os.Setenv("KD_BIN", bin) // the project launcher runs this build
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func TestInitAndSync(t *testing.T) {
	e := setup(t)
	for _, f := range []string{".kahdocs/system.md", ".claude/skills/kahdocs-decision/SKILL.md", ".claude/settings.json", ".gitattributes"} {
		if !e.Exists(f) {
			t.Fatalf("%s not generated", f)
		}
	}
	if strings.Contains(e.Read(".claude/skills/kahdocs-decision/SKILL.md"), "{{") {
		t.Fatal("placeholders left in skill")
	}
	if !strings.Contains(e.Read(".gitattributes"), "docs/**/*.md merge=kahdocs") || !strings.Contains(e.Read(".gitignore"), "/.claude/rules/khd-*") {
		t.Fatal("git attributes / ignore")
	}
	if out := e.ok("sync"); strings.TrimSpace(out) != "up to date" {
		t.Fatalf("sync not idempotent:\n%s", out)
	}
	// user entries in settings.json are kept
	e.Write(".claude/settings.json", `{"permissions": {"deny": ["Read(**/.env)"], "ask": ["Bash(git push:*)"]}, "model": "x",
		"hooks": {"SessionStart": [{"hooks": [{"type": "command", "command": "kd sync --quiet"}]}]}}`)
	e.ok("sync")
	var s struct {
		Permissions struct{ Deny, Ask []string }
		Model       string
		Hooks       map[string]any
	}
	if err := json.Unmarshal([]byte(e.Read(".claude/settings.json")), &s); err != nil {
		t.Fatal(err)
	}
	if s.Model != "x" || len(s.Permissions.Deny) != 1 || len(s.Permissions.Ask) != 7 || s.Hooks["SessionStart"] == nil {
		t.Fatalf("settings merge: %+v", s)
	}
	if settings := e.Read(".claude/settings.json"); strings.Count(settings, "sync --quiet") != 1 || !strings.Contains(settings, `.kahdocs/kd\" sync --quiet`) {
		t.Fatalf("old SessionStart entry not moved to the launcher:\n%s", settings)
	}
	// launchers: generated, executable in git, fixed line endings
	if mode := e.Git("ls-files", "-s", ".kahdocs/kd"); !strings.HasPrefix(mode, "100755") {
		t.Fatalf("launcher mode: %q", mode)
	}
	if !strings.Contains(e.Read(".kahdocs/kd.cmd"), "\r\n") || strings.Contains(e.Read(".kahdocs/kd"), "\r") || !e.Exists(".kahdocs/kd-resolve.ps1") {
		t.Fatal("launcher line endings")
	}
	if !strings.Contains(e.Read(".claude/skills/kahdocs-decision/SKILL.md"), "`.kahdocs/kd decision accept`") {
		t.Fatal("skills do not call the launcher")
	}
	if !strings.Contains(e.Git("config", "--get", "merge.kahdocs.driver"), "sh .kahdocs/kd merge-driver") {
		t.Fatal("merge driver does not call the launcher")
	}
	e.fails(2, "init")

	// rules follow the docs, without paths for startup conventions
	e.newSpec()
	id := e.newDecision("Gate", "--targets", "billing/payouts")
	rule := e.Read(".claude/rules/khd-billing--payouts.md")
	if !strings.Contains(rule, `paths: ["backend/payouts/**"]`) || !strings.Contains(rule, id+" open · medium — Gate") {
		t.Fatalf("rule:\n%s", rule)
	}
	e.ok("doc", "new", "convention", "security", "Security", "--code", "**")
	if strings.Contains(e.Read(".claude/rules/khd-security.md"), "paths:") {
		t.Fatal("startup convention has paths")
	}
	if strings.Contains(e.Git("status", "--porcelain"), ".claude/rules") {
		t.Fatal("rules not ignored by git")
	}
}

func TestFreshInit(t *testing.T) {
	e := &env{Repo: newRepo(t)}
	out := e.ok("init", "--docs-root", "documentation")
	if !strings.Contains(out, "created  .kahdocs/config.toml") {
		t.Fatal(out)
	}
	cfg := e.Read(".kahdocs/config.toml")
	if !strings.Contains(cfg, `kahdocs = ">=0.4,<0.5"`) || !strings.Contains(cfg, `kd_version = "`+version.Release()+`"`) || !strings.Contains(cfg, `docs_root = "documentation"`) {
		t.Fatal(cfg)
	}
	e.ok("check")
}

func TestPin(t *testing.T) {
	e := setup(t)
	e.ok("pin", "0.4.9")
	if !strings.Contains(e.Read(".kahdocs/config.toml"), `kd_version = "0.4.9"`) {
		t.Fatal(e.Read(".kahdocs/config.toml"))
	}
	_, warns := e.check()
	contains(t, warns, "the project pins kd 0.4.9")
	e.Write(".kahdocs/config.toml", "kahdocs = \">=0.4,<0.5\"\n")
	e.fails(2, "pin", "0.5.0")
	e.ok("pin")
	if cfg := e.Read(".kahdocs/config.toml"); !strings.Contains(cfg, "kahdocs = \">=0.4,<0.5\"\nkd_version = \""+version.Release()+"\"\n") {
		t.Fatal(cfg)
	}
}

func TestCommitHookTrailers(t *testing.T) {
	e := setup(t)
	id := e.newDecision("Choice")
	e.Git("add", "-A")
	e.Git("commit", "-q", "-m", "docs: open a decision")
	if msg := e.Git("log", "-1", "--format=%B"); !strings.Contains(msg, "Decisions: "+id) || strings.Contains(msg, "Approved-by") {
		t.Fatalf("open commit message:\n%s", msg)
	}
	e.ok("decision", "accept", id)
	e.Git("add", "-A")
	e.Git("commit", "-q", "-m", "docs: accept")
	if msg := e.Git("log", "-1", "--format=%B"); !strings.Contains(msg, "Approved-by: tester ("+id+")") {
		t.Fatalf("accept commit message:\n%s", msg)
	}
	if errs, _ := e.check("--base", "main~2"); len(errs) > 0 {
		t.Fatal(strings.Join(errs, "\n"))
	}
}

func TestMergeDriverUnionsHistory(t *testing.T) {
	e := setup(t)
	e.newSpec()
	e.section("gate", "Gate.")
	e.section("ledger", "Ledger.")
	e.ok("spec", "record", "billing/payouts")
	e.Commit("spec")

	e.Git("checkout", "-q", "-b", "left")
	a := e.implemented("Gate rule", "gate")
	e.Commit("left implements")

	e.Git("checkout", "-q", "main")
	b := e.implemented("Ledger rule", "ledger")
	e.Replace(spec, "Ledger.", "Ledger, reworded on main.")
	e.Commit("main implements")

	out, err := e.GitErr("merge", "-q", "--no-edit", "left")
	if err != nil {
		t.Fatalf("merge failed:\n%s\n%s", out, e.Read(spec))
	}
	text := e.Read(spec)
	if strings.Contains(text, "<<<<<<<") || !strings.Contains(text, "+ gate>"+a) || !strings.Contains(text, "+ ledger>"+b) || !strings.Contains(text, "reworded on main") {
		t.Fatalf("merged spec:\n%s", text)
	}
	e.clean()
}

func TestMergeDriverKeepsProseConflicts(t *testing.T) {
	e := setup(t)
	e.newSpec()
	e.section("gate", "Original.")
	e.ok("spec", "record", "billing/payouts")
	e.Commit("spec")
	e.Git("checkout", "-q", "-b", "left")
	e.Replace(spec, "Original.", "Left version.")
	e.Commit("left")
	e.Git("checkout", "-q", "main")
	e.Replace(spec, "Original.", "Main version.")
	e.Commit("main")
	if _, err := e.GitErr("merge", "-q", "--no-edit", "left"); err == nil {
		t.Fatal("concurrent prose edits merged silently")
	}
	if text := e.Read(spec); !strings.Contains(text, "<<<<<<<") || !strings.Contains(text, "Left version.") || !strings.Contains(text, "Main version.") {
		t.Fatalf("conflict lost:\n%s", text)
	}
}

func TestJSONOutputs(t *testing.T) {
	e := setup(t)
	e.newSpec()
	e.section("gate", "Gate.")
	e.ok("spec", "record", "billing/payouts")
	id := e.newDecision("Choice", "--targets", "billing/payouts")
	for _, args := range [][]string{
		{"version"}, {"config"}, {"check"}, {"sync"},
		{"decision", "list"}, {"decision", "show", id}, {"spec", "history", "billing/payouts"},
		{"decision", "propose", id}, {"spec", "record", "billing/payouts"}, {"clean", "--empty"},
	} {
		out := e.ok(append(args, "--json")...)
		if !json.Valid([]byte(out)) {
			t.Errorf("kd %s --json: invalid JSON:\n%s", strings.Join(args, " "), out)
		}
	}
	e.newDecision("Elsewhere", "--targets", "nowhere") // warning: target does not exist yet
	code, out := e.kd("check", "--json", "--strict")
	if code != 1 || !json.Valid([]byte(out)) {
		t.Errorf("failing check: exit %d\n%s", code, out)
	}
}

func TestGitHubActionsWorkflow(t *testing.T) {
	e := setup(t)
	if e.Exists(".github/workflows/kahdocs.yml") {
		t.Fatal("workflow written while github_actions is off")
	}
	e.Write(".kahdocs/config.toml", e.Read(".kahdocs/config.toml")+"\n[integration]\ngithub_actions = true\n")
	e.ok("sync")
	wf := e.Read(".github/workflows/kahdocs.yml")
	if !strings.Contains(wf, "uses: kahojin/kahdocs/.github/workflows/check.yml@v"+version.Release()) || !strings.Contains(wf, "base: ${{ github.base_ref }}") {
		t.Fatal(wf)
	}
}
