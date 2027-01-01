// Package checks runs every coherence check. Checks never write.
package checks

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/kahojin/kahdocs/internal/config"
	"github.com/kahojin/kahdocs/internal/decisions"
	"github.com/kahojin/kahdocs/internal/engine"
	"github.com/kahojin/kahdocs/internal/gitx"
	"github.com/kahojin/kahdocs/internal/history"
	"github.com/kahojin/kahdocs/internal/index"
	"github.com/kahojin/kahdocs/internal/integrate"
	"github.com/kahojin/kahdocs/internal/refs"
	"github.com/kahojin/kahdocs/internal/version"
)

// Levels.
const (
	Error   = "error"
	Warning = "warning"
)

// Finding is one problem.
type Finding struct {
	Level string `json:"level"`
	File  string `json:"file"`
	Line  int    `json:"line,omitempty"` // 1-based, 0 = whole file
	Code  string `json:"code"`
	Msg   string `json:"message"`
}

// Options of a run.
type Options struct {
	Base string // revision: check every commit since the merge-base, plus the working tree
}

// Result of a run.
type Result struct {
	Base     string    `json:"base,omitempty"`
	Docs     int       `json:"documents"`
	Errors   int       `json:"errors"`
	Warnings int       `json:"warnings"`
	Findings []Finding `json:"findings"`
}

type run struct {
	cfg  *config.Config
	x    *index.Index
	out  []Finding
	head bool
}

func (r *run) add(level, file string, line int, code, format string, args ...any) {
	r.out = append(r.out, Finding{Level: level, File: file, Line: line, Code: code, Msg: fmt.Sprintf(format, args...)})
}

// Run executes all checks.
func Run(cfg *config.Config, opts Options) (Result, error) {
	x, err := index.Build(cfg)
	if err != nil {
		return Result{}, err
	}
	r := &run{cfg: cfg, x: x, head: gitx.HasHead(cfg.Root)}
	all := refs.Scan(cfg, x, true)
	r.headers()
	r.markerDocs()
	r.decisions()
	r.lifecycleWorkingTree()
	if opts.Base != "" {
		if err := r.lifecycleRange(opts.Base); err != nil {
			return Result{}, err
		}
	}
	r.references(all)
	r.warnings()
	order := map[string]int{Error: 0, Warning: 1}
	sort.SliceStable(r.out, func(i, j int) bool {
		a, b := r.out[i], r.out[j]
		if order[a.Level] != order[b.Level] {
			return order[a.Level] < order[b.Level]
		}
		if a.File != b.File {
			return a.File < b.File
		}
		return a.Line < b.Line
	})
	res := Result{Base: opts.Base, Docs: len(x.Docs), Findings: r.out}
	if res.Findings == nil {
		res.Findings = []Finding{}
	}
	for _, f := range r.out {
		if f.Level == Error {
			res.Errors++
		} else {
			res.Warnings++
		}
	}
	return res, nil
}

// ── headers ───────────────────────────────────────────────────────────────

func (r *run) headers() {
	cfg := r.cfg
	decisionType := cfg.MustDecisionType()
	for _, d := range r.x.Docs {
		for _, is := range d.Issues {
			r.add(Error, d.Rel, is.Line+1, "syntax", "%s", is.Msg)
		}
		h := d.Header
		if h == nil {
			continue
		}
		t, ok := cfg.Types[d.Type()]
		if !ok {
			r.add(Error, d.Rel, h.Lines["type"]+1, "header.type", "unknown type '%s'", d.Type())
			continue
		}
		required := append(append([]string{}, cfg.Header.CommonRequired...), t.Required...)
		allowed := map[string]bool{}
		for _, k := range append(append([]string{}, required...), t.Optional...) {
			allowed[k] = true
		}
		for _, k := range required {
			if h.Text(k) == "" {
				r.add(Error, d.Rel, h.Lines[k]+1, "header.required", "missing required field '%s'", k)
			}
		}
		for _, k := range h.Order {
			if !allowed[k] {
				r.add(Error, d.Rel, h.Lines[k]+1, "header.undeclared", "field '%s' is not declared for type '%s'", k, d.Type())
			}
		}
		if d.Type() == decisionType {
			if d.ID() != "" && !cfg.Rx.DecisionID.MatchString(d.ID()) {
				r.add(Error, d.Rel, h.Lines["id"]+1, "header.id", "invalid decision id '%s'", d.ID())
			}
			continue // location checked with the lifecycle
		}
		if rx := cfg.Rx.TypeID[d.Type()]; rx != nil && d.ID() != "" && !rx.MatchString(d.ID()) {
			r.add(Error, d.Rel, h.Lines["id"]+1, "header.id", "id '%s' does not match %s", d.ID(), t.IDPattern)
		}
		if folder := cfg.TypeFolder(d.Type()); folder != "" {
			rel, err := filepath.Rel(folder, d.Path)
			if err != nil || strings.HasPrefix(rel, "..") {
				r.add(Error, d.Rel, 0, "location", "a '%s' must live under %s/", d.Type(), cfg.Rel(folder))
			} else if t.PathMirrorsID && d.ID() != "" {
				flat := filepath.Join(folder, filepath.FromSlash(d.ID())+".md")
				nested := filepath.Join(folder, filepath.FromSlash(d.ID()), "README.md")
				if p := filepath.Clean(d.Path); p != flat && p != nested {
					r.add(Error, d.Rel, 0, "location", "path must be %s.md or %s/README.md under %s/", d.ID(), d.ID(), cfg.Rel(folder))
				}
			}
		}
	}
	// duplicate ids (aliases of decisions included)
	owners := map[string][]*index.Document{}
	for _, d := range r.x.Docs {
		if d.ID() == "" {
			continue
		}
		owners[d.ID()] = append(owners[d.ID()], d)
		if d.Type() == decisionType {
			for _, a := range d.Header.Items("aliases") {
				owners[a] = append(owners[a], d)
			}
		}
	}
	for id, docs := range owners {
		if len(docs) < 2 {
			continue
		}
		var paths []string
		for _, d := range docs {
			paths = append(paths, d.Rel)
		}
		hint := ""
		if docs[0].Type() == decisionType {
			hint = " — probable merge conflict (a status move merged with an edit): keep one file"
		}
		for _, d := range docs {
			r.add(Error, d.Rel, 0, "duplicate-id", "id '%s' is used by %s%s", id, strings.Join(paths, ", "), hint)
		}
	}
	for _, rel := range r.x.Unheaded {
		r.add(Warning, rel, 0, "no-front-matter", "markdown file without front-matter: not a document")
	}
}

// ── markers and history ───────────────────────────────────────────────────

func (r *run) statuses() map[string]string {
	out := map[string]string{}
	for _, d := range r.x.Decisions() {
		if d.Header == nil {
			continue
		}
		out[d.ID()] = d.Header.Text("status")
		for _, a := range d.Header.Items("aliases") {
			if _, taken := out[a]; !taken {
				out[a] = d.Header.Text("status")
			}
		}
	}
	return out
}

func (r *run) markerDocs() {
	cfg := r.cfg
	status := r.statuses()
	for _, d := range r.x.Docs {
		if d.Header == nil || !cfg.IsMarkerType(d.Type()) {
			continue
		}
		if !d.HasHistory() {
			r.add(Error, d.Rel, 0, "history.missing", "missing '%s' section", cfg.History.Heading)
			continue
		}
		for _, m := range d.Markers {
			if m.Line >= d.History.Heading {
				r.add(Error, d.Rel, m.Line+1, "marker.position", "markers must stand before the history section")
			}
		}
		st, issues := history.Replay(d.History)
		for _, is := range issues {
			r.add(Error, d.Rel, is.Line+1, "history.replay", "%s (concurrent edits merged? fix the entries, then kd spec record)", is.Msg)
		}
		ops, reused := history.Diff(st, d.Markers)
		for _, key := range reused {
			r.add(Error, d.Rel, 0, "marker.retired", "marker key '%s' was retired and cannot be reused", key)
		}
		if len(ops) > 0 {
			var parts []string
			for _, op := range ops {
				parts = append(parts, op.Kind+" "+op.Key)
			}
			r.add(Error, d.Rel, 0, "marker.unrecorded", "markers differ from history (%s): run `kd spec record %s`", strings.Join(parts, "; "), d.ID())
		} else {
			for _, m := range d.Markers {
				if want, ok := st.Dates[m.Key]; ok && m.Date != want {
					r.add(Error, d.Rel, m.Line+1, "marker.date", "marker '%s' is stamped '%s', history says %s: run `kd spec record %s`", m.Key, m.Date, want, d.ID())
				}
			}
		}
		for _, m := range d.Markers {
			for _, id := range m.IDs {
				s, ok := status[id]
				switch {
				case !ok:
					r.add(Error, d.Rel, m.Line+1, "marker.unknown", "marker '%s' cites unknown decision %s", m.Key, id)
				case !config.Has(cfg.Decision.CitedByDocs, s):
					r.add(Error, d.Rel, m.Line+1, "marker.citable", "marker '%s' cites %s with status '%s' (citable: %v)", m.Key, id, s, cfg.Decision.CitedByDocs)
				}
			}
		}
	}
}

// ── decisions ─────────────────────────────────────────────────────────────

func (r *run) decisions() {
	cfg, dc := r.cfg, r.cfg.Decision
	byID := map[string]*index.Document{}
	for _, d := range r.x.Decisions() {
		if d.Header != nil {
			byID[d.ID()] = d
		}
	}
	docIDs := map[string]bool{}
	for _, d := range r.x.Docs {
		docIDs[d.ID()] = true
	}
	for _, d := range r.x.Decisions() {
		h := d.Header
		if h == nil || !cfg.Rx.DecisionID.MatchString(d.ID()) {
			continue
		}
		line := func(k string) int { return h.Lines[k] + 1 }
		st := h.Text("status")
		if cfg.StatusIndex(st) < 0 {
			r.add(Error, d.Rel, line("status"), "decision.status", "unknown status '%s'", st)
			continue
		}
		if p := h.Text("priority"); p != "" && !config.Has(dc.Priorities, p) {
			r.add(Error, d.Rel, line("priority"), "decision.priority", "unknown priority '%s'", p)
		}
		for _, k := range []string{"created", "status_at", "implemented_at", "approved_at", "audited"} {
			if v := h.Text(k); v != "" {
				if _, err := cfg.ParseInstant(v); err != nil {
					r.add(Error, d.Rel, line(k), "decision.timestamp", "%s: %v", k, err)
				}
			}
		}
		if st == dc.FrozenFrom && h.Text("implemented_at") == "" {
			r.add(Error, d.Rel, line("status"), "decision.implemented-at", "implemented decision without implemented_at")
		}
		if config.Has(dc.ConsentRequired, st) && h.Text("approved_by") == "" {
			r.add(Error, d.Rel, line("status"), "decision.approval", "status '%s' requires approved_by: use `kd decision accept|supersede|revoke`", st)
		}
		if created, err := cfg.ParseInstant(h.Text("created")); err == nil {
			want := decisions.Dir(cfg, st, created)
			if filepath.Dir(filepath.Clean(d.Path)) != want {
				r.add(Error, d.Rel, 0, "decision.location", "status '%s': file must be in %s/ (a status edited by hand, or a move lost in a merge)", st, cfg.Rel(want))
			}
			if prefix := decisions.FilePrefix(cfg, created, d.ID()); !strings.HasPrefix(filepath.Base(d.Path), prefix) {
				r.add(Error, d.Rel, 0, "decision.filename", "file name must start with %s", prefix)
			}
		}
		// supersession links, both directions
		for _, other := range h.Items("superseded_by") {
			o, ok := byID[other]
			if !ok {
				r.add(Error, d.Rel, line("superseded_by"), "decision.supersession", "superseded_by: unknown decision %s", other)
			} else if !config.Has(o.Header.Items("supersedes"), d.ID()) {
				r.add(Error, d.Rel, line("superseded_by"), "decision.supersession", "%s does not list %s in supersedes", other, d.ID())
			}
		}
		if st == "superseded" && len(h.Items("superseded_by")) == 0 {
			r.add(Error, d.Rel, line("status"), "decision.supersession", "superseded decision without superseded_by")
		}
		for _, oldID := range h.Items("supersedes") {
			old, ok := byID[oldID]
			if !ok {
				r.add(Error, d.Rel, line("supersedes"), "decision.supersession", "supersedes: unknown decision %s", oldID)
				continue
			}
			oldSt := old.Header.Text("status")
			if oldSt == "superseded" {
				if !config.Has(old.Header.Items("superseded_by"), d.ID()) {
					r.add(Error, d.Rel, line("supersedes"), "decision.supersession", "%s is superseded but does not list %s in superseded_by", oldID, d.ID())
				}
				continue
			}
			due := st == dc.FrozenFrom || (st == "accepted" && config.Has(dc.Pending, oldSt))
			if due {
				r.add(Error, d.Rel, line("supersedes"), "decision.supersession", "%s ('%s') must now be 'superseded' with superseded_by %s", oldID, oldSt, d.ID())
			}
		}
		for _, t := range h.Items("targets") {
			if !docIDs[t] {
				r.add(Warning, d.Rel, line("targets"), "decision.target", "target '%s' does not exist yet", t)
			}
		}
	}
}

// ── references ────────────────────────────────────────────────────────────

func (r *run) references(all []refs.Ref) {
	docs := r.x.ByID()
	status := r.statuses()
	for _, ref := range all {
		level := Warning
		if ref.InDoc {
			level = Error
		}
		switch ref.Kind {
		case refs.KindSpec:
			target := docs[ref.Target]
			if len(target) == 0 {
				r.add(level, ref.Rel, ref.Line+1, "ref.broken", "broken reference: no document '%s'", ref.Target)
				continue
			}
			if ref.Key != "" {
				found := false
				for _, m := range target[0].Markers {
					if m.Key == ref.Key {
						found = true
					}
				}
				if !found {
					r.add(level, ref.Rel, ref.Line+1, "ref.broken", "broken reference: no key '%s' in '%s'", ref.Key, ref.Target)
				}
			}
		case refs.KindDecision:
			if _, ok := status[ref.Target]; !ok {
				r.add(level, ref.Rel, ref.Line+1, "ref.unknown-decision", "unknown decision %s", ref.Target)
			}
		case refs.KindTodo:
			s, ok := status[ref.Target]
			if !ok {
				r.add(level, ref.Rel, ref.Line+1, "ref.unknown-decision", "TODO cites unknown decision %s", ref.Target)
			} else if !config.Has(r.cfg.Decision.Pending, s) {
				r.add(Warning, ref.Rel, ref.Line+1, "todo.stale", "stale TODO: %s is '%s'", ref.Target, s)
			}
		}
	}
}

// ── warnings ──────────────────────────────────────────────────────────────

func (r *run) warnings() {
	cfg := r.cfg
	// drift: covered files committed after the commit of the newest history entry
	if r.head {
		// the commit installing kd may rewrite every history line (migration): blame looks through it
		ignore := gitx.AddedBy(cfg.Root, config.Dir+"/"+config.File)
		for _, d := range r.x.Docs {
			if d.Header == nil || !cfg.Types[d.Type()].Drift || !d.HasHistory() || len(d.History.Entries) == 0 {
				continue
			}
			code := d.Header.Items("code")
			if len(code) == 0 {
				continue
			}
			// sync point: the commit of the newest committed history entry
			chrono := history.Chronological(d.History)
			commit := ""
			for i := len(chrono) - 1; i >= 0 && commit == ""; i-- {
				c, err := gitx.BlameLine(cfg.Root, d.Rel, chrono[i].Line+1, ignore...)
				if err == nil && c != gitx.ZeroCommit {
					commit = c
				}
			}
			if commit == "" {
				continue // no history entry committed yet
			}
			var changed []string
			for _, f := range gitx.ChangedSince(cfg.Root, commit, gitx.Pathspecs(code, cfg.Code.Exclude), ignore...) {
				if f != d.Rel {
					changed = append(changed, f)
				}
			}
			if len(changed) > 0 {
				sample := strings.Join(first(changed, 3), ", ")
				if len(changed) > 3 {
					sample += " …"
				}
				r.add(Warning, d.Rel, 0, "drift", "drift: %d covered file(s) changed since the last history entry (%s): update the spec, or `kd spec verify %s`", len(changed), sample, d.ID())
			}
		}
	}
	// impact: a referenced doc changed its links after this doc's last sync point
	states := map[string]history.State{}
	for _, d := range r.x.Docs {
		if d.HasHistory() {
			st, _ := history.Replay(d.History)
			states[d.ID()] = st
		}
	}
	for _, d := range r.x.Docs {
		if d.Header == nil || !cfg.IsMarkerType(d.Type()) {
			continue
		}
		mine := states[d.ID()].LastSync
		for _, other := range refs.Related(cfg, d) {
			if o := states[other].LastChange; o != "" && o > mine {
				r.add(Warning, d.Rel, 0, "impact", "impact: '%s' changed its links on %s, after this doc's last history entry", other, o)
			}
		}
	}
	// orphans, audit
	cited := map[string]bool{}
	for _, d := range r.x.Docs {
		for _, m := range d.Markers {
			for _, id := range m.IDs {
				cited[id] = true
			}
		}
	}
	now := cfg.NowMinute()
	for _, d := range r.x.Decisions() {
		h := d.Header
		if h == nil {
			continue
		}
		st := h.Text("status")
		if config.Has(cfg.Decision.CitedByDocs, st) && !cited[d.ID()] {
			r.add(Warning, d.Rel, 0, "orphan", "orphan: %s is '%s' but cited by no marker", d.ID(), st)
		}
		if config.Has(cfg.Audit.ReviewStatuses, st) {
			ref := h.Text("audited")
			if ref == "" {
				ref = h.Text("status_at")
			}
			if t, err := cfg.ParseInstant(ref); err == nil {
				if age := int(now.Sub(t).Hours() / 24); age > cfg.Audit.ReviewAfterDays {
					r.add(Warning, d.Rel, 0, "audit", "audit: %s not audited for %d days (limit %d)", d.ID(), age, cfg.Audit.ReviewAfterDays)
				}
			}
		}
	}
	// size
	if limit := cfg.Budget.SpecLinesWarn; limit > 0 {
		for _, d := range r.x.Docs {
			if d.Header != nil && cfg.Types[d.Type()].Drift && len(d.Lines) > limit {
				r.add(Warning, d.Rel, 0, "size", "%d lines (warn above %d): consider splitting", len(d.Lines), limit)
			}
		}
	}
	switch {
	case cfg.KdVersion == "":
		r.add(Warning, config.Dir+"/"+config.File, 0, "version.pin", "no kd_version: the launcher .kahdocs/kd cannot pick a version — run `kd pin`")
	case cfg.KdVersion != version.Release():
		r.add(Warning, config.Dir+"/"+config.File, 0, "version.pin", "the project pins kd %s, this is kd %s: run `.kahdocs/kd`, or `kd pin` to move the project", cfg.KdVersion, version.Version)
	}
	if cfg.Integration.Claude {
		if missing := integrate.ConsentRulesMissing(cfg); len(missing) > 0 {
			r.add(Warning, ".claude/settings.json", 0, "consent-rules", "consent commands not gated (%s): run `kd sync`", strings.Join(missing, ", "))
		}
	}
	r.ignores()
	for _, dir := range engine.EmptyDirs(cfg) {
		r.add(Warning, dir, 0, "empty-dir", "empty decision folder: `kd clean --empty`")
	}
}

func first(s []string, n int) []string {
	if len(s) < n {
		return s
	}
	return s[:n]
}

// ignores reports an unreadable ignore list and entries that no longer match their file.
func (r *run) ignores() {
	cfg := r.cfg
	rel := config.Dir + "/" + refs.IgnoreFile
	list, err := refs.LoadIgnores(cfg)
	if err != nil {
		r.add(Error, rel, 0, "ignore.invalid", "%v (the file is written by `kd ignore`)", err)
		return
	}
	tracked := map[string]bool{}
	if len(list) > 0 {
		for _, f := range gitx.LsFiles(cfg.Root) {
			tracked[f] = true
		}
	}
	for _, ig := range list {
		ids, err := refs.FileDecisionIDs(cfg, ig.File)
		if !tracked[ig.File] || err != nil {
			r.add(Warning, rel, 0, "ignore.stale", "%s in %s: the file is gone or untracked — `kd ignore --remove %s %s`", ig.ID, ig.File, ig.ID, ig.File)
			continue
		}
		if !ids[ig.ID] {
			r.add(Warning, rel, 0, "ignore.stale", "%s no longer appears in %s — `kd ignore --remove %s %s`", ig.ID, ig.File, ig.ID, ig.File)
		}
	}
}
