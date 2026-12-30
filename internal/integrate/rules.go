// Package integrate generates and maintains the files kd owns outside the docs: Claude Code rules,
// skills and settings entries, git attributes, hooks and merge driver configuration.
package integrate

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/kahojin/kahdocs/internal/config"
	"github.com/kahojin/kahdocs/internal/engine"
	"github.com/kahojin/kahdocs/internal/gitx"
	"github.com/kahojin/kahdocs/internal/index"
	"github.com/kahojin/kahdocs/internal/refs"
)

// RuleFileName returns the rule file of a document.
func RuleFileName(cfg *config.Config, d *index.Document) string {
	return cfg.Rules.FilePrefix + strings.ReplaceAll(d.ID(), "/", "--") + ".md"
}

func pendingFor(cfg *config.Config, x *index.Index, docID string) []engine.DecisionRow {
	var out []engine.DecisionRow
	for _, r := range engine.List(cfg, x, engine.Filter{Statuses: []string{"pending"}, Scope: docID}) {
		out = append(out, r)
	}
	return out
}

// RenderRule renders the rule of a marker document.
func RenderRule(cfg *config.Config, x *index.Index, d *index.Document) string {
	r := cfg.Rules
	code := gitx.ExpandAll(d.Header.Items("code"))
	var out []string
	if len(code) > 0 && !(len(code) == 1 && code[0] == r.StartupGlob) {
		paths, _ := json.Marshal(code)
		out = append(out, "---", "paths: "+string(paths), "---")
	}
	out = append(out, fmt.Sprintf("# %s — %s", d.ID(), d.Title()))
	label := strings.ToUpper(d.Type()[:1]) + d.Type()[1:]
	out = append(out, fmt.Sprintf("%s: %s. Read it before modifying this code.", label, d.Rel))
	if r.IncludePending {
		if pending := pendingFor(cfg, x, d.ID()); len(pending) > 0 {
			out = append(out, "Pending on this scope (the target; the spec describes the code as it is):")
			for _, p := range pending {
				out = append(out, fmt.Sprintf("- %s %s · %s — %s", p.ID, p.Status, p.Priority, p.Title))
			}
		}
	}
	if r.IncludeRelated {
		if rel := refs.Related(cfg, d); len(rel) > 0 {
			out = append(out, "Related: "+strings.Join(rel, ", "))
		}
	}
	out = append(out, "After a change: spec sections, `kd decision implement <id> --in <doc>#<key>` or `kd spec record`, `kd check`, one commit.")
	if d.Type() != "spec" && r.InlineConventions && d.HasHistory() {
		body := d.Lines[d.BodyStart():d.History.Heading]
		if len(body) <= r.InlineMaxLines {
			out = append(out, "")
			out = append(out, body...)
		}
	}
	return strings.TrimRight(strings.Join(out, "\n"), "\n") + "\n"
}

// ExpectedRules returns rule file name -> content.
func ExpectedRules(cfg *config.Config, x *index.Index) map[string]string {
	out := map[string]string{}
	for _, d := range x.Docs {
		if d.Header != nil && cfg.IsMarkerType(d.Type()) && len(d.Header.Items("code")) > 0 {
			out[RuleFileName(cfg, d)] = RenderRule(cfg, x, d)
		}
	}
	return out
}

// SyncRules writes changed rules and removes stale ones (prefixed files only).
func SyncRules(cfg *config.Config, x *index.Index) ([]engine.Change, error) {
	if !cfg.Integration.Claude {
		return nil, nil
	}
	want := ExpectedRules(cfg, x)
	dir := cfg.RulesDir()
	have := map[string]string{}
	if entries, err := os.ReadDir(dir); err == nil {
		for _, e := range entries {
			if !e.IsDir() && strings.HasPrefix(e.Name(), cfg.Rules.FilePrefix) && strings.HasSuffix(e.Name(), ".md") {
				b, _ := os.ReadFile(filepath.Join(dir, e.Name()))
				have[e.Name()] = strings.ReplaceAll(string(b), "\r\n", "\n")
			}
		}
	}
	var changes []engine.Change
	var names []string
	for n := range want {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if have[n] == want[n] {
			continue
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return changes, err
		}
		if err := os.WriteFile(filepath.Join(dir, n), []byte(want[n]), 0o644); err != nil {
			return changes, err
		}
		changes = append(changes, engine.Change{Action: "written", Path: cfg.Rel(filepath.Join(dir, n))})
	}
	var stale []string
	for n := range have {
		if _, ok := want[n]; !ok {
			stale = append(stale, n)
		}
	}
	sort.Strings(stale)
	for _, n := range stale {
		if err := os.Remove(filepath.Join(dir, n)); err != nil {
			return changes, err
		}
		changes = append(changes, engine.Change{Action: "removed", Path: cfg.Rel(filepath.Join(dir, n))})
	}
	return changes, nil
}
