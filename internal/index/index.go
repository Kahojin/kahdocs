// Package index loads every document under the docs root: header, markers, history.
package index

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/kahojin/kahdocs/internal/config"
	"github.com/kahojin/kahdocs/internal/frontmatter"
	"github.com/kahojin/kahdocs/internal/history"
	"github.com/kahojin/kahdocs/internal/markers"
)

const bom = "\ufeff"

// Document is one indexed markdown file.
type Document struct {
	Path    string // absolute
	Rel     string // repo-relative, slash-separated
	Text    string
	Newline string
	Lines   []string
	BOM     bool
	Header  *frontmatter.Header
	Issues  []frontmatter.Issue
	Markers []markers.Marker
	History history.Section
}

// ID returns the header id.
func (d *Document) ID() string { return d.field("id") }

// Type returns the header type.
func (d *Document) Type() string { return d.field("type") }

// Title returns the header title.
func (d *Document) Title() string { return d.field("title") }

func (d *Document) field(k string) string {
	if d.Header == nil {
		return ""
	}
	return d.Header.Text(k)
}

// BodyStart is the first line after the header.
func (d *Document) BodyStart() int {
	if d.Header == nil {
		return 0
	}
	return d.Header.End + 1
}

// HasHistory reports whether the document has a history heading.
func (d *Document) HasHistory() bool { return d.History.Heading >= 0 }

// Render returns the document text from its lines (newline style kept, BOM dropped).
func (d *Document) Render() string {
	text := strings.Join(d.Lines, d.Newline)
	if strings.HasSuffix(d.Text, "\n") || d.Text == "" {
		text += d.Newline
	}
	return text
}

// Write saves the lines to Path.
func (d *Document) Write() error {
	text := d.Render()
	if err := os.WriteFile(d.Path, []byte(text), 0o644); err != nil {
		return err
	}
	d.Text = text
	return nil
}

// Index is the set of documents of the docs root.
type Index struct {
	Cfg      *config.Config
	Docs     []*Document
	Unheaded []string // .md files without front-matter
}

// ByID groups documents by id.
func (x *Index) ByID() map[string][]*Document {
	out := map[string][]*Document{}
	for _, d := range x.Docs {
		if id := d.ID(); id != "" {
			out[id] = append(out[id], d)
		}
	}
	return out
}

// Get returns the first document with this id (or nil).
func (x *Index) Get(id string) *Document {
	for _, d := range x.Docs {
		if d.ID() == id {
			return d
		}
	}
	return nil
}

// OfType returns the documents of a type.
func (x *Index) OfType(name string) []*Document {
	var out []*Document
	for _, d := range x.Docs {
		if d.Type() == name {
			out = append(out, d)
		}
	}
	return out
}

// Decisions returns the decision documents.
func (x *Index) Decisions() []*Document { return x.OfType(x.Cfg.MustDecisionType()) }

// Parse builds a document from its text (used for files and for blobs of other revisions).
// It returns nil when the text has no front-matter.
func Parse(cfg *config.Config, path, rel, text string) *Document {
	d := &Document{Path: path, Rel: rel, Text: text, Newline: "\n"}
	if strings.Contains(text, "\r\n") {
		d.Newline = "\r\n"
	}
	body := text
	if strings.HasPrefix(body, bom) {
		d.BOM = true
		body = body[len(bom):]
	}
	body = strings.ReplaceAll(body, "\r\n", "\n")
	d.Lines = strings.Split(strings.TrimSuffix(body, "\n"), "\n")
	if body == "" {
		d.Lines = nil
	}
	if !frontmatter.HasHeader(d.Lines, cfg.Header.Delimiter) {
		return nil
	}
	d.Header, d.Issues = frontmatter.Parse(d.Lines, cfg.Header.Delimiter)
	d.History.Heading = -1
	if d.BOM {
		d.Issues = append(d.Issues, frontmatter.Issue{Line: 0, Msg: "file starts with a UTF-8 byte order mark: remove it"})
	}
	if d.Header != nil && cfg.IsMarkerType(d.Type()) {
		ms, issues := markers.Parse(cfg, d.Lines, d.BodyStart())
		d.Markers = ms
		d.Issues = append(d.Issues, issues...)
		sec, issues := history.Find(cfg, d.Lines, d.BodyStart())
		d.History = sec
		d.Issues = append(d.Issues, issues...)
	}
	return d
}

// Load reads one file.
func Load(cfg *config.Config, path string) (*Document, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(cfg, path, cfg.Rel(path), string(raw)), nil
}

// Build indexes every .md file under the docs root (working tree, tracked or not).
func Build(cfg *config.Config) (*Index, error) {
	x := &Index{Cfg: cfg}
	root := cfg.DocsRoot()
	if _, err := os.Stat(root); err != nil {
		return x, nil
	}
	var paths []string
	err := filepath.WalkDir(root, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() && p != root && strings.HasPrefix(e.Name(), ".") {
			return filepath.SkipDir
		}
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
			paths = append(paths, p)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	for _, p := range paths {
		d, err := Load(cfg, p)
		if err != nil {
			return nil, err
		}
		if d == nil {
			x.Unheaded = append(x.Unheaded, cfg.Rel(p))
			continue
		}
		x.Docs = append(x.Docs, d)
	}
	return x, nil
}
