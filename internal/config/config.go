// Package config loads the embedded defaults merged with the project's .kahdocs/config.toml.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"

	"github.com/kahojin/kahdocs/internal/assets"
	"github.com/kahojin/kahdocs/internal/gitx"
	"github.com/kahojin/kahdocs/internal/version"
)

// Dir is the project folder holding the configuration, relative to the repository root.
const Dir = ".kahdocs"

// File is the project configuration file name inside Dir.
const File = "config.toml"

// ErrNoProject is returned when the repository has no .kahdocs/config.toml.
var ErrNoProject = errors.New("not a Kahdocs project (no .kahdocs/config.toml): run `kd init`")

type Project struct {
	DocsRoot string `toml:"docs_root"`
	Language string `toml:"language"`
	Author   string `toml:"author"`
	Timezone string `toml:"timezone"`
}

type Header struct {
	Delimiter      string   `toml:"delimiter"`
	ListFields     []string `toml:"list_fields"`
	CommonRequired []string `toml:"common_required"`
}

type Type struct {
	Folder        string   `toml:"folder"`
	IDPattern     string   `toml:"id_pattern"`
	PathMirrorsID bool     `toml:"path_mirrors_id"`
	Decision      bool     `toml:"decision"`
	Required      []string `toml:"required"`
	Optional      []string `toml:"optional"`
	Markers       bool     `toml:"markers"`
	Drift         bool     `toml:"drift"`
}

type Decision struct {
	IDPrefix        string              `toml:"id_prefix"`
	IDLength        int                 `toml:"id_length"`
	IDAlphabet      string              `toml:"id_alphabet"`
	Statuses        []string            `toml:"statuses"`
	InitialStatuses []string            `toml:"initial_statuses"`
	CitedByDocs     []string            `toml:"cited_by_docs"`
	Pending         []string            `toml:"pending"`
	ConsentRequired []string            `toml:"consent_required"`
	FrozenFrom      string              `toml:"frozen_from"`
	ImmutableFields []string            `toml:"immutable_fields"`
	MutableFields   []string            `toml:"mutable_fields"`
	Priorities      []string            `toml:"priorities"`
	DefaultPriority string              `toml:"default_priority"`
	Transitions     map[string][]string `toml:"transitions"`
}

type Marker struct {
	Prefix     string `toml:"prefix"`
	Style      string `toml:"style"`
	DatePrefix string `toml:"date_prefix"`
	KeyPattern string `toml:"key_pattern"`
}

type HistoryOps struct {
	AddSection    string `toml:"add_section"`
	RemoveSection string `toml:"remove_section"`
	AddLink       string `toml:"add_link"`
	RemoveLink    string `toml:"remove_link"`
}

type History struct {
	Heading         string     `toml:"heading"`
	EntryPrefix     string     `toml:"entry_prefix"`
	FieldSeparator  string     `toml:"field_separator"`
	LinkSeparator   string     `toml:"link_separator"`
	IDSeparator     string     `toml:"id_separator"`
	VerifiedKeyword string     `toml:"verified_keyword"`
	Ops             HistoryOps `toml:"ops"`
}

type Refs struct {
	SpecPrefix     string   `toml:"spec_prefix"`
	KeySeparator   string   `toml:"key_separator"`
	TodoKeyword    string   `toml:"todo_keyword"`
	ScanExclude    []string `toml:"scan_exclude"`
	LegacyPatterns []string `toml:"legacy_patterns"`
}

type Code struct {
	Exclude []string `toml:"exclude"`
}

type Rules struct {
	OutputDir         string `toml:"output_dir"`
	FilePrefix        string `toml:"file_prefix"`
	IncludePending    bool   `toml:"include_pending"`
	IncludeRelated    bool   `toml:"include_related"`
	InlineConventions bool   `toml:"inline_conventions"`
	InlineMaxLines    int    `toml:"inline_max_lines"`
	StartupGlob       string `toml:"startup_glob"`
}

type Integration struct {
	Claude        bool `toml:"claude"`
	GitHooks      bool `toml:"git_hooks"`
	MergeDriver   bool `toml:"merge_driver"`
	GitHubActions bool `toml:"github_actions"`
}

type Audit struct {
	ReviewStatuses  []string `toml:"review_statuses"`
	ReviewAfterDays int      `toml:"review_after_days"`
}

type Budget struct {
	SpecLinesTarget    []int `toml:"spec_lines_target"`
	SpecLinesWarn      int   `toml:"spec_lines_warn"`
	AlwaysLoadedTokens int   `toml:"always_loaded_tokens"`
}

// Config is the configuration in force plus values derived from it.
type Config struct {
	Kahdocs       string          `toml:"kahdocs"`    // version constraint, project file only
	KdVersion     string          `toml:"kd_version"` // exact version run by the project launcher
	SchemaVersion int             `toml:"schema_version"`
	Project       Project         `toml:"project"`
	Header        Header          `toml:"header"`
	Types         map[string]Type `toml:"types"`
	Decision      Decision        `toml:"decision"`
	Marker        Marker          `toml:"marker"`
	History       History         `toml:"history"`
	Refs          Refs            `toml:"refs"`
	Code          Code            `toml:"code"`
	Rules         Rules           `toml:"rules"`
	Integration   Integration     `toml:"integration"`
	Audit         Audit           `toml:"audit"`
	Budget        Budget          `toml:"budget"`

	Root   string         `toml:"-"` // absolute repository root
	Merged map[string]any `toml:"-"` // effective configuration as a tree (for `kd config`)
	Loc    *time.Location `toml:"-"`
	Rx     Regexes        `toml:"-"`
	// Now returns the current time; tests may replace it (KD_NOW).
	Now func() time.Time `toml:"-"`
}

// Regexes derived from the configuration.
type Regexes struct {
	DecisionID *regexp.Regexp // whole string is a decision id
	DecisionIn *regexp.Regexp // decision ids inside text (boundaries checked by callers)
	MarkerKey  *regexp.Regexp
	SpecRef    *regexp.Regexp
	Todo       *regexp.Regexp
	TypeID     map[string]*regexp.Regexp
}

// Load reads the project configuration of the repository containing dir.
func Load(dir string) (*Config, error) {
	root, err := gitx.Toplevel(dir)
	if err != nil {
		return nil, fmt.Errorf("not inside a git repository: %s", dir)
	}
	data, err := os.ReadFile(filepath.Join(root, Dir, File))
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNoProject
	}
	if err != nil {
		return nil, err
	}
	cfg, err := Build(data)
	if err != nil {
		return nil, fmt.Errorf("%s/%s: %w", Dir, File, err)
	}
	cfg.Root = root
	if cfg.Kahdocs != "" {
		ok, err := version.Satisfies(version.Version, cfg.Kahdocs)
		if err != nil {
			return nil, fmt.Errorf("%s/%s: %w", Dir, File, err)
		}
		if !ok {
			return nil, fmt.Errorf("this project requires kahdocs %s, this is kd %s", cfg.Kahdocs, version.Version)
		}
	}
	return cfg, nil
}

// Defaults returns the embedded configuration alone (no repository).
func Defaults() *Config {
	cfg, err := Build(nil)
	if err != nil {
		panic(err)
	}
	return cfg
}

// Build merges project overrides (TOML, may be nil) over the embedded defaults.
func Build(project []byte) (*Config, error) {
	var base map[string]any
	if err := toml.Unmarshal(assets.DefaultConfig(), &base); err != nil {
		return nil, fmt.Errorf("embedded defaults: %w", err)
	}
	if len(project) > 0 {
		var over map[string]any
		if err := toml.Unmarshal(project, &over); err != nil {
			return nil, err
		}
		merge(base, over)
	}
	raw, err := toml.Marshal(base)
	if err != nil {
		return nil, err
	}
	cfg := &Config{}
	dec := toml.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(cfg); err != nil {
		var strict *toml.StrictMissingError
		if errors.As(err, &strict) {
			return nil, fmt.Errorf("unknown key(s):\n%s", strict.String())
		}
		return nil, err
	}
	cfg.Merged = base
	if err := cfg.derive(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// merge copies over into base: tables recursively, other values replaced.
func merge(base, over map[string]any) {
	for k, v := range over {
		sub, ok := v.(map[string]any)
		if cur, isMap := base[k].(map[string]any); ok && isMap {
			merge(cur, sub)
			continue
		}
		base[k] = v
	}
}

func (c *Config) derive() error {
	loc := time.Local
	if c.Project.Timezone != "" {
		l, err := time.LoadLocation(c.Project.Timezone)
		if err != nil {
			return fmt.Errorf("project.timezone: %w", err)
		}
		loc = l
	}
	c.Loc = loc
	c.Now = func() time.Time { return time.Now() }
	if v := os.Getenv("KD_NOW"); v != "" {
		t, err := c.ParseStamp(v)
		if err != nil {
			return fmt.Errorf("KD_NOW: %w", err)
		}
		c.Now = func() time.Time { return t }
	}
	if _, err := c.DecisionType(); err != nil {
		return err
	}
	if c.Decision.IDLength <= 0 || c.Decision.IDAlphabet == "" {
		return errors.New("decision.id_length and decision.id_alphabet are required")
	}
	idCore := regexp.QuoteMeta(c.Decision.IDPrefix) + "[" + quoteClass(c.Decision.IDAlphabet) + "]" + fmt.Sprintf("{%d}", c.Decision.IDLength)
	keyPat := strings.TrimSuffix(strings.TrimPrefix(c.Marker.KeyPattern, "^"), "$")
	idPath := `[a-z0-9-]+(?:/[a-z0-9-]+)*`
	var err error
	rx := Regexes{TypeID: map[string]*regexp.Regexp{}}
	if rx.DecisionID, err = regexp.Compile("^" + idCore + "$"); err != nil {
		return err
	}
	rx.DecisionIn = regexp.MustCompile(idCore)
	if rx.MarkerKey, err = regexp.Compile("^" + keyPat + "$"); err != nil {
		return fmt.Errorf("marker.key_pattern: %w", err)
	}
	rx.SpecRef = regexp.MustCompile(regexp.QuoteMeta(c.Refs.SpecPrefix) + `(?P<id>` + idPath + `)(?:` +
		regexp.QuoteMeta(c.Refs.KeySeparator) + `(?P<key>` + keyPat + `))?`)
	rx.Todo = regexp.MustCompile(regexp.QuoteMeta(c.Refs.TodoKeyword) + `\((` + idCore + `)\)`)
	for name, t := range c.Types {
		if t.IDPattern == "" {
			continue
		}
		r, err := regexp.Compile(t.IDPattern)
		if err != nil {
			return fmt.Errorf("types.%s.id_pattern: %w", name, err)
		}
		rx.TypeID[name] = r
	}
	c.Rx = rx
	return nil
}

// quoteClass escapes characters for use inside a regex character class.
func quoteClass(s string) string {
	var b strings.Builder
	for _, r := range s {
		if strings.ContainsRune(`\]^-[`, r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// DecisionType returns the name of the type holding decisions.
func (c *Config) DecisionType() (string, error) {
	var found []string
	for name, t := range c.Types {
		if t.Decision {
			found = append(found, name)
		}
	}
	if len(found) != 1 {
		sort.Strings(found)
		return "", fmt.Errorf("exactly one [types.*] must set decision = true (found %v)", found)
	}
	return found[0], nil
}

// MustDecisionType is DecisionType for a validated configuration.
func (c *Config) MustDecisionType() string {
	name, err := c.DecisionType()
	if err != nil {
		panic(err)
	}
	return name
}

// DocsRoot is the absolute docs root.
func (c *Config) DocsRoot() string {
	return filepath.Join(c.Root, filepath.FromSlash(c.Project.DocsRoot))
}

// DocsRootRel is the docs root relative to the repository, slash-separated.
func (c *Config) DocsRootRel() string { return strings.Trim(filepath.ToSlash(c.Project.DocsRoot), "/") }

// TypeFolder returns the absolute folder of a type, or "" when it may live anywhere.
func (c *Config) TypeFolder(name string) string {
	t, ok := c.Types[name]
	if !ok || t.Folder == "" {
		return ""
	}
	return filepath.Join(c.DocsRoot(), filepath.FromSlash(t.Folder))
}

// DecisionDir is the absolute decision folder.
func (c *Config) DecisionDir() string { return c.TypeFolder(c.MustDecisionType()) }

// RulesDir is the absolute generated rules folder.
func (c *Config) RulesDir() string {
	return filepath.Join(c.Root, filepath.FromSlash(c.Rules.OutputDir))
}

// IsMarkerType reports whether documents of the type carry markers and a history.
func (c *Config) IsMarkerType(name string) bool { return c.Types[name].Markers }

// Rel returns a repo-relative slash path for an absolute path.
func (c *Config) Rel(abs string) string {
	r, err := filepath.Rel(c.Root, abs)
	if err != nil {
		return filepath.ToSlash(abs)
	}
	return filepath.ToSlash(r)
}

// Abs returns the absolute path of a repo-relative slash path.
func (c *Config) Abs(rel string) string { return filepath.Join(c.Root, filepath.FromSlash(rel)) }

// Author returns the configured author or the git user name.
func (c *Config) Author() string {
	if c.Project.Author != "git" && c.Project.Author != "" {
		return c.Project.Author
	}
	if c.Root != "" {
		if n := gitx.UserName(c.Root); n != "" {
			return n
		}
	}
	return "unknown"
}

// StatusIndex returns the position of a status, -1 when unknown.
func (c *Config) StatusIndex(status string) int {
	for i, s := range c.Decision.Statuses {
		if s == status {
			return i
		}
	}
	return -1
}

// Has reports whether list contains v.
func Has(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

var topLevelKey = func(key string) *regexp.Regexp {
	return regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(key) + `\s*=.*$`)
}

// SetTopLevel writes `key = "value"` in a project configuration file: the existing line is
// replaced, otherwise the line is added after the `kahdocs` constraint (or at the top).
func SetTopLevel(path, key, value string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	text := strings.ReplaceAll(string(raw), "\r\n", "\n")
	line := fmt.Sprintf("%s = %q", key, value)
	if rx := topLevelKey(key); rx.MatchString(text) {
		text = rx.ReplaceAllLiteralString(text, line)
	} else if loc := topLevelKey("kahdocs").FindStringIndex(text); loc != nil {
		text = text[:loc[1]] + "\n" + line + text[loc[1]:]
	} else {
		text = line + "\n" + text
	}
	return os.WriteFile(path, []byte(text), 0o644)
}
