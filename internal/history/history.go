// Package history parses, replays and writes the history section of marker documents.
//
// An entry reads  - <stamp> ; <author> [; verified | ; <op> …]  and carries no version number.
// Entries are written newest first; replay orders them by stamp (file order breaks ties), so
// entries merged from several branches replay in time order.
package history

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/kahojin/kahdocs/internal/config"
	"github.com/kahojin/kahdocs/internal/frontmatter"
	"github.com/kahojin/kahdocs/internal/markers"
)

// Op kinds, in render order.
const (
	AddSection    = "add_section"
	AddLink       = "add_link"
	RemoveLink    = "remove_link"
	RemoveSection = "remove_section"
)

var kinds = []string{AddSection, AddLink, RemoveLink, RemoveSection}

func kindRank(k string) int {
	for i, x := range kinds {
		if x == k {
			return i
		}
	}
	return len(kinds)
}

// Op is one change of the decision graph of a document.
type Op struct {
	Kind string   `json:"kind"`
	Key  string   `json:"key"`
	IDs  []string `json:"ids"`
}

// Entry is one history line.
type Entry struct {
	Stamp    string    `json:"stamp"`
	Time     time.Time `json:"-"`
	Author   string    `json:"author"`
	Ops      []Op      `json:"ops,omitempty"`
	Verified bool      `json:"verified,omitempty"`
	Line     int       `json:"line"`
}

// Section is the parsed history section.
type Section struct {
	Heading int     // line index of the heading, -1 when absent
	Entries []Entry // file order (newest first as written)
	Lines   []int   // line index of each entry
}

// State is the result of a replay.
type State struct {
	Keys       map[string]map[string]bool // live section key -> cited ids
	Dates      map[string]string          // live key -> stamp of its last link change
	Retired    map[string]bool
	LastChange string // stamp of the newest entry carrying ops
	LastSync   string // stamp of the newest entry of any kind (ops, verified, creation)
}

func symbols(cfg *config.Config) [][2]string {
	o := cfg.History.Ops
	pairs := [][2]string{{o.AddSection, AddSection}, {o.RemoveSection, RemoveSection}, {o.AddLink, AddLink}, {o.RemoveLink, RemoveLink}}
	sort.SliceStable(pairs, func(i, j int) bool { return len(pairs[i][0]) > len(pairs[j][0]) }) // "++" before "+"
	return pairs
}

func symbol(cfg *config.Config, kind string) string {
	o := cfg.History.Ops
	switch kind {
	case AddSection:
		return o.AddSection
	case RemoveSection:
		return o.RemoveSection
	case AddLink:
		return o.AddLink
	default:
		return o.RemoveLink
	}
}

// Find locates the history section (last matching heading outside fences) and parses its entries.
func Find(cfg *config.Config, lines []string, start int) (Section, []frontmatter.Issue) {
	h := cfg.History
	headingRx := regexp.MustCompile(`^#{1,6}\s+` + regexp.QuoteMeta(h.Heading) + `\s*$`)
	skip := markers.FencedLines(lines)
	sec := Section{Heading: -1}
	var issues []frontmatter.Issue
	for i := start; i < len(lines); i++ {
		if !skip[i] && headingRx.MatchString(strings.TrimSpace(lines[i])) {
			sec.Heading = i
		}
	}
	if sec.Heading < 0 {
		return sec, nil
	}
	for i := sec.Heading + 1; i < len(lines); i++ {
		line := lines[i]
		if strings.HasPrefix(strings.TrimLeft(line, " \t"), "#") {
			break
		}
		if strings.TrimSpace(line) == "" {
			continue
		}
		if !strings.HasPrefix(line, h.EntryPrefix) {
			issues = append(issues, frontmatter.Issue{Line: i, Msg: fmt.Sprintf("unexpected line in history: %q", strings.TrimSpace(line))})
			continue
		}
		e, err := ParseEntry(cfg, line[len(h.EntryPrefix):], i)
		if err != "" {
			issues = append(issues, frontmatter.Issue{Line: i, Msg: err})
			continue
		}
		sec.Entries = append(sec.Entries, e)
		sec.Lines = append(sec.Lines, i)
	}
	return sec, issues
}

// ParseEntry parses an entry without its prefix. A non-empty string is an error message.
func ParseEntry(cfg *config.Config, text string, line int) (Entry, string) {
	h := cfg.History
	sep := strings.TrimSpace(h.FieldSeparator)
	var parts []string
	for _, p := range strings.Split(text, sep) {
		parts = append(parts, strings.TrimSpace(p))
	}
	if len(parts) < 2 {
		return Entry{}, "history entry needs at least: timestamp ; author"
	}
	t, err := cfg.ParseStamp(parts[0])
	if err != nil {
		return Entry{}, err.Error()
	}
	e := Entry{Stamp: parts[0], Time: t, Author: parts[1], Line: line}
	var rest []string
	for _, p := range parts[2:] {
		if p != "" {
			rest = append(rest, p)
		}
	}
	if len(rest) == 1 && rest[0] == h.VerifiedKeyword {
		e.Verified = true
		return e, ""
	}
	for _, token := range rest {
		op, msg := parseOp(cfg, token)
		if msg != "" {
			return Entry{}, msg
		}
		e.Ops = append(e.Ops, op)
	}
	return e, ""
}

func parseOp(cfg *config.Config, token string) (Op, string) {
	h := cfg.History
	for _, p := range symbols(cfg) {
		sym, kind := p[0], p[1]
		if !strings.HasPrefix(token, sym+" ") {
			continue
		}
		body := strings.TrimSpace(token[len(sym)+1:])
		key, idsText, _ := strings.Cut(body, h.LinkSeparator)
		var ids []string
		for _, x := range strings.Split(idsText, h.IDSeparator) {
			if x = strings.TrimSpace(x); x != "" {
				ids = append(ids, x)
			}
		}
		if !cfg.Rx.MarkerKey.MatchString(key) {
			return Op{}, fmt.Sprintf("invalid key in history op: %q", token)
		}
		for _, id := range ids {
			if !cfg.Rx.DecisionID.MatchString(id) {
				return Op{}, fmt.Sprintf("invalid decision id(s) in history op: %q", token)
			}
		}
		if (kind == AddLink || kind == RemoveLink) && len(ids) == 0 {
			return Op{}, fmt.Sprintf("link op without ids: %q", token)
		}
		return Op{Kind: kind, Key: key, IDs: ids}, ""
	}
	return Op{}, fmt.Sprintf("unknown history op: %q", token)
}

// Chronological returns the entries oldest first: by stamp, then reverse file order.
func Chronological(sec Section) []Entry {
	out := make([]Entry, len(sec.Entries))
	for i := range sec.Entries {
		out[i] = sec.Entries[len(sec.Entries)-1-i]
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Time.Before(out[j].Time) })
	return out
}

// Replay rebuilds the marker state from the entries.
func Replay(sec Section) (State, []frontmatter.Issue) {
	st := State{Keys: map[string]map[string]bool{}, Dates: map[string]string{}, Retired: map[string]bool{}}
	var issues []frontmatter.Issue
	for _, e := range Chronological(sec) {
		st.LastSync = e.Stamp
		if e.Verified {
			continue
		}
		if len(e.Ops) > 0 {
			st.LastChange = e.Stamp
		}
		for _, op := range e.Ops {
			ids := set(op.IDs)
			cur, exists := st.Keys[op.Key]
			switch {
			case op.Kind == AddSection:
				if st.Retired[op.Key] || exists {
					issues = append(issues, frontmatter.Issue{Line: e.Line, Msg: fmt.Sprintf("section '%s' already exists or was retired", op.Key)})
					continue
				}
				st.Keys[op.Key] = ids
			case op.Kind == RemoveSection:
				if !exists {
					issues = append(issues, frontmatter.Issue{Line: e.Line, Msg: fmt.Sprintf("removed section '%s' does not exist", op.Key)})
					continue
				}
				if !sameSet(ids, cur) {
					issues = append(issues, frontmatter.Issue{Line: e.Line, Msg: fmt.Sprintf("removing section '%s' must list its current decisions: %v", op.Key, sorted(cur))})
				}
				delete(st.Keys, op.Key)
				delete(st.Dates, op.Key)
				st.Retired[op.Key] = true
				continue
			case !exists:
				issues = append(issues, frontmatter.Issue{Line: e.Line, Msg: fmt.Sprintf("section '%s' does not exist", op.Key)})
				continue
			case op.Kind == AddLink:
				if both := intersect(ids, cur); len(both) > 0 {
					issues = append(issues, frontmatter.Issue{Line: e.Line, Msg: fmt.Sprintf("'%s' already cites %v", op.Key, both)})
				}
				for id := range ids {
					cur[id] = true
				}
			case op.Kind == RemoveLink:
				if missing := minus(ids, cur); len(missing) > 0 {
					issues = append(issues, frontmatter.Issue{Line: e.Line, Msg: fmt.Sprintf("'%s' does not cite %v", op.Key, missing)})
				}
				for id := range ids {
					delete(cur, id)
				}
			}
			st.Dates[op.Key] = e.Stamp
		}
	}
	return st, issues
}

// Diff returns the ops turning the replayed state into the markers, and reused retired keys.
func Diff(st State, ms []markers.Marker) ([]Op, []string) {
	byKey := map[string]markers.Marker{}
	var keys []string
	for _, m := range ms {
		byKey[m.Key] = m
		keys = append(keys, m.Key)
	}
	sort.Strings(keys)
	var ops []Op
	var reused []string
	for _, key := range keys {
		ids := set(byKey[key].IDs)
		cur, exists := st.Keys[key]
		if !exists {
			if st.Retired[key] {
				reused = append(reused, key)
				continue
			}
			ops = append(ops, Op{AddSection, key, sorted(ids)})
			continue
		}
		if added := minus(ids, cur); len(added) > 0 {
			ops = append(ops, Op{AddLink, key, added})
		}
		if removed := minus(cur, ids); len(removed) > 0 {
			ops = append(ops, Op{RemoveLink, key, removed})
		}
	}
	var gone []string
	for key := range st.Keys {
		if _, ok := byKey[key]; !ok {
			gone = append(gone, key)
		}
	}
	sort.Strings(gone)
	for _, key := range gone {
		ops = append(ops, Op{RemoveSection, key, sorted(st.Keys[key])})
	}
	sort.SliceStable(ops, func(i, j int) bool {
		if kindRank(ops[i].Kind) != kindRank(ops[j].Kind) {
			return kindRank(ops[i].Kind) < kindRank(ops[j].Kind)
		}
		return ops[i].Key < ops[j].Key
	})
	return ops, reused
}

// RenderEntry writes a history line.
func RenderEntry(cfg *config.Config, stamp, author string, ops []Op, verified bool) string {
	h := cfg.History
	parts := []string{stamp, author}
	if verified {
		parts = append(parts, h.VerifiedKeyword)
	}
	for _, op := range ops {
		token := symbol(cfg, op.Kind) + " " + op.Key
		if len(op.IDs) > 0 {
			token += h.LinkSeparator + strings.Join(op.IDs, h.IDSeparator)
		}
		parts = append(parts, token)
	}
	return h.EntryPrefix + strings.Join(parts, h.FieldSeparator)
}

// Symbol returns the configured symbol of an op kind.
func Symbol(cfg *config.Config, kind string) string { return symbol(cfg, kind) }

func set(ids []string) map[string]bool {
	s := map[string]bool{}
	for _, id := range ids {
		s[id] = true
	}
	return s
}

func sorted(s map[string]bool) []string {
	out := make([]string, 0, len(s))
	for k := range s {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func minus(a, b map[string]bool) []string {
	var out []string
	for k := range a {
		if !b[k] {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

func intersect(a, b map[string]bool) []string {
	var out []string
	for k := range a {
		if b[k] {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

func sameSet(a, b map[string]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}
