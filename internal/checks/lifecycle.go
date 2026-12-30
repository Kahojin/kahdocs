package checks

import (
	"strings"

	"github.com/kahojin/kahdocs/internal/config"
	"github.com/kahojin/kahdocs/internal/gitx"
	"github.com/kahojin/kahdocs/internal/index"
)

// ApprovedByTrailer is the commit trailer naming who approved consent transitions.
const ApprovedByTrailer = "Approved-by"

func (r *run) parseBlobs(blobs map[string][]byte) map[string]*index.Document {
	out := map[string]*index.Document{}
	for spec, data := range blobs {
		_, path, _ := strings.Cut(spec, ":")
		d := index.Parse(r.cfg, r.cfg.Abs(path), path, string(data))
		if d != nil && d.Header != nil && d.ID() != "" {
			out[d.ID()] = d
		}
	}
	return out
}

func (r *run) decisionDirRel() string { return r.cfg.Rel(r.cfg.DecisionDir()) }

// lifecycleWorkingTree compares the working tree with HEAD.
func (r *run) lifecycleWorkingTree() {
	if !r.head {
		r.compare(map[string]*index.Document{}, r.current(), "", nil)
		return
	}
	var specs []string
	for _, p := range gitx.LsTree(r.cfg.Root, "HEAD", r.decisionDirRel()) {
		if strings.HasSuffix(p, ".md") {
			specs = append(specs, "HEAD:"+p)
		}
	}
	blobs, err := gitx.CatFiles(r.cfg.Root, specs)
	if err != nil {
		r.add(Error, r.decisionDirRel(), 0, "git", "cannot read HEAD: %v", err)
		return
	}
	r.compare(r.parseBlobs(blobs), r.current(), "", nil)
}

func (r *run) current() map[string]*index.Document {
	out := map[string]*index.Document{}
	for _, d := range r.x.Decisions() {
		if d.Header != nil && d.ID() != "" {
			out[d.ID()] = d
		}
	}
	return out
}

// lifecycleRange checks every commit between the merge-base with base and HEAD.
func (r *run) lifecycleRange(base string) error {
	root := r.cfg.Root
	if _, err := gitx.RevParse(root, base); err != nil {
		return err
	}
	mb, err := gitx.MergeBase(root, base, "HEAD")
	if err != nil {
		return err
	}
	commits, err := gitx.Log(root, mb, "HEAD", []string{r.decisionDirRel()})
	if err != nil {
		return err
	}
	for _, c := range commits {
		var before, after []string
		for _, f := range c.Files {
			if strings.HasSuffix(f, ".md") {
				before = append(before, c.Hash+"^:"+f)
				after = append(after, c.Hash+":"+f)
			}
		}
		b, err := gitx.CatFiles(root, before)
		if err != nil {
			return err
		}
		a, err := gitx.CatFiles(root, after)
		if err != nil {
			return err
		}
		commit := c
		r.compare(r.parseBlobs(b), r.parseBlobs(a), c.Hash[:7]+": ", &commit)
	}
	return nil
}

// compare checks the lifecycle rules between two states of the decisions. With a commit, consent
// transitions must carry an Approved-by trailer naming the decision.
func (r *run) compare(before, after map[string]*index.Document, label string, commit *gitx.Commit) {
	dc := r.cfg.Decision
	frozenIdx := r.cfg.StatusIndex(dc.FrozenFrom)
	for id, d := range after {
		h := d.Header
		st := h.Text("status")
		line := func(k string) int { return h.Lines[k] + 1 }
		old, existed := before[id]
		if !existed {
			migrated := false
			for _, alias := range h.Items("aliases") {
				if _, ok := before[alias]; ok {
					migrated = true // the migration step itself: the id changed, the decision did not
				}
			}
			if migrated {
				continue
			}
			// created and moved on before any commit: only through kd, which records the approval
			if !config.Has(dc.InitialStatuses, st) {
				if h.Text("approved_by") == "" {
					r.add(Error, d.Rel, line("status"), "lifecycle.initial", "%sa new decision starts in %v, not '%s' (no approval recorded)", label, dc.InitialStatuses, st)
				} else if commit != nil && !approvedIn(*commit, id) {
					r.add(Error, d.Rel, line("status"), "lifecycle.consent", "%s'%s' committed without an `%s: … (%s)` trailer", label, st, ApprovedByTrailer, id)
				}
			}
			continue
		}
		oh := old.Header
		oldSt := oh.Text("status")
		if oldSt != st {
			if !config.Has(dc.Transitions[oldSt], st) {
				r.add(Error, d.Rel, line("status"), "lifecycle.transition", "%stransition '%s' -> '%s' is not allowed (allowed: %v)", label, oldSt, st, dc.Transitions[oldSt])
			}
			if commit != nil && config.Has(dc.ConsentRequired, st) && !approvedIn(*commit, id) {
				r.add(Error, d.Rel, line("status"), "lifecycle.consent", "%s'%s' -> '%s' committed without an `%s: … (%s)` trailer", label, oldSt, st, ApprovedByTrailer, id)
			}
		}
		frozen := frozenIdx >= 0 && r.cfg.StatusIndex(oldSt) >= frozenIdx
		keys := map[string]bool{}
		for _, k := range oh.Order {
			keys[k] = true
		}
		for _, k := range h.Order {
			keys[k] = true
		}
		for k := range keys {
			if oh.Text(k) == h.Text(k) {
				continue
			}
			switch {
			case config.Has(dc.ImmutableFields, k):
				r.add(Error, d.Rel, line(k), "lifecycle.immutable", "%sfield '%s' never changes", label, k)
			case frozen && !config.Has(dc.MutableFields, k):
				r.add(Error, d.Rel, line(k), "lifecycle.frozen", "%sfield '%s' is frozen since status '%s'", label, k, oldSt)
			}
		}
		if frozen && body(old) != body(d) {
			r.add(Error, d.Rel, 0, "lifecycle.frozen-body", "%sbody is frozen since status '%s': write a new decision instead", label, oldSt)
		}
	}
}

func approvedIn(c gitx.Commit, id string) bool {
	for _, v := range gitx.Trailers(c.Message, ApprovedByTrailer) {
		for _, f := range strings.FieldsFunc(v, func(r rune) bool { return r == ' ' || r == '(' || r == ')' || r == ',' }) {
			if f == id {
				return true
			}
		}
	}
	return false
}

func body(d *index.Document) string {
	var lines []string
	for _, l := range d.Lines[d.BodyStart():] {
		lines = append(lines, strings.TrimRight(l, " \t"))
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}
