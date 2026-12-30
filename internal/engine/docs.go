package engine

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/kahojin/kahdocs/internal/index"
)

// NewDoc creates a spec, convention or other document from its template.
func (e *Engine) NewDoc(typeName, id, title string, code []string, purpose string) (*index.Document, error) {
	cfg := e.Cfg
	t, ok := cfg.Types[typeName]
	if !ok || t.Decision {
		return nil, refuse("unknown document type '%s'", typeName)
	}
	if r := cfg.Rx.TypeID[typeName]; r != nil && !r.MatchString(id) {
		return nil, refuse("id '%s' does not match %s", id, t.IDPattern)
	}
	if strings.TrimSpace(title) == "" {
		return nil, refuse("a title is required")
	}
	if e.X.Get(id) != nil {
		return nil, refuse("id '%s' already exists", id)
	}
	for _, f := range t.Required {
		if f == "code" && len(code) == 0 {
			return nil, refuse("a '%s' needs --code <glob> [<glob> …]", typeName)
		}
		if f == "purpose" && purpose == "" {
			return nil, refuse("a '%s' needs --purpose \"…\"", typeName)
		}
	}
	folder := cfg.TypeFolder(typeName)
	if folder == "" {
		folder = cfg.DocsRoot()
	}
	path := filepath.Join(folder, filepath.FromSlash(id)+".md")
	if _, err := os.Stat(path); err == nil {
		return nil, refuse("file already exists: %s", cfg.Rel(path))
	}
	now := cfg.NowMinute()
	text, err := e.template(typeName, map[string]string{
		"id": id, "title": title, "author": cfg.Author(), "stamp": cfg.FormatStamp(now),
		"created": cfg.FormatInstant(now), "code": strings.Join(code, " "), "purpose": purpose,
	})
	if err != nil {
		return nil, err
	}
	d, err := e.add(path, text)
	if err != nil {
		return nil, err
	}
	return d, e.write(d, true)
}
