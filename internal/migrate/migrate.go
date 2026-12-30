// Package migrate converts a Kahdocs 0.3 project (Python engine under <docs>/_meta) to the kd model.
package migrate

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"

	"github.com/kahojin/kahdocs/internal/config"
	"github.com/kahojin/kahdocs/internal/decisions"
	"github.com/kahojin/kahdocs/internal/frontmatter"
	"github.com/kahojin/kahdocs/internal/gitx"
	"github.com/kahojin/kahdocs/internal/glob"
)

// Options of a migration.
type Options struct {
	LegacyConfig string // path of the 0.3 docs.toml, relative to the repository (default: docs/_meta/docs.toml)
	DryRun       bool
	Constraint   string // version constraint written in the new configuration
	KdVersion    string // exact version written to kd_version (run by the project launcher)
	Timezone     string // IANA zone written to [project].timezone and used for every converted date
}

// Mapping is the new id of an old decision.
type Mapping struct {
	Old  string `json:"old"`
	New  string `json:"new"`
	From string `json:"from"`
	To   string `json:"to"`
}

// Plan is what the migration does (or did).
type Plan struct {
	DryRun    bool      `json:"dry_run"`
	Config    string    `json:"config"`
	Decisions []Mapping `json:"decisions"`
	Docs      []string  `json:"docs"`      // specs and conventions converted
	Rewritten []string  `json:"rewritten"` // files whose references were rewritten
	Stale     []string  `json:"stale"`     // file:line still describing the 0.3 engine (prose to update by hand)
	Notices   []string  `json:"notices"`

	writes map[string]string // repo-relative path -> content (after moves)
	moves  [][2]string       // repo-relative from -> to
}

type legacy struct {
	raw          map[string]any
	docsRoot     string
	metaDir      string
	decisionType string
	decisionDir  string
	idPrefix     string
	idWidth      int
	markerPrefix string
	versionPfx   string // marker version prefix, "@v"
	hist         struct{ heading, entryPrefix, sep, versionPrefix, verified string }
	listFields   []string
	scanExclude  []string
	markerTypes  map[string]bool
}

func str(m map[string]any, path string, def string) string {
	cur := any(m)
	for _, k := range strings.Split(path, ".") {
		mm, ok := cur.(map[string]any)
		if !ok {
			return def
		}
		cur = mm[k]
	}
	if s, ok := cur.(string); ok {
		return s
	}
	return def
}

func intv(m map[string]any, path string, def int) int {
	cur := any(m)
	for _, k := range strings.Split(path, ".") {
		mm, ok := cur.(map[string]any)
		if !ok {
			return def
		}
		cur = mm[k]
	}
	if n, ok := cur.(int64); ok {
		return int(n)
	}
	return def
}

func strs(m map[string]any, path string) []string {
	cur := any(m)
	for _, k := range strings.Split(path, ".") {
		mm, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = mm[k]
	}
	list, _ := cur.([]any)
	var out []string
	for _, x := range list {
		if s, ok := x.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func loadLegacy(root, rel string) (*legacy, error) {
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		return nil, fmt.Errorf("0.3 configuration not found at %s (use --legacy-config)", rel)
	}
	l := &legacy{markerTypes: map[string]bool{}}
	if err := toml.Unmarshal(data, &l.raw); err != nil {
		return nil, fmt.Errorf("%s: %w", rel, err)
	}
	l.docsRoot = str(l.raw, "project.docs_root", "docs")
	l.metaDir = str(l.raw, "project.meta_dir", "_meta")
	types, _ := l.raw["types"].(map[string]any)
	for name, v := range types {
		t, _ := v.(map[string]any)
		if _, ok := t["filename"]; ok {
			l.decisionType = name
			l.decisionDir = str(t, "folder", "decisions")
		}
		if b, _ := t["markers"].(bool); b {
			l.markerTypes[name] = true
		}
	}
	if l.decisionType == "" {
		return nil, fmt.Errorf("%s: no decision type", rel)
	}
	l.idPrefix = str(l.raw, "decision.id_prefix", "D")
	l.idWidth = intv(l.raw, "decision.id_width", 4)
	l.markerPrefix = str(l.raw, "marker.prefix", "KHD:Decisions:")
	l.versionPfx = str(l.raw, "marker.version_prefix", "@v")
	l.hist.heading = str(l.raw, "history.heading", "History")
	l.hist.entryPrefix = str(l.raw, "history.entry_prefix", "- ")
	l.hist.sep = str(l.raw, "history.field_separator", " ; ")
	l.hist.versionPrefix = str(l.raw, "history.version_prefix", "v")
	l.hist.verified = str(l.raw, "history.verified_keyword", "verified")
	l.listFields = strs(l.raw, "header.list_fields")
	l.scanExclude = strs(l.raw, "refs.scan_exclude")
	return l, nil
}

// carried lists the 0.3 keys kept when they differ from the kd defaults.
var carried = []string{
	"project.language", "project.author",
	"refs.spec_prefix", "refs.key_separator", "refs.legacy_patterns",
	"code.exclude",
	"rules.output_dir", "rules.file_prefix", "rules.include_pending", "rules.include_related",
	"rules.inline_conventions", "rules.inline_max_lines", "rules.startup_glob",
	"audit.review_statuses", "audit.review_after_days",
	"budget.spec_lines_target", "budget.spec_lines_warn", "budget.always_loaded_tokens",
	"marker.prefix", "marker.style", "marker.key_pattern",
	"history.heading", "history.entry_prefix", "history.field_separator", "history.link_separator",
	"history.id_separator", "history.verified_keyword",
	"history.ops.add_section", "history.ops.remove_section", "history.ops.add_link", "history.ops.remove_link",
	"decision.priorities", "decision.default_priority",
}

func get(m map[string]any, path string) (any, bool) {
	cur := any(m)
	for _, k := range strings.Split(path, ".") {
		mm, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		if cur, ok = mm[k]; !ok {
			return nil, false
		}
	}
	return cur, true
}

func put(m map[string]any, path string, v any) {
	keys := strings.Split(path, ".")
	for _, k := range keys[:len(keys)-1] {
		sub, ok := m[k].(map[string]any)
		if !ok {
			sub = map[string]any{}
			m[k] = sub
		}
		m = sub
	}
	m[keys[len(keys)-1]] = v
}

// newConfig builds the overrides of .kahdocs/config.toml from the 0.3 configuration.
func newConfig(l *legacy, constraint, kdVersion, timezone string) (string, []string, error) {
	defaults := config.Defaults().Merged
	over := map[string]any{}
	var notices []string
	if l.docsRoot != "docs" {
		put(over, "project.docs_root", l.docsRoot)
	}
	if timezone != "" {
		put(over, "project.timezone", timezone)
	}
	for _, key := range carried {
		v, ok := get(l.raw, key)
		if !ok {
			continue
		}
		if d, ok := get(defaults, key); ok && fmt.Sprint(d) == fmt.Sprint(v) {
			continue
		}
		put(over, key, v)
	}
	// scan_exclude: keep project entries, plus the kd folder
	excl := append([]string{}, l.scanExclude...)
	if !config.Has(excl, ".kahdocs/**") {
		excl = append(excl, ".kahdocs/**")
	}
	if fmt.Sprint(excl) != fmt.Sprint(strs(defaults, "refs.scan_exclude")) {
		put(over, "refs.scan_exclude", excl)
	}
	// types: folders and id patterns of the default types, project types as they are
	defTypes, _ := defaults["types"].(map[string]any)
	oldTypes, _ := l.raw["types"].(map[string]any)
	for name, v := range oldTypes {
		t, _ := v.(map[string]any)
		if name == l.decisionType {
			if name != "decision" {
				notices = append(notices, fmt.Sprintf("decision type '%s' renamed 'decision' (headers rewritten)", name))
			}
			if f := str(t, "folder", "decisions"); f != "decisions" {
				put(over, "types.decision.folder", f)
			}
			continue
		}
		dt, known := defTypes[name].(map[string]any)
		if !known {
			nt := map[string]any{}
			for k, x := range t {
				nt[k] = x
			}
			if req := strs(t, "required"); config.Has(req, "version") {
				var keep []any
				for _, f := range req {
					if f != "version" {
						keep = append(keep, f)
					}
				}
				nt["required"] = keep
			}
			put(over, "types."+name, nt)
			continue
		}
		for _, k := range []string{"folder", "id_pattern", "path_mirrors_id", "drift"} {
			if x, ok := t[k]; ok && fmt.Sprint(x) != fmt.Sprint(dt[k]) {
				put(over, "types."+name+"."+k, x)
			}
		}
	}
	body, err := toml.Marshal(over)
	if err != nil {
		return "", nil, err
	}
	text := "# Kahdocs project configuration: overrides of the defaults (`kd config` prints them all).\n" +
		"# Migrated from Kahdocs 0.3.\n" +
		fmt.Sprintf("kahdocs = %q\nkd_version = %q\nschema_version = 1\n\n", constraint, kdVersion) + string(body)
	if timezone == "" {
		notices = append(notices, "dates converted in the system zone: pass --timezone to pin the project zone")
	}
	return text, notices, nil
}

var dateRx = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// instant turns a 0.3 date into an instant: the given clock time on that date, project zone.
func instant(cfg *config.Config, date string, clock time.Time) (time.Time, error) {
	if !dateRx.MatchString(date) {
		return time.Time{}, fmt.Errorf("invalid date %q", date)
	}
	d, err := time.ParseInLocation("2006-01-02", date, cfg.Loc)
	if err != nil {
		return time.Time{}, err
	}
	return time.Date(d.Year(), d.Month(), d.Day(), clock.Hour(), clock.Minute(), 0, 0, cfg.Loc), nil
}

// addedAt returns the time of the commit that added a file (zero when unknown).
// addedTimes returns, for every file under dir, the time of the commit that added it, renames
// followed, in one `git log` walk (oldest first).
func addedTimes(cfg *config.Config, dir string) map[string]time.Time {
	out := map[string]time.Time{}
	raw, err := gitx.Run(cfg.Root, "log", "--reverse", "-M", "--format=%x00%cI", "--name-status", "--", dir)
	if err != nil {
		return out
	}
	var cur time.Time
	for _, line := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(line, "\x00") {
			if t, err := time.Parse(time.RFC3339, strings.TrimSpace(line[1:])); err == nil {
				cur = t.In(cfg.Loc)
			}
			continue
		}
		f := strings.Split(line, "\t")
		switch {
		case len(f) == 2 && f[0] == "A":
			if _, seen := out[f[1]]; !seen {
				out[f[1]] = cur
			}
		case len(f) == 3 && strings.HasPrefix(f[0], "R"):
			if t, ok := out[f[1]]; ok {
				out[f[2]] = t
			} else {
				out[f[2]] = cur
			}
		}
	}
	return out
}

// sensitive files are never rewritten by the migration, only reported.
var sensitive = []string{"**/.env", "**/.env.*", "**/*.env", "**/*.env.*", "**/*.pem", "**/*.key", "**/*.p12",
	"**/*.pfx", "**/*.ppk", "**/id_rsa*", "**/id_ed25519*", "**/*secret*", "**/*credentials*", "**/*token*"}

func walkMD(root string) []string {
	var out []string
	_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".md") {
			out = append(out, p)
		}
		return nil
	})
	sort.Strings(out)
	return out
}

func splitLines(text string) []string {
	return strings.Split(strings.TrimSuffix(strings.ReplaceAll(text, "\r\n", "\n"), "\n"), "\n")
}

// replaceIDs rewrites standalone old ids in text.
func replaceIDs(text string, rx *regexp.Regexp, mapping map[string]string) (string, bool) {
	changed := false
	var b strings.Builder
	last := 0
	for _, loc := range rx.FindAllStringIndex(text, -1) {
		if loc[0] > 0 && isWord(text[loc[0]-1]) || loc[1] < len(text) && isWord(text[loc[1]]) {
			continue
		}
		newID, ok := mapping[text[loc[0]:loc[1]]]
		if !ok {
			continue
		}
		b.WriteString(text[last:loc[0]])
		b.WriteString(newID)
		last = loc[1]
		changed = true
	}
	b.WriteString(text[last:])
	return b.String(), changed
}

func isWord(c byte) bool {
	return c == '_' || (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// Run plans the migration, and applies it unless DryRun.
func Run(root string, o Options) (*Plan, error) {
	if _, err := os.Stat(filepath.Join(root, config.Dir, config.File)); err == nil {
		return nil, fmt.Errorf("%s/%s already exists: the project is already migrated", config.Dir, config.File)
	}
	if o.LegacyConfig == "" {
		o.LegacyConfig = "docs/_meta/docs.toml"
	}
	if !o.DryRun {
		if out, err := gitx.Run(root, "status", "--porcelain"); err != nil || strings.TrimSpace(out) != "" {
			return nil, fmt.Errorf("the working tree has uncommitted changes: commit or stash them first, so the migration is one reviewable commit (--dry-run works anyway)")
		}
	}
	l, err := loadLegacy(root, o.LegacyConfig)
	if err != nil {
		return nil, err
	}
	cfgText, notices, err := newConfig(l, o.Constraint, o.KdVersion, o.Timezone)
	if err != nil {
		return nil, err
	}
	cfg, err := config.Build([]byte(cfgText))
	if err != nil {
		return nil, fmt.Errorf("generated configuration: %w", err)
	}
	cfg.Root = root
	p := &Plan{DryRun: o.DryRun, Config: cfgText, Notices: notices, writes: map[string]string{}}
	oldRx := regexp.MustCompile(regexp.QuoteMeta(l.idPrefix) + fmt.Sprintf(`\d{%d}`, l.idWidth))
	metaRel := strings.Trim(l.docsRoot+"/"+l.metaDir, "/")

	mapping, err := p.decisions(cfg, l, oldRx)
	if err != nil {
		return nil, err
	}
	if err := p.markerDocs(cfg, l, oldRx, mapping, metaRel); err != nil {
		return nil, err
	}
	p.references(cfg, l, oldRx, mapping, metaRel)
	p.staleMentions(cfg, metaRel)
	p.Notices = append(p.Notices,
		fmt.Sprintf("%s/ (0.3 engine, system.md, templates) is left in place: kd check reports its files until it is removed", metaRel),
		"generated rules are no longer versioned: untrack them with `git rm --cached` on the khd-* files of the rules folder if they are tracked",
		"run `kd sync` then `kd check`, and commit the migration on its own")
	if o.DryRun {
		return p, nil
	}
	return p, p.apply(cfg)
}

func (p *Plan) decisions(cfg *config.Config, l *legacy, oldRx *regexp.Regexp) (map[string]string, error) {
	type old struct {
		rel    string
		lines  []string
		header *frontmatter.Header
	}
	var olds []old
	for _, path := range walkMD(filepath.Join(cfg.Root, filepath.FromSlash(l.docsRoot), filepath.FromSlash(l.decisionDir))) {
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		lines := splitLines(strings.TrimPrefix(string(raw), "\ufeff"))
		h, _ := frontmatter.Parse(lines, "---")
		if h == nil || h.Text("type") != l.decisionType || !oldRx.MatchString(h.Text("id")) {
			continue
		}
		rel, _ := filepath.Rel(cfg.Root, path)
		olds = append(olds, old{filepath.ToSlash(rel), lines, h})
	}
	mapping := map[string]string{}
	taken := map[string]bool{}
	for _, o := range olds {
		id, err := decisions.NewID(cfg, taken)
		if err != nil {
			return nil, err
		}
		taken[id] = true
		mapping[o.header.Text("id")] = id
	}
	mapIDs := func(v string) string {
		var out []string
		for _, x := range strings.Fields(v) {
			if n, ok := mapping[x]; ok {
				out = append(out, n)
			} else {
				out = append(out, x)
			}
		}
		return strings.Join(out, " ")
	}
	consent := cfg.Decision.ConsentRequired
	added := addedTimes(cfg, l.docsRoot+"/"+l.decisionDir)
	for _, o := range olds {
		h := o.header
		oldID := h.Text("id")
		created, err := instant(cfg, h.Text("date"), added[o.rel])
		if err != nil {
			return nil, fmt.Errorf("%s: date: %w", o.rel, err)
		}
		at := func(date string) (string, error) {
			if date == "" {
				return "", nil
			}
			clock := time.Time{}
			if date == h.Text("date") {
				clock = created
			}
			t, err := instant(cfg, date, clock)
			if err != nil {
				return "", err
			}
			if t.Before(created) {
				t = created
			}
			return cfg.FormatInstant(t), nil
		}
		status := h.Text("status")
		statusAt, err := at(h.Text("status_date"))
		if err != nil {
			return nil, fmt.Errorf("%s: status_date: %w", o.rel, err)
		}
		implAt, err := at(h.Text("implemented_date"))
		if err != nil {
			return nil, fmt.Errorf("%s: implemented_date: %w", o.rel, err)
		}
		audited, err := at(h.Text("reviewed"))
		if err != nil {
			return nil, fmt.Errorf("%s: reviewed: %w", o.rel, err)
		}
		approvedBy, approvedAt := "", ""
		if config.Has(consent, status) {
			approvedBy, approvedAt = "migrated", statusAt
		}
		header := [][2]string{
			{"id", mapping[oldID]}, {"type", "decision"}, {"title", h.Text("title")}, {"author", h.Text("author")},
			{"created", cfg.FormatInstant(created)}, {"status", status}, {"status_at", statusAt},
			{"priority", h.Text("priority")}, {"targets", h.Text("targets")}, {"plan", h.Text("plan")},
			{"supersedes", mapIDs(h.Text("supersedes"))}, {"superseded_by", mapIDs(h.Text("superseded_by"))},
			{"implemented_at", implAt}, {"approved_by", approvedBy}, {"approved_at", approvedAt},
			{"audited", audited}, {"aliases", oldID},
		}
		var out []string
		out = append(out, "---")
		for _, kv := range header {
			if kv[1] == "" {
				out = append(out, kv[0]+":")
			} else {
				out = append(out, kv[0]+": "+kv[1])
			}
		}
		out = append(out, "---")
		bodyText, _ := replaceIDs(strings.Join(o.lines[h.End+1:], "\n"), oldRx, mapping)
		text := strings.Join(out, "\n") + "\n" + bodyText + "\n"
		to := cfg.Rel(filepath.Join(decisions.Dir(cfg, status, created), decisions.FileName(cfg, created, mapping[oldID], h.Text("title"))))
		p.moves = append(p.moves, [2]string{o.rel, to})
		p.writes[to] = text
		p.Decisions = append(p.Decisions, Mapping{Old: oldID, New: mapping[oldID], From: o.rel, To: to})
	}
	sort.Slice(p.Decisions, func(i, j int) bool { return p.Decisions[i].Old < p.Decisions[j].Old })
	return mapping, nil
}

// markerDocs converts versioned histories and markers of specs and conventions.
func (p *Plan) markerDocs(cfg *config.Config, l *legacy, oldRx *regexp.Regexp, mapping map[string]string, metaRel string) error {
	docsRoot := filepath.Join(cfg.Root, filepath.FromSlash(l.docsRoot))
	headingRx := regexp.MustCompile(`^#{1,6}\s+` + regexp.QuoteMeta(l.hist.heading) + `\s*$`)
	for _, path := range walkMD(docsRoot) {
		rel := cfg.Rel(path)
		if strings.HasPrefix(rel, metaRel+"/") {
			continue
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		lines := splitLines(strings.TrimPrefix(string(raw), "\ufeff"))
		h, _ := frontmatter.Parse(lines, "---")
		if h == nil || !l.markerTypes[h.Text("type")] {
			continue
		}
		// header: drop version
		var out []string
		removed := 0 // header lines dropped: body line i was line i+removed at HEAD
		for i, line := range lines {
			if i > 0 && i < h.End && strings.HasPrefix(line, "version:") {
				removed++
				continue
			}
			out = append(out, line)
		}
		lines = out
		heading := -1
		for i, line := range lines {
			if headingRx.MatchString(strings.TrimSpace(line)) {
				heading = i
			}
		}
		// history entries, chronological = reverse file order; stamps keep the order within a day
		type ent struct {
			idx   int
			parts []string
		}
		var entries []ent
		if heading >= 0 {
			for i := heading + 1; i < len(lines); i++ {
				if strings.HasPrefix(strings.TrimLeft(lines[i], " \t"), "#") {
					break
				}
				if strings.HasPrefix(lines[i], l.hist.entryPrefix) {
					parts := strings.Split(lines[i][len(l.hist.entryPrefix):], strings.TrimSpace(l.hist.sep))
					for k := range parts {
						parts[k] = strings.TrimSpace(parts[k])
					}
					if len(parts) >= 3 && strings.HasPrefix(parts[0], l.hist.versionPrefix) {
						entries = append(entries, ent{i, parts})
					}
				}
			}
		}
		// stamp = entry date + time of the commit that wrote the line when it is that day;
		// strictly increasing within the doc, so the replay keeps the 0.3 order
		blamed, _ := gitx.BlameTimes(cfg.Root, "HEAD", rel)
		var prev time.Time
		for k := len(entries) - 1; k >= 0; k-- {
			e := entries[k]
			date := e.parts[1]
			at, err := instant(cfg, date, time.Time{})
			if err != nil {
				return fmt.Errorf("%s:%d: %w", rel, e.idx+1, err)
			}
			if bt, ok := blamed[e.idx+1+removed]; ok && bt.In(cfg.Loc).Format("2006-01-02") == date {
				at = bt.In(cfg.Loc).Truncate(time.Minute)
			}
			if !prev.IsZero() && !at.After(prev) {
				at = prev.Add(time.Minute)
			}
			prev = at
			stamp := cfg.FormatStamp(at)
			fields := append([]string{stamp, e.parts[2]}, e.parts[3:]...)
			line := cfg.History.EntryPrefix + strings.Join(fields, cfg.History.FieldSeparator)
			line, _ = replaceIDs(line, oldRx, mapping)
			lines[e.idx] = line
		}
		// markers: map ids, drop @vN (kd spec record stamps them from the history)
		for i, line := range lines {
			if !strings.Contains(line, l.markerPrefix) {
				continue
			}
			fields := strings.Fields(line)
			var keep []string
			for _, f := range fields {
				if strings.HasPrefix(f, l.versionPfx) && len(f) > len(l.versionPfx) && isDigits(f[len(l.versionPfx):]) {
					continue
				}
				keep = append(keep, f)
			}
			nl, _ := replaceIDs(strings.Join(keep, " "), oldRx, mapping)
			indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
			lines[i] = indent + nl
		}
		text := strings.Join(lines, "\n") + "\n"
		text, _ = replaceIDs(text, oldRx, mapping)
		p.writes[rel] = text
		p.Docs = append(p.Docs, rel)
	}
	return nil
}

func isDigits(s string) bool {
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return s != ""
}

// references rewrites old ids in the other tracked text files.
func (p *Plan) references(cfg *config.Config, l *legacy, oldRx *regexp.Regexp, mapping map[string]string, metaRel string) {
	planned := map[string]bool{}
	for _, m := range p.Decisions {
		planned[m.From] = true
	}
	for rel := range p.writes {
		planned[rel] = true
	}
	exclude := append(append([]string{}, l.scanExclude...), ".kahdocs/**", metaRel+"/**")
	for _, rel := range gitx.LsFiles(cfg.Root) {
		if planned[rel] || glob.Any(exclude, rel) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(cfg.Root, filepath.FromSlash(rel)))
		if err != nil || len(data) > 1_000_000 || strings.IndexByte(string(data[:min(len(data), 8192)]), 0) >= 0 {
			continue
		}
		text, changed := replaceIDs(string(data), oldRx, mapping)
		if changed && glob.Any(sensitive, rel) {
			p.Notices = append(p.Notices, fmt.Sprintf("%s cites old decision ids but is a sensitive file: not rewritten, update it by hand", rel))
			continue
		}
		if changed {
			p.writes[rel] = text
			p.Rewritten = append(p.Rewritten, rel)
		}
	}
	sort.Strings(p.Rewritten)
	sort.Strings(p.Docs)
}

// staleMentions lists the lines of tracked text files that still describe the 0.3 engine:
// its commands, its meta folder, its date fields. Prose is not rewritten, only reported.
func (p *Plan) staleMentions(cfg *config.Config, metaRel string) {
	rx := regexp.MustCompile(regexp.QuoteMeta(metaRel+"/") + `|\bdocs\.py\b|\b(status|implemented)_date\b`)
	skip := []string{metaRel + "/**", cfg.DocsRootRel() + "/decisions/**", ".claude/skills/kahdocs-*/**", ".claude/rules/**", ".kahdocs/**"}
	for _, rel := range gitx.LsFiles(cfg.Root) {
		if glob.Any(skip, rel) {
			continue
		}
		text, ok := p.writes[rel]
		if !ok {
			data, err := os.ReadFile(filepath.Join(cfg.Root, filepath.FromSlash(rel)))
			if err != nil || len(data) > 1_000_000 || strings.IndexByte(string(data[:min(len(data), 8192)]), 0) >= 0 {
				continue
			}
			text = string(data)
		}
		for i, line := range splitLines(text) {
			if rx.MatchString(line) {
				p.Stale = append(p.Stale, fmt.Sprintf("%s:%d", rel, i+1))
			}
		}
	}
	if len(p.Stale) > 0 {
		p.Notices = append(p.Notices, fmt.Sprintf("%d line(s) still describe the 0.3 engine (listed as stale): rewrite them for kd", len(p.Stale)))
	}
}

func (p *Plan) apply(cfg *config.Config) error {
	root := cfg.Root
	// moves: plain renames, then one `git add` so git records them as renames
	var staged []string
	tracked := map[string]bool{}
	for _, f := range gitx.LsFiles(root) {
		tracked[f] = true
	}
	for _, mv := range p.moves {
		from, to := filepath.Join(root, filepath.FromSlash(mv[0])), filepath.Join(root, filepath.FromSlash(mv[1]))
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return err
		}
		if err := os.Rename(from, to); err != nil {
			return err
		}
		if tracked[mv[0]] {
			staged = append(staged, mv[0], mv[1])
		}
		for dir := filepath.Dir(from); strings.HasPrefix(dir, cfg.DecisionDir()+string(filepath.Separator)); dir = filepath.Dir(dir) {
			if entries, err := os.ReadDir(dir); err != nil || len(entries) > 0 || os.Remove(dir) != nil {
				break
			}
		}
	}
	if len(staged) > 0 {
		if _, err := gitx.RunInput(root, []byte(strings.Join(staged, "\x00")), "add", "-A", "--pathspec-from-file=-", "--pathspec-file-nul"); err != nil {
			return err
		}
	}
	for rel, text := range p.writes {
		abs := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(abs, []byte(text), 0o644); err != nil {
			return err
		}
	}
	path := filepath.Join(root, config.Dir, config.File)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(p.Config), 0o644)
}
