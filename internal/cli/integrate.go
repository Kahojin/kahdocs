package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/kahojin/kahdocs/internal/config"
	"github.com/kahojin/kahdocs/internal/engine"
	"github.com/kahojin/kahdocs/internal/gitx"
	"github.com/kahojin/kahdocs/internal/integrate"
	"github.com/kahojin/kahdocs/internal/version"
)

func init() {
	commands = append(commands, initCommand, syncCommand, mergeDriverCommand, hookCommand)
	afterWrite = func(cfg *config.Config) ([]engine.Change, error) {
		r, err := integrate.Sync(cfg, false)
		return r.Changes, err
	}
}

type syncResult integrate.Report

func (r syncResult) Text() string {
	var out []string
	for _, c := range r.Changes {
		out = append(out, c.String())
	}
	for _, n := range r.Notices {
		out = append(out, "notice   "+n)
	}
	if len(out) == 0 {
		return "up to date"
	}
	return strings.Join(out, "\n")
}

// constraint returns the default version constraint written by kd init (same minor version).
func constraint() string {
	v, err := version.Parse(version.Version)
	if err != nil || len(v) < 2 {
		return ""
	}
	return fmt.Sprintf(">=%d.%d,<%d.%d", v[0], v[1], v[0], v[1]+1)
}

func initCommand(a *app) *cobra.Command {
	var docsRoot string
	cmd := &cobra.Command{
		Use:   "init",
		Short: "set up Kahdocs in the current git repository",
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, args []string) error {
			root, err := gitx.Toplevel(a.workDir)
			if err != nil {
				return fmt.Errorf("not inside a git repository: %s", a.workDir)
			}
			path := filepath.Join(root, config.Dir, config.File)
			if _, err := os.Stat(path); err == nil {
				return &exitError{ExitError, fmt.Errorf("%s/%s already exists: use `kd sync`", config.Dir, config.File)}
			}
			text := fmt.Sprintf("# Kahdocs project configuration: overrides of the defaults (`kd config` prints them all).\nkahdocs = %q\nkd_version = %q\nschema_version = 1\n", constraint(), version.Release())
			if docsRoot != "" && docsRoot != "docs" {
				text += fmt.Sprintf("\n[project]\ndocs_root = %q\n", strings.Trim(filepath.ToSlash(docsRoot), "/"))
			}
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
				return err
			}
			cfg, err := config.Load(root)
			if err != nil {
				return err
			}
			r, err := integrate.Sync(cfg, true)
			r.Changes = append([]engine.Change{{Action: "created", Path: config.Dir + "/" + config.File}}, r.Changes...)
			if err != nil {
				_ = a.emit(syncResult(r))
				return err
			}
			r.Notices = append(r.Notices, "review .kahdocs/config.toml (timezone, folders, exclusions), run `kd check`, then commit")
			return a.emit(syncResult(r))
		},
	}
	cmd.Flags().StringVar(&docsRoot, "docs-root", "", "docs root relative to the repository (default: docs)")
	return cmd
}

func syncCommand(a *app) *cobra.Command {
	var quiet bool
	cmd := &cobra.Command{
		Use:   "sync",
		Short: "regenerate rules, skills, system doc, settings entries, git attributes, hooks and merge driver",
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, args []string) error {
			cfg, err := a.config()
			if err != nil {
				if quiet && errors.Is(err, config.ErrNoProject) {
					return nil // SessionStart hook in a repository without Kahdocs
				}
				return err
			}
			r, err := integrate.Sync(cfg, true)
			if err != nil {
				return err
			}
			if quiet && !a.json {
				return nil
			}
			return a.emit(syncResult(r))
		},
	}
	cmd.Flags().BoolVar(&quiet, "quiet", false, "print nothing (session hooks)")
	return cmd
}

func mergeDriverCommand(a *app) *cobra.Command {
	return &cobra.Command{
		Use:    "merge-driver <base> <ours> <theirs> [<path>]",
		Short:  "git merge driver: three-way merge, union of history entries",
		Hidden: true,
		Args:   cobra.RangeArgs(3, 4),
		RunE: func(c *cobra.Command, args []string) error {
			cfg, err := config.Load(a.workDir)
			if err != nil {
				cfg = nil // plain three-way merge
			}
			conflicts, err := integrate.Merge(cfg, args[0], args[1], args[2])
			if err != nil {
				return err
			}
			if conflicts > 0 {
				return errFailed
			}
			return nil
		},
	}
}

func hookCommand(a *app) *cobra.Command {
	cmd := &cobra.Command{Use: "hook", Short: "git hooks", Hidden: true}
	cmd.AddCommand(&cobra.Command{
		Use:  "prepare-commit-msg <file> [<source> [<sha>]]",
		Args: cobra.RangeArgs(1, 3),
		RunE: func(c *cobra.Command, args []string) error {
			cfg, err := config.Load(a.workDir)
			if err != nil {
				return nil // never block a commit
			}
			if err := integrate.PrepareCommitMsg(cfg, args[0]); err != nil {
				fmt.Fprintln(a.errOut, "kd: trailers not added:", err)
			}
			return nil
		},
	})
	return cmd
}
