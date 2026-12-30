package engine

import (
	"sort"
	"strings"

	"github.com/kahojin/kahdocs/internal/config"
	"github.com/kahojin/kahdocs/internal/index"
)

// DecisionRow is a decision as listed by kd.
type DecisionRow struct {
	ID       string   `json:"id"`
	Status   string   `json:"status"`
	Priority string   `json:"priority"`
	Title    string   `json:"title"`
	Targets  []string `json:"targets,omitempty"`
	Plan     string   `json:"plan,omitempty"`
	File     string   `json:"file"`
}

// Row converts a decision document.
func Row(d *index.Document) DecisionRow {
	h := d.Header
	return DecisionRow{ID: d.ID(), Status: h.Text("status"), Priority: h.Text("priority"), Title: d.Title(),
		Targets: h.Items("targets"), Plan: h.Text("plan"), File: d.Rel}
}

// InScope reports whether a target id and a doc id overlap (same id, parent or child).
func InScope(target, docID string) bool {
	return target == docID || strings.HasPrefix(target, docID+"/") || strings.HasPrefix(docID, target+"/")
}

// Filter selects decisions.
type Filter struct {
	Statuses []string // "pending" expands to [decision].pending
	Scope    string
	Plan     string
	Priority string
}

// List returns the decisions matching f, by priority, status order, id.
func List(cfg *config.Config, x *index.Index, f Filter) []DecisionRow {
	var statuses []string
	for _, s := range f.Statuses {
		if s == "pending" {
			statuses = append(statuses, cfg.Decision.Pending...)
		} else {
			statuses = append(statuses, s)
		}
	}
	var rows []DecisionRow
	for _, d := range x.Decisions() {
		if d.Header == nil {
			continue
		}
		r := Row(d)
		if len(statuses) > 0 && !config.Has(statuses, r.Status) {
			continue
		}
		if f.Plan != "" && r.Plan != f.Plan {
			continue
		}
		if f.Priority != "" && r.Priority != f.Priority {
			continue
		}
		if f.Scope != "" {
			in := false
			for _, t := range r.Targets {
				if InScope(t, f.Scope) {
					in = true
				}
			}
			if !in {
				continue
			}
		}
		rows = append(rows, r)
	}
	rank := func(list []string, v string) int {
		for i, x := range list {
			if x == v {
				return i
			}
		}
		return len(list)
	}
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if pa, pb := rank(cfg.Decision.Priorities, a.Priority), rank(cfg.Decision.Priorities, b.Priority); pa != pb {
			return pa < pb
		}
		if sa, sb := cfg.StatusIndex(a.Status), cfg.StatusIndex(b.Status); sa != sb {
			return sa < sb
		}
		return a.File < b.File
	})
	return rows
}

// Citation is a section citing a decision.
type Citation struct {
	Doc  string `json:"doc"`
	Key  string `json:"key"`
	File string `json:"file"`
	Line int    `json:"line"`
}

// DecisionView is the detail of a decision.
type DecisionView struct {
	DecisionRow
	Header     map[string]string `json:"header"`
	CitedBy    []Citation        `json:"cited_by"`
	ReplacedBy []string          `json:"replaced_by,omitempty"`
}

// Show returns a decision with the sections citing it.
func (e *Engine) Show(id string) (DecisionView, error) {
	d, err := e.Decision(id)
	if err != nil {
		return DecisionView{}, err
	}
	v := DecisionView{DecisionRow: Row(d), Header: map[string]string{}, CitedBy: []Citation{}}
	for _, k := range d.Header.Order {
		v.Header[k] = d.Header.Text(k)
	}
	for doc, idx := range e.citations(d.ID()) {
		for _, i := range idx {
			m := doc.Markers[i]
			v.CitedBy = append(v.CitedBy, Citation{doc.ID(), m.Key, doc.Rel, m.Line + 1})
		}
	}
	sort.Slice(v.CitedBy, func(i, j int) bool {
		return v.CitedBy[i].File < v.CitedBy[j].File || (v.CitedBy[i].File == v.CitedBy[j].File && v.CitedBy[i].Line < v.CitedBy[j].Line)
	})
	v.ReplacedBy = e.replacements(d.ID())
	return v, nil
}
