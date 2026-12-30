package engine

import (
	"fmt"
	"strings"

	"github.com/kahojin/kahdocs/internal/history"
	"github.com/kahojin/kahdocs/internal/index"
	"github.com/kahojin/kahdocs/internal/markers"
)

// RecordResult describes a history entry written (or not) by Record.
type RecordResult struct {
	Doc   string `json:"doc"`
	File  string `json:"file"`
	Entry string `json:"entry,omitempty"`
	Note  string `json:"note,omitempty"`
}

func (e *Engine) markerDoc(id string) (*index.Document, error) {
	d := e.X.Get(id)
	if d == nil {
		return nil, refuse("no document '%s'", id)
	}
	if !e.Cfg.IsMarkerType(d.Type()) {
		return nil, refuse("'%s' is a '%s': no markers or history", id, d.Type())
	}
	return d, nil
}

// prepare validates a marker document and replays its history.
func (e *Engine) prepare(d *index.Document) (history.State, error) {
	if len(d.Issues) > 0 {
		return history.State{}, refuse("%s:%d: %s — fix it first", d.Rel, d.Issues[0].Line+1, d.Issues[0].Msg)
	}
	if !d.HasHistory() {
		return history.State{}, refuse("%s: missing '%s' section", d.Rel, e.Cfg.History.Heading)
	}
	for _, m := range d.Markers {
		if m.Line >= d.History.Heading {
			return history.State{}, refuse("%s:%d: markers must stand before the history section", d.Rel, m.Line+1)
		}
	}
	st, issues := history.Replay(d.History)
	if len(issues) > 0 {
		return st, refuse("%s:%d: %s — history must replay cleanly", d.Rel, issues[0].Line+1, issues[0].Msg)
	}
	return st, nil
}

// Record writes the history entry for the marker changes of a document and stamps its markers.
func (e *Engine) Record(id string, verified bool) (RecordResult, error) {
	d, err := e.markerDoc(id)
	if err != nil {
		return RecordResult{}, err
	}
	return e.record(d, verified)
}

func (e *Engine) record(d *index.Document, verified bool) (RecordResult, error) {
	cfg := e.Cfg
	res := RecordResult{Doc: d.ID(), File: d.Rel}
	st, err := e.prepare(d)
	if err != nil {
		return res, err
	}
	ops, reused := history.Diff(st, d.Markers)
	if len(reused) > 0 {
		return res, refuse("%s: retired key(s) reused: %s — a removed section's key is never reused", d.Rel, strings.Join(reused, ", "))
	}
	if verified && len(ops) > 0 {
		return res, refuse("%s: markers have unrecorded changes: record them first (kd spec record %s)", d.Rel, d.ID())
	}
	if !verified && len(ops) == 0 {
		if e.restamp(d, st) {
			res.Note = "markers stamped from history"
			return res, e.write(d, false)
		}
		res.Note = "nothing to record: markers match the history"
		return res, nil
	}
	stamp := cfg.FormatStamp(cfg.NowMinute())
	if st.LastSync > stamp {
		stamp = st.LastSync // keep entries in time order when a clock lags behind
	}
	line := history.RenderEntry(cfg, stamp, cfg.Author(), ops, verified)
	if !verified {
		for _, op := range ops {
			if op.Kind != history.RemoveSection {
				st.Dates[op.Key] = stamp
			}
		}
		e.restamp(d, st)
	}
	at := d.History.Heading + 1
	if len(d.History.Lines) > 0 {
		at = d.History.Lines[0]
	}
	d.Lines = append(d.Lines[:at], append([]string{line}, d.Lines[at:]...)...)
	res.Entry = line
	if err := e.write(d, false); err != nil {
		return res, err
	}
	e.reload(d)
	return res, nil
}

// restamp sets each marker's date to the date of its last link change; reports a change.
func (e *Engine) restamp(d *index.Document, st history.State) bool {
	changed := false
	for i, m := range d.Markers {
		want := st.Dates[m.Key]
		if want == "" || m.Date == want {
			continue
		}
		e.setMarker(d, i, m.IDs, want)
		changed = true
	}
	return changed
}

// setMarker rewrites marker i of d with new ids and date, keeping its indentation.
func (e *Engine) setMarker(d *index.Document, i int, ids []string, date string) {
	m := &d.Markers[i]
	line := d.Lines[m.Line]
	indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
	d.Lines[m.Line] = indent + markers.Render(e.Cfg, m.Key, ids, date)
	m.IDs, m.Date = ids, date
}

// reload re-parses a document after its lines changed.
func (e *Engine) reload(d *index.Document) {
	fresh := index.Parse(e.Cfg, d.Path, d.Rel, d.Render())
	if fresh != nil {
		*d = *fresh
	}
}

// citations returns, per marker document, the indexes of markers citing id.
func (e *Engine) citations(id string) map[*index.Document][]int {
	out := map[*index.Document][]int{}
	for _, d := range e.X.Docs {
		for i, m := range d.Markers {
			for _, x := range m.IDs {
				if x == id {
					out[d] = append(out[d], i)
				}
			}
		}
	}
	return out
}

// Target is a section of a marker document: <doc-id>#<key>.
type Target struct {
	Doc   *index.Document
	Index int // marker index
}

// resolveTarget parses and checks "<doc-id>#<key>".
func (e *Engine) resolveTarget(ref string) (Target, error) {
	sep := e.Cfg.Refs.KeySeparator
	docID, key, ok := strings.Cut(ref, sep)
	if !ok || docID == "" || key == "" {
		return Target{}, refuse("'%s': expected <doc-id>%s<key>", ref, sep)
	}
	d, err := e.markerDoc(docID)
	if err != nil {
		return Target{}, err
	}
	for i, m := range d.Markers {
		if m.Key == key {
			return Target{d, i}, nil
		}
	}
	return Target{}, refuse("'%s' has no section key '%s': write the section and its marker first (%s%s)", docID, key, e.Cfg.Marker.Prefix, key)
}

func without(ids []string, drop map[string]bool) []string {
	var out []string
	for _, id := range ids {
		if !drop[id] {
			out = append(out, id)
		}
	}
	return out
}

func with(ids []string, add ...string) []string {
	out := append([]string{}, ids...)
	for _, a := range add {
		found := false
		for _, x := range out {
			if x == a {
				found = true
			}
		}
		if !found {
			out = append(out, a)
		}
	}
	return out
}

// HistoryView is the replayed graph of a document, oldest entry first.
type HistoryView struct {
	Doc     string          `json:"doc"`
	File    string          `json:"file"`
	Entries []history.Entry `json:"entries"`
	Issues  []string        `json:"issues,omitempty"`
}

// History returns the entries of a document in time order.
func (e *Engine) History(id string) (HistoryView, error) {
	d, err := e.markerDoc(id)
	if err != nil {
		return HistoryView{}, err
	}
	v := HistoryView{Doc: d.ID(), File: d.Rel, Entries: history.Chronological(d.History)}
	_, issues := history.Replay(d.History)
	for _, i := range issues {
		v.Issues = append(v.Issues, fmt.Sprintf("line %d: %s", i.Line+1, i.Msg))
	}
	return v, nil
}
