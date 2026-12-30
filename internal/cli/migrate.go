package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/kahojin/kahdocs/internal/config"
	"github.com/kahojin/kahdocs/internal/engine"
	"github.com/kahojin/kahdocs/internal/gitx"
	"github.com/kahojin/kahdocs/internal/index"
	"github.com/kahojin/kahdocs/internal/integrate"
	"github.com/kahojin/kahdocs/internal/migrate"
	"github.com/kahojin/kahdocs/internal/version"
)

func init() { commands = append(commands, migrateCommand) }

type migrateResult struct {
	*migrate.Plan
	Records []engine.RecordResult `json:"records,omitempty"`
	Synced  []engine.Change       `json:"synced,omitempty"`
}

func (r migrateResult) Text() string {
	var out []string
	verb := "migrated"
	if r.DryRun {
		verb = "would migrate"
	}
	out = append(out, fmt.Sprintf("%s %d decision(s), %d spec/convention(s), %d other file(s) with references", verb, len(r.Decisions), len(r.Docs), len(r.Rewritten)))
	for _, m := range r.Decisions {
		out = append(out, fmt.Sprintf("  %s -> %s  %s", m.Old, m.New, m.To))
	}
	for _, d := range r.Docs {
		out = append(out, "  doc   "+d)
	}
	for _, f := range r.Rewritten {
		out = append(out, "  refs  "+f)
	}
	for _, s := range r.Stale {
		out = append(out, "  stale "+s)
	}
	for _, rec := range r.Records {
		if rec.Entry != "" || rec.Note != "" {
			out = append(out, fmt.Sprintf("  %s: %s%s", rec.Doc, strings.TrimSpace(rec.Entry), rec.Note))
		}
	}
	for _, c := range r.Synced {
		out = append(out, "  "+c.String())
	}
	if r.DryRun {
		out = append(out, "", "configuration (.kahdocs/config.toml):", strings.TrimRight(r.Config, "\n"))
	}
	for _, n := range r.Notices {
		out = append(out, "notice   "+n)
	}
	return strings.Join(out, "\n")
}

func migrateCommand(a *app) *cobra.Command {
	var from string
	var opts migrate.Options
	cmd := &cobra.Command{
		Use:   "migrate --from v0.3",
		Short: "convert a Kahdocs 0.3 project: ids (old ones kept as aliases), layout, dated history, references",
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, args []string) error {
			if from != "v0.3" {
				return fmt.Errorf("--from v0.3 is the only source supported")
			}
			root, err := gitx.Toplevel(a.workDir)
			if err != nil {
				return fmt.Errorf("not inside a git repository: %s", a.workDir)
			}
			opts.Constraint = constraint()
			opts.KdVersion = version.Release()
			plan, err := migrate.Run(root, opts)
			if err != nil {
				return err
			}
			res := migrateResult{Plan: plan}
			if plan.DryRun {
				return a.emit(res)
			}
			cfg, err := config.Load(root)
			if err != nil {
				return err
			}
			e, err := engine.Open(cfg)
			if err != nil {
				return err
			}
			for _, rel := range plan.Docs {
				d, err := index.Load(cfg, cfg.Abs(rel))
				if err != nil || d == nil {
					continue
				}
				rec, err := e.Record(d.ID(), false)
				if err != nil {
					plan.Notices = append(plan.Notices, fmt.Sprintf("%s: not recorded: %v", rel, err))
					continue
				}
				res.Records = append(res.Records, rec)
			}
			r, err := integrate.Sync(cfg, true)
			res.Synced = r.Changes
			plan.Notices = append(plan.Notices, r.Notices...)
			if err != nil {
				_ = a.emit(res)
				return err
			}
			return a.emit(res)
		},
	}
	cmd.Flags().StringVar(&from, "from", "", "source version (v0.3)")
	cmd.Flags().StringVar(&opts.LegacyConfig, "legacy-config", "", "0.3 docs.toml, relative to the repository (default docs/_meta/docs.toml)")
	cmd.Flags().BoolVar(&opts.DryRun, "dry-run", false, "print the plan, write nothing")
	cmd.Flags().StringVar(&opts.Timezone, "timezone", "", "IANA zone of the project (e.g. Europe/Paris); default: system zone")
	return cmd
}
