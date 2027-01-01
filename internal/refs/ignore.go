package refs

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/pelletier/go-toml/v2"

	"github.com/kahojin/kahdocs/internal/config"
)

// IgnoreFile holds the references a project declared as not being decisions, in config.Dir.
const IgnoreFile = "ignore.toml"

const ignoreHeader = "# Managed by `kd ignore`: references that are not decisions (one id in one file). Review like code.\n"

// Ignore is one ignored reference: an id in a file.
type Ignore struct {
	ID     string `toml:"id" json:"id"`
	File   string `toml:"file" json:"file"`
	Reason string `toml:"reason,omitempty" json:"reason,omitempty"`
}

type ignoreDoc struct {
	Refs []Ignore `toml:"refs"`
}

// IgnorePath is the absolute path of the ignore list.
func IgnorePath(cfg *config.Config) string {
	return filepath.Join(cfg.Root, config.Dir, IgnoreFile)
}

// LoadIgnores reads the ignore list (empty when the file does not exist).
func LoadIgnores(cfg *config.Config) ([]Ignore, error) {
	raw, err := os.ReadFile(IgnorePath(cfg))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var doc ignoreDoc
	dec := toml.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&doc); err != nil {
		return nil, err
	}
	return doc.Refs, nil
}

// SaveIgnores writes the list sorted by file then id.
func SaveIgnores(cfg *config.Config, list []Ignore) error {
	sort.Slice(list, func(i, j int) bool {
		if list[i].File != list[j].File {
			return list[i].File < list[j].File
		}
		return list[i].ID < list[j].ID
	})
	body, err := toml.Marshal(ignoreDoc{Refs: list})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(IgnorePath(cfg)), 0o755); err != nil {
		return err
	}
	return os.WriteFile(IgnorePath(cfg), append([]byte(ignoreHeader), body...), 0o644)
}

func ignoreKey(file, id string) string { return file + "\x00" + id }

// ignoredSet returns the ignored (file, id) pairs; an unreadable list ignores nothing (check reports it).
func ignoredSet(cfg *config.Config) map[string]bool {
	list, _ := LoadIgnores(cfg)
	set := map[string]bool{}
	for _, ig := range list {
		set[ignoreKey(ig.File, ig.ID)] = true
	}
	return set
}

// FileDecisionIDs returns the decision ids (references and TODOs) kd detects in a file, whatever
// the ignore list says.
func FileDecisionIDs(cfg *config.Config, rel string) (map[string]bool, error) {
	data, err := os.ReadFile(cfg.Abs(rel))
	if err != nil {
		return nil, err
	}
	var found []Ref
	for i, line := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		ScanLine(cfg, line, rel, i, false, &found)
	}
	ids := map[string]bool{}
	for _, r := range found {
		if r.Kind == KindDecision || r.Kind == KindTodo {
			ids[r.Target] = true
		}
	}
	return ids, nil
}
