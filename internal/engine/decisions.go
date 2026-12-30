package engine

import (
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/kahojin/kahdocs/internal/config"
	"github.com/kahojin/kahdocs/internal/decisions"
	"github.com/kahojin/kahdocs/internal/frontmatter"
	"github.com/kahojin/kahdocs/internal/index"
)

// Decision returns the decision with this id (or alias).
func (e *Engine) Decision(id string) (*index.Document, error) {
	var found []*index.Document
	for _, d := range e.X.Decisions() {
		if d.ID() == id || (d.Header != nil && config.Has(d.Header.Items("aliases"), id)) {
			found = append(found, d)
		}
	}
	switch len(found) {
	case 0:
		return nil, refuse("no decision %s", id)
	case 1:
		if found[0].Header == nil {
			return nil, refuse("%s: invalid front-matter", found[0].Rel)
		}
		return found[0], nil
	default:
		var paths []string
		for _, d := range found {
			paths = append(paths, d.Rel)
		}
		return nil, refuse("decision %s is in several files (%s): probable merge conflict, run kd check", id, strings.Join(paths, ", "))
	}
}

func (e *Engine) taken() map[string]bool {
	out := map[string]bool{}
	for _, d := range e.X.Decisions() {
		out[d.ID()] = true
		if d.Header != nil {
			for _, a := range d.Header.Items("aliases") {
				out[a] = true
			}
		}
	}
	return out
}

func status(d *index.Document) string { return d.Header.Text("status") }

func (e *Engine) created(d *index.Document) (time.Time, error) {
	t, err := e.Cfg.ParseInstant(d.Header.Text("created"))
	if err != nil {
		return t, refuse("%s: created: %v", d.Rel, err)
	}
	return t, nil
}

// set writes a header field of a decision (in memory).
func set(d *index.Document, key, value string) {
	d.Lines = frontmatter.Set(d.Lines, d.Header, key, value)
}

// NewDecisionOpts are the inputs of NewDecision.
type NewDecisionOpts struct {
	Title      string
	Targets    []string
	Plan       string
	Priority   string
	Status     string
	Supersedes []string
}

// NewDecision creates a decision in an initial status.
func (e *Engine) NewDecision(o NewDecisionOpts) (*index.Document, error) {
	cfg, dc := e.Cfg, e.Cfg.Decision
	if strings.TrimSpace(o.Title) == "" {
		return nil, refuse("a title is required")
	}
	if o.Status == "" {
		o.Status = dc.InitialStatuses[0]
	}
	if !config.Has(dc.InitialStatuses, o.Status) {
		return nil, refuse("a new decision starts in %v, not '%s'", dc.InitialStatuses, o.Status)
	}
	if o.Priority == "" {
		o.Priority = dc.DefaultPriority
	}
	if !config.Has(dc.Priorities, o.Priority) {
		return nil, refuse("unknown priority '%s' (%v)", o.Priority, dc.Priorities)
	}
	for _, old := range o.Supersedes {
		od, err := e.Decision(old)
		if err != nil {
			return nil, err
		}
		if st := status(od); !config.Has(dc.Pending, st) && st != dc.FrozenFrom {
			return nil, refuse("%s is '%s': it cannot be superseded", old, st)
		}
	}
	id, err := decisions.NewID(cfg, e.taken())
	if err != nil {
		return nil, err
	}
	now := cfg.NowMinute()
	text, err := e.template(cfg.MustDecisionType(), map[string]string{
		"id": id, "title": o.Title, "author": cfg.Author(), "created": cfg.FormatInstant(now),
		"status": o.Status, "status_at": cfg.FormatInstant(now), "priority": o.Priority,
		"targets": strings.Join(o.Targets, " "), "plan": o.Plan, "supersedes": strings.Join(o.Supersedes, " "),
	})
	if err != nil {
		return nil, err
	}
	path := filepath.Join(decisions.Dir(cfg, o.Status, now), decisions.FileName(cfg, now, id, o.Title))
	d, err := e.add(path, text)
	if err != nil {
		return nil, err
	}
	return d, e.write(d, true)
}

// transition changes the status of a decision in memory and moves its file. Consent statuses
// record who approved.
func (e *Engine) transition(d *index.Document, to string, approver string) error {
	cfg, dc := e.Cfg, e.Cfg.Decision
	from := status(d)
	if !config.Has(dc.Transitions[from], to) {
		return refuse("%s: transition '%s' -> '%s' is not allowed (allowed: %v)", d.ID(), from, to, dc.Transitions[from])
	}
	created, err := e.created(d)
	if err != nil {
		return err
	}
	now := cfg.FormatInstant(cfg.NowMinute())
	set(d, "status", to)
	set(d, "status_at", now)
	if config.Has(dc.ConsentRequired, to) {
		set(d, "approved_by", approver)
		set(d, "approved_at", now)
	}
	if to == dc.FrozenFrom {
		set(d, "implemented_at", now)
	}
	return e.move(d, filepath.Join(decisions.Dir(cfg, to, created), filepath.Base(d.Path)), cfg.DecisionDir())
}

// replacements returns the ids of the decisions listing old in `supersedes`.
func (e *Engine) replacements(old string) []string {
	var out []string
	for _, d := range e.X.Decisions() {
		if d.Header != nil && config.Has(d.Header.Items("supersedes"), old) {
			out = append(out, d.ID())
		}
	}
	sort.Strings(out)
	return out
}

// supersedeOld completes the supersession of old by its replacements.
func (e *Engine) supersedeOld(old *index.Document, approver string) error {
	set(old, "superseded_by", strings.Join(e.replacements(old.ID()), " "))
	return e.transition(old, "superseded", approver)
}

// Propose moves open decisions to proposed.
func (e *Engine) Propose(ids []string) error {
	return e.simple(ids, "proposed", "")
}

func (e *Engine) simple(ids []string, to, approver string) error {
	var docs []*index.Document
	for _, id := range ids {
		d, err := e.Decision(id)
		if err != nil {
			return err
		}
		if !config.Has(e.Cfg.Decision.Transitions[status(d)], to) {
			return refuse("%s: transition '%s' -> '%s' is not allowed", d.ID(), status(d), to)
		}
		docs = append(docs, d)
	}
	for _, d := range docs {
		if err := e.transition(d, to, approver); err != nil {
			return err
		}
		if err := e.write(d, false); err != nil {
			return err
		}
	}
	return nil
}

// Accept accepts decisions; pending decisions they supersede are superseded now.
func (e *Engine) Accept(ids []string) error {
	approver := e.Cfg.Author()
	if err := e.simple(ids, "accepted", approver); err != nil {
		return err
	}
	for _, id := range ids {
		d, _ := e.Decision(id)
		for _, oldID := range d.Header.Items("supersedes") {
			old, err := e.Decision(oldID)
			if err != nil {
				return err
			}
			if config.Has(e.Cfg.Decision.Pending, status(old)) {
				if err := e.supersedeOld(old, approver); err != nil {
					return err
				}
				if err := e.write(old, false); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// ImplementOpts are the inputs of Implement.
type ImplementOpts struct {
	In     []string // <doc-id>#<key> sections the decision now shapes
	NoCite bool     // implemented without any section citing it (process decisions)
}

// Implement marks an accepted decision implemented, links it into sections, completes the
// supersession of the decisions it replaces, and records the touched specs.
func (e *Engine) Implement(id string, o ImplementOpts) error {
	cfg := e.Cfg
	d, err := e.Decision(id)
	if err != nil {
		return err
	}
	if !config.Has(cfg.Decision.Transitions[status(d)], cfg.Decision.FrozenFrom) {
		return refuse("%s is '%s': only %v decisions can be implemented", d.ID(), status(d), keysTo(cfg, cfg.Decision.FrozenFrom))
	}
	var targets []Target
	for _, ref := range o.In {
		t, err := e.resolveTarget(ref)
		if err != nil {
			return err
		}
		targets = append(targets, t)
	}
	// replaced decisions: their citations move to this decision
	var olds []*index.Document
	inherited := map[*index.Document][]int{}
	for _, oldID := range d.Header.Items("supersedes") {
		old, err := e.Decision(oldID)
		if err != nil {
			return err
		}
		if status(old) == "superseded" {
			continue
		}
		if !config.Has(cfg.Decision.Transitions[status(old)], "superseded") {
			return refuse("%s is '%s': it cannot be superseded", old.ID(), status(old))
		}
		olds = append(olds, old)
		for doc, idx := range e.citations(old.ID()) {
			inherited[doc] = append(inherited[doc], idx...)
		}
	}
	if len(targets) == 0 {
		for doc, idx := range inherited {
			for _, i := range idx {
				targets = append(targets, Target{doc, i})
			}
		}
	}
	if len(targets) == 0 && !o.NoCite {
		return refuse("%s: name the sections it shapes with --in <doc-id>%s<key> (or --no-cite)", d.ID(), cfg.Refs.KeySeparator)
	}
	touched := map[*index.Document]bool{}
	for _, t := range targets {
		if _, err := e.prepare(t.Doc); err != nil {
			return err
		}
		touched[t.Doc] = true
	}
	for doc := range inherited {
		if _, err := e.prepare(doc); err != nil {
			return err
		}
		touched[doc] = true
	}

	approver := cfg.Author()
	if err := e.transition(d, cfg.Decision.FrozenFrom, approver); err != nil {
		return err
	}
	if err := e.write(d, false); err != nil {
		return err
	}
	drop := map[string]bool{}
	for _, old := range olds {
		drop[old.ID()] = true
		if err := e.supersedeOld(old, approver); err != nil {
			return err
		}
		if err := e.write(old, false); err != nil {
			return err
		}
	}
	for doc, idx := range inherited {
		for _, i := range idx {
			e.setMarker(doc, i, without(doc.Markers[i].IDs, drop), doc.Markers[i].Date)
		}
	}
	for _, t := range targets {
		m := t.Doc.Markers[t.Index]
		e.setMarker(t.Doc, t.Index, with(m.IDs, d.ID()), m.Date)
	}
	return e.recordAll(touched)
}

// Revoke abandons decisions. An implemented decision leaves the sections citing it.
func (e *Engine) Revoke(ids []string) error {
	approver := e.Cfg.Author()
	touched := map[*index.Document]bool{}
	var docs []*index.Document
	for _, id := range ids {
		d, err := e.Decision(id)
		if err != nil {
			return err
		}
		if !config.Has(e.Cfg.Decision.Transitions[status(d)], "revoked") {
			return refuse("%s: transition '%s' -> 'revoked' is not allowed", d.ID(), status(d))
		}
		for doc := range e.citations(d.ID()) {
			if _, err := e.prepare(doc); err != nil {
				return err
			}
			touched[doc] = true
		}
		docs = append(docs, d)
	}
	for _, d := range docs {
		for doc, idx := range e.citations(d.ID()) {
			for _, i := range idx {
				e.setMarker(doc, i, without(doc.Markers[i].IDs, map[string]bool{d.ID(): true}), doc.Markers[i].Date)
			}
		}
		if err := e.transition(d, "revoked", approver); err != nil {
			return err
		}
		if err := e.write(d, false); err != nil {
			return err
		}
	}
	return e.recordAll(touched)
}

// Supersede declares that the `by` decisions replace old. The replacement takes effect when a
// replacement is accepted (old pending) or implemented (old implemented).
func (e *Engine) Supersede(oldID string, by []string) error {
	dc := e.Cfg.Decision
	old, err := e.Decision(oldID)
	if err != nil {
		return err
	}
	if st := status(old); !config.Has(dc.Pending, st) && st != dc.FrozenFrom {
		return refuse("%s is '%s': it cannot be superseded", old.ID(), st)
	}
	var news []*index.Document
	for _, id := range by {
		n, err := e.Decision(id)
		if err != nil {
			return err
		}
		if n.ID() == old.ID() {
			return refuse("a decision cannot supersede itself")
		}
		if !config.Has(dc.Pending, status(n)) {
			return refuse("%s is '%s': only pending decisions can take over another one", n.ID(), status(n))
		}
		news = append(news, n)
	}
	acceptedNow := false
	for _, n := range news {
		set(n, "supersedes", strings.Join(with(n.Header.Items("supersedes"), old.ID()), " "))
		if err := e.write(n, false); err != nil {
			return err
		}
		if status(n) == "accepted" {
			acceptedNow = true
		}
	}
	if acceptedNow && config.Has(dc.Pending, status(old)) {
		if err := e.supersedeOld(old, e.Cfg.Author()); err != nil {
			return err
		}
		return e.write(old, false)
	}
	return nil
}

// Split replaces a decision by several new proposed ones carrying its targets, plan and priority.
func (e *Engine) Split(id string, titles []string) ([]*index.Document, error) {
	d, err := e.Decision(id)
	if err != nil {
		return nil, err
	}
	if len(titles) < 2 {
		return nil, refuse("a split needs at least two titles")
	}
	var out []*index.Document
	for _, t := range titles {
		n, err := e.NewDecision(NewDecisionOpts{
			Title: t, Targets: d.Header.Items("targets"), Plan: d.Header.Text("plan"),
			Priority: d.Header.Text("priority"), Status: "proposed", Supersedes: []string{d.ID()},
		})
		if err != nil {
			return out, err
		}
		out = append(out, n)
	}
	return out, nil
}

func (e *Engine) recordAll(touched map[*index.Document]bool) error {
	var docs []*index.Document
	for d := range touched {
		docs = append(docs, d)
	}
	sort.Slice(docs, func(i, j int) bool { return docs[i].Rel < docs[j].Rel })
	for _, d := range docs {
		if _, err := e.record(d, false); err != nil {
			return err
		}
	}
	return nil
}

func keysTo(cfg *config.Config, to string) []string {
	var out []string
	for from, tos := range cfg.Decision.Transitions {
		if config.Has(tos, to) {
			out = append(out, from)
		}
	}
	sort.Strings(out)
	return out
}
