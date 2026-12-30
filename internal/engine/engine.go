// Package engine performs the write operations of kd: documents, decision lifecycle, spec records.
// Every operation validates before writing and reports the files it changed. It never commits.
package engine

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/kahojin/kahdocs/internal/assets"
	"github.com/kahojin/kahdocs/internal/config"
	"github.com/kahojin/kahdocs/internal/gitx"
	"github.com/kahojin/kahdocs/internal/index"
)

// Change is one file operation performed by the engine.
type Change struct {
	Action string `json:"action"` // created | written | moved | removed-dir
	Path   string `json:"path"`
	To     string `json:"to,omitempty"`
}

func (c Change) String() string {
	if c.To != "" {
		return fmt.Sprintf("%-8s %s -> %s", c.Action, c.Path, c.To)
	}
	return fmt.Sprintf("%-8s %s", c.Action, c.Path)
}

// Engine holds the configuration and the index for one command.
type Engine struct {
	Cfg     *config.Config
	X       *index.Index
	Changes []Change
}

// Open indexes the docs root.
func Open(cfg *config.Config) (*Engine, error) {
	x, err := index.Build(cfg)
	if err != nil {
		return nil, err
	}
	return &Engine{Cfg: cfg, X: x}, nil
}

// Error is a refusal: nothing was written.
type Error struct{ Msg string }

func (e *Error) Error() string { return e.Msg }

func refuse(format string, args ...any) error { return &Error{fmt.Sprintf(format, args...)} }

// IsRefusal reports whether err is an engine refusal.
func IsRefusal(err error) bool {
	var e *Error
	return errors.As(err, &e)
}

func (e *Engine) note(action, path, to string) {
	for _, c := range e.Changes {
		if c.Action == action && c.Path == path && c.To == to {
			return
		}
	}
	e.Changes = append(e.Changes, Change{action, path, to})
}

// write saves a document and records the change.
func (e *Engine) write(d *index.Document, created bool) error {
	if err := os.MkdirAll(filepath.Dir(d.Path), 0o755); err != nil {
		return err
	}
	if err := d.Write(); err != nil {
		return err
	}
	if created {
		e.note("created", d.Rel, "")
	} else {
		e.note("written", d.Rel, "")
	}
	return nil
}

// move renames a file (git mv when tracked) and prunes emptied folders up to stop.
func (e *Engine) move(d *index.Document, newPath, stop string) error {
	if filepath.Clean(newPath) == filepath.Clean(d.Path) {
		return nil
	}
	if _, err := os.Stat(newPath); err == nil {
		return refuse("cannot move %s: %s already exists", d.Rel, e.Cfg.Rel(newPath))
	}
	if err := os.MkdirAll(filepath.Dir(newPath), 0o755); err != nil {
		return err
	}
	oldRel, newRel := d.Rel, e.Cfg.Rel(newPath)
	if _, err := gitx.Run(e.Cfg.Root, "ls-files", "--error-unmatch", "--", oldRel); err == nil {
		if _, err := gitx.Run(e.Cfg.Root, "mv", "--", oldRel, newRel); err != nil {
			return err
		}
	} else if err := os.Rename(d.Path, newPath); err != nil {
		return err
	}
	oldDir := filepath.Dir(d.Path)
	d.Path, d.Rel = newPath, newRel
	e.note("moved", oldRel, newRel)
	e.pruneEmpty(oldDir, stop)
	return nil
}

// pruneEmpty removes empty folders from dir up to (not including) stop.
func (e *Engine) pruneEmpty(dir, stop string) {
	stop = filepath.Clean(stop)
	for dir = filepath.Clean(dir); dir != stop && strings.HasPrefix(dir, stop+string(filepath.Separator)); dir = filepath.Dir(dir) {
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) > 0 {
			return
		}
		if err := os.Remove(dir); err != nil {
			return
		}
		e.note("removed-dir", e.Cfg.Rel(dir), "")
	}
}

// CleanEmpty removes every empty folder under the decision folder.
func (e *Engine) CleanEmpty() error {
	root := e.Cfg.DecisionDir()
	if _, err := os.Stat(root); err != nil {
		return nil
	}
	var dirs []string
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err == nil && d.IsDir() && p != root {
			dirs = append(dirs, p)
		}
		return err
	})
	if err != nil {
		return err
	}
	for i := len(dirs) - 1; i >= 0; i-- { // deepest first
		if entries, err := os.ReadDir(dirs[i]); err == nil && len(entries) == 0 {
			if err := os.Remove(dirs[i]); err == nil {
				e.note("removed-dir", e.Cfg.Rel(dirs[i]), "")
			}
		}
	}
	return nil
}

// EmptyDirs lists empty folders under the decision folder (read-only, for check).
func EmptyDirs(cfg *config.Config) []string {
	root := cfg.DecisionDir()
	var out []string
	_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || !d.IsDir() || p == root {
			return nil
		}
		if entries, err := os.ReadDir(p); err == nil && len(entries) == 0 {
			out = append(out, cfg.Rel(p))
		}
		return nil
	})
	return out
}

// template returns the project template override or the embedded one, placeholders filled.
func (e *Engine) template(typeName string, values map[string]string) (string, error) {
	raw, err := os.ReadFile(filepath.Join(e.Cfg.Root, config.Dir, "templates", typeName+".md"))
	if err != nil {
		raw, err = assets.Template(typeName)
		if err != nil {
			return "", refuse("no template for type '%s'", typeName)
		}
	}
	text := strings.ReplaceAll(string(raw), "\r\n", "\n")
	for k, v := range values {
		text = strings.ReplaceAll(text, "{{"+k+"}}", v)
	}
	var lines []string
	for _, l := range strings.Split(text, "\n") {
		lines = append(lines, strings.TrimRight(l, " "))
	}
	return strings.Join(lines, "\n"), nil
}

// add parses a freshly written file into the index.
func (e *Engine) add(path, text string) (*index.Document, error) {
	d := index.Parse(e.Cfg, path, e.Cfg.Rel(path), text)
	if d == nil {
		return nil, refuse("template for %s has no front-matter", e.Cfg.Rel(path))
	}
	e.X.Docs = append(e.X.Docs, d)
	return d, nil
}
