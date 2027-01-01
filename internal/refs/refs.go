package refs

import (
	"bytes"
	"os"
	"sort"
	"strings"

	"github.com/kahojin/kahdocs/internal/config"
	"github.com/kahojin/kahdocs/internal/gitx"
	"github.com/kahojin/kahdocs/internal/glob"
	"github.com/kahojin/kahdocs/internal/index"
)

// MaxBytes is the size above which a code file is not scanned.
const MaxBytes = 1_000_000

// CodeFiles lists tracked files outside the docs root, the rules folder and .kahdocs,
// minus [refs].scan_exclude.
func CodeFiles(cfg *config.Config) []string {
	skip := []string{cfg.DocsRootRel() + "/", strings.Trim(cfg.Rules.OutputDir, "/") + "/", config.Dir + "/"}
	var out []string
	for _, rel := range gitx.LsFiles(cfg.Root) {
		excluded := false
		for _, s := range skip {
			if strings.HasPrefix(rel, s) {
				excluded = true
			}
		}
		if excluded || glob.Any(cfg.Refs.ScanExclude, rel) {
			continue
		}
		out = append(out, rel)
	}
	return out
}

// Scan returns the references of every document body and of tracked code, minus the decision
// and TODO references listed in .kahdocs/ignore.toml for their file.
func Scan(cfg *config.Config, x *index.Index, withCode bool) []Ref {
	all := scan(cfg, x, withCode)
	ignored := ignoredSet(cfg)
	if len(ignored) == 0 {
		return all
	}
	out := all[:0]
	for _, r := range all {
		if (r.Kind == KindDecision || r.Kind == KindTodo) && ignored[ignoreKey(r.Rel, r.Target)] {
			continue
		}
		out = append(out, r)
	}
	return out
}

func scan(cfg *config.Config, x *index.Index, withCode bool) []Ref {
	var out []Ref
	for _, d := range x.Docs {
		if d.Header == nil {
			continue
		}
		for _, l := range body(d) {
			ScanLine(cfg, l.Text, d.Rel, l.Index, true, &out)
		}
	}
	if !withCode {
		return out
	}
	for _, rel := range CodeFiles(cfg) {
		data, err := os.ReadFile(cfg.Abs(rel))
		if err != nil || len(data) > MaxBytes {
			continue
		}
		head := data
		if len(head) > 8192 {
			head = head[:8192]
		}
		if bytes.IndexByte(head, 0) >= 0 {
			continue // binary
		}
		text := strings.ReplaceAll(string(data), "\r\n", "\n")
		if !strings.Contains(text, cfg.Decision.IDPrefix) && !strings.Contains(text, cfg.Refs.SpecPrefix) {
			continue
		}
		for i, line := range strings.Split(text, "\n") {
			ScanLine(cfg, line, rel, i, false, &out)
		}
	}
	return out
}

// Related returns the doc ids a document references (spec:<id>), itself excluded.
func Related(cfg *config.Config, d *index.Document) []string {
	var found []Ref
	for _, l := range body(d) {
		ScanLine(cfg, l.Text, d.Rel, l.Index, true, &found)
	}
	seen := map[string]bool{}
	var out []string
	for _, r := range found {
		if r.Kind == KindSpec && r.Target != d.ID() && !seen[r.Target] {
			seen[r.Target] = true
			out = append(out, r.Target)
		}
	}
	sort.Strings(out)
	return out
}

// body returns the scannable lines of a document: markers and history entries are left out,
// their decision ids are checked by the marker and history checks.
func body(d *index.Document) []Line {
	skip := map[int]bool{}
	for _, m := range d.Markers {
		skip[m.Line] = true
	}
	for _, l := range d.History.Lines {
		skip[l] = true
	}
	var out []Line
	for _, l := range DocLines(d.Lines, d.BodyStart()) {
		if !skip[l.Index] {
			out = append(out, l)
		}
	}
	return out
}
