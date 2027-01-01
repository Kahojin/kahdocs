package cli

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/kahojin/kahdocs/internal/config"
	"github.com/kahojin/kahdocs/internal/gitx"
	"github.com/kahojin/kahdocs/internal/refs"
)

func init() { commands = append(commands, ignoreCommand) }

type ignoreResult struct {
	Ignored []refs.Ignore `json:"ignored"`
	Note    string        `json:"note,omitempty"`
}

func (r ignoreResult) Text() string {
	var out []string
	if r.Note != "" {
		out = append(out, r.Note)
	}
	for _, ig := range r.Ignored {
		line := fmt.Sprintf("  %s  %s", ig.ID, ig.File)
		if ig.Reason != "" {
			line += "  — " + ig.Reason
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

// repoRel turns a path given on the command line into a repository-relative slash path. A relative
// path is resolved with git's own prefix of the working directory, so short (8.3) and long forms
// of the same folder agree.
func repoRel(cfg *config.Config, workDir, p string) string {
	if filepath.IsAbs(p) {
		if rel, err := filepath.Rel(workDir, p); err == nil && !strings.HasPrefix(rel, "..") {
			p = rel
		} else {
			return cfg.Rel(filepath.Clean(p))
		}
	}
	prefix, err := gitx.Run(workDir, "rev-parse", "--show-prefix")
	if err != nil {
		return cfg.Rel(filepath.Join(workDir, p))
	}
	return path.Clean(strings.TrimSpace(prefix) + filepath.ToSlash(p))
}

func ignoreCommand(a *app) *cobra.Command {
	var list, remove bool
	var reason string
	cmd := &cobra.Command{
		Use:   "ignore <id> <file> | --list | --remove <id> <file>",
		Short: "declare that a decision id found in one file is not a decision reference",
		RunE: func(c *cobra.Command, args []string) error {
			cfg, err := a.config()
			if err != nil {
				return err
			}
			current, err := refs.LoadIgnores(cfg)
			if err != nil {
				return &exitError{ExitError, fmt.Errorf("%s/%s: %w", config.Dir, refs.IgnoreFile, err)}
			}
			if list {
				if len(args) > 0 {
					return fmt.Errorf("--list takes no argument")
				}
				res := ignoreResult{Ignored: current}
				if res.Ignored == nil {
					res.Ignored = []refs.Ignore{}
				}
				res.Note = fmt.Sprintf("%d ignored reference(s)", len(current))
				return a.emit(res)
			}
			if len(args) != 2 {
				return fmt.Errorf("usage: kd ignore <id> <file>")
			}
			id, file := args[0], repoRel(cfg, a.workDir, args[1])
			if remove {
				var kept []refs.Ignore
				found := false
				for _, ig := range current {
					if ig.ID == id && ig.File == file {
						found = true
						continue
					}
					kept = append(kept, ig)
				}
				if !found {
					return &exitError{ExitError, fmt.Errorf("%s in %s is not ignored", id, file)}
				}
				if err := refs.SaveIgnores(cfg, kept); err != nil {
					return err
				}
				return a.emit(ignoreResult{Ignored: []refs.Ignore{{ID: id, File: file}}, Note: "no longer ignored:"})
			}
			for _, ig := range current {
				if ig.ID == id && ig.File == file {
					return a.emit(ignoreResult{Ignored: []refs.Ignore{ig}, Note: "already ignored:"})
				}
			}
			if _, err := gitx.Run(cfg.Root, "ls-files", "--error-unmatch", "--", file); err != nil {
				return &exitError{ExitError, fmt.Errorf("%s is not tracked by git", file)}
			}
			ids, err := refs.FileDecisionIDs(cfg, file)
			if err != nil {
				return err
			}
			if !ids[id] {
				return &exitError{ExitError, fmt.Errorf("kd detects no reference %s in %s: nothing to ignore", id, file)}
			}
			entry := refs.Ignore{ID: id, File: file, Reason: reason}
			if err := refs.SaveIgnores(cfg, append(current, entry)); err != nil {
				return err
			}
			return a.emit(ignoreResult{Ignored: []refs.Ignore{entry}, Note: fmt.Sprintf("ignored (in %s/%s):", config.Dir, refs.IgnoreFile)})
		},
	}
	cmd.Flags().BoolVar(&list, "list", false, "list the ignored references")
	cmd.Flags().BoolVar(&remove, "remove", false, "stop ignoring <id> in <file>")
	cmd.Flags().StringVar(&reason, "reason", "", "why this is not a decision reference")
	return cmd
}
