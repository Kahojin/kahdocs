package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/kahojin/kahdocs/internal/config"
	"github.com/kahojin/kahdocs/internal/engine"
)

// changesResult reports the files written by a command.
type changesResult struct {
	Created []engine.DecisionRow  `json:"created,omitempty"`
	Records []engine.RecordResult `json:"records,omitempty"`
	Changes []engine.Change       `json:"changes"`
	Synced  []engine.Change       `json:"synced,omitempty"`
	Note    string                `json:"note,omitempty"`
}

func (r changesResult) Text() string {
	var out []string
	for _, c := range r.Created {
		out = append(out, fmt.Sprintf("%s  %s  %s", c.ID, c.Status, c.File))
	}
	for _, rec := range r.Records {
		if rec.Entry != "" {
			out = append(out, fmt.Sprintf("%s: %s", rec.File, strings.TrimSpace(rec.Entry)))
		} else if rec.Note != "" {
			out = append(out, fmt.Sprintf("%s: %s", rec.Doc, rec.Note))
		}
	}
	for _, c := range r.Changes {
		out = append(out, c.String())
	}
	for _, c := range r.Synced {
		out = append(out, c.String())
	}
	if r.Note != "" {
		out = append(out, r.Note)
	}
	return strings.Join(out, "\n")
}

// mutate opens the engine, runs fn, syncs generated files and emits the changes.
func (a *app) mutate(fn func(e *engine.Engine, r *changesResult) error) error {
	cfg, err := a.config()
	if err != nil {
		return err
	}
	e, err := engine.Open(cfg)
	if err != nil {
		return err
	}
	res := changesResult{Changes: []engine.Change{}}
	runErr := fn(e, &res)
	res.Changes = append(res.Changes, e.Changes...)
	if runErr != nil {
		if len(res.Changes) > 0 {
			_ = a.emit(res)
		}
		return runErr
	}
	synced, err := afterWrite(cfg)
	if err != nil {
		return err
	}
	res.Synced = synced
	return a.emit(res)
}

// afterWrite regenerates the files derived from the docs (set by the sync command file).
var afterWrite = func(cfg *config.Config) ([]engine.Change, error) { return nil, nil }

func init() {
	commands = append(commands, decisionCommand, docCommand, specCommand, cleanCommand)
}

func decisionCommand(a *app) *cobra.Command {
	cmd := &cobra.Command{Use: "decision", Short: "create decisions and move them through their lifecycle"}

	var nd engine.NewDecisionOpts
	newCmd := &cobra.Command{
		Use:   "new <title…>",
		Short: "create a decision (open by default)",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			nd.Title = strings.Join(args, " ")
			return a.mutate(func(e *engine.Engine, r *changesResult) error {
				d, err := e.NewDecision(nd)
				if err == nil {
					r.Created = append(r.Created, engine.Row(d))
					e.Changes = nil // the created file is reported in Created
				}
				return err
			})
		},
	}
	newCmd.Flags().StringSliceVar(&nd.Targets, "targets", nil, "spec/convention ids it will land in")
	newCmd.Flags().StringVar(&nd.Plan, "plan", "", "plan label")
	newCmd.Flags().StringVar(&nd.Priority, "priority", "", "priority")
	newCmd.Flags().StringVar(&nd.Status, "status", "", "initial status (open or proposed)")
	newCmd.Flags().StringSliceVar(&nd.Supersedes, "supersedes", nil, "ids of the decisions it replaces")

	ids := func(use, short string, fn func(e *engine.Engine, ids []string) error) *cobra.Command {
		return &cobra.Command{
			Use: use + " <id>…", Short: short, Args: cobra.MinimumNArgs(1),
			RunE: func(c *cobra.Command, args []string) error {
				return a.mutate(func(e *engine.Engine, r *changesResult) error { return fn(e, args) })
			},
		}
	}

	var io engine.ImplementOpts
	implement := &cobra.Command{
		Use:   "implement <id>",
		Short: "mark an accepted decision implemented and link it into the sections it shapes",
		Args:  cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			return a.mutate(func(e *engine.Engine, r *changesResult) error { return e.Implement(args[0], io) })
		},
	}
	implement.Flags().StringArrayVar(&io.In, "in", nil, "<doc-id>#<key> section citing it (repeatable)")
	implement.Flags().BoolVar(&io.NoCite, "no-cite", false, "implemented without any section citing it")

	var by []string
	supersede := &cobra.Command{
		Use:   "supersede <old-id> --by <id>…",
		Short: "declare that decisions replace another one",
		Args:  cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			if len(by) == 0 {
				return fmt.Errorf("--by is required")
			}
			return a.mutate(func(e *engine.Engine, r *changesResult) error { return e.Supersede(args[0], by) })
		},
	}
	supersede.Flags().StringSliceVar(&by, "by", nil, "replacing decision ids")

	var into []string
	split := &cobra.Command{
		Use:   "split <id> --into <title> --into <title>…",
		Short: "replace a decision by several new proposed ones",
		Args:  cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			return a.mutate(func(e *engine.Engine, r *changesResult) error {
				docs, err := e.Split(args[0], into)
				for _, d := range docs {
					r.Created = append(r.Created, engine.Row(d))
				}
				e.Changes = nil
				return err
			})
		},
	}
	split.Flags().StringArrayVar(&into, "into", nil, "title of a new decision (repeatable)")

	var f engine.Filter
	list := &cobra.Command{
		Use:   "list",
		Short: "list decisions (by priority, then status)",
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, args []string) error {
			cfg, err := a.config()
			if err != nil {
				return err
			}
			e, err := engine.Open(cfg)
			if err != nil {
				return err
			}
			return a.emit(rowsResult(engine.List(cfg, e.X, f)))
		},
	}
	list.Flags().StringSliceVar(&f.Statuses, "status", nil, "statuses (\"pending\" = all pending statuses)")
	list.Flags().StringVar(&f.Scope, "scope", "", "doc id: decisions targeting it, its parents or children")
	list.Flags().StringVar(&f.Plan, "plan", "", "plan label")
	list.Flags().StringVar(&f.Priority, "priority", "", "priority")

	show := &cobra.Command{
		Use:   "show <id>",
		Short: "show a decision and the sections citing it",
		Args:  cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			cfg, err := a.config()
			if err != nil {
				return err
			}
			e, err := engine.Open(cfg)
			if err != nil {
				return err
			}
			v, err := e.Show(args[0])
			if err != nil {
				return err
			}
			return a.emit(showResult(v))
		},
	}

	cmd.AddCommand(newCmd,
		ids("propose", "move open decisions to proposed", func(e *engine.Engine, ids []string) error { return e.Propose(ids) }),
		ids("accept", "accept decisions (user approval required)", func(e *engine.Engine, ids []string) error { return e.Accept(ids) }),
		implement, supersede, split,
		ids("revoke", "revoke decisions (user approval required)", func(e *engine.Engine, ids []string) error { return e.Revoke(ids) }),
		list, show,
	)
	return cmd
}

type rowsResult []engine.DecisionRow

func (r rowsResult) Text() string {
	out := []string{fmt.Sprintf("%d decision(s)", len(r))}
	for _, d := range r {
		line := fmt.Sprintf("  %s  %-11s %-6s %s", d.ID, d.Status, d.Priority, d.Title)
		if len(d.Targets) > 0 {
			line += "  [" + strings.Join(d.Targets, " ") + "]"
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

type showResult engine.DecisionView

func (v showResult) Text() string {
	out := []string{fmt.Sprintf("%s  %s · %s — %s", v.ID, v.Status, v.Priority, v.Title), "file: " + v.File}
	for _, k := range []string{"created", "status_at", "targets", "plan", "supersedes", "superseded_by", "implemented_at", "approved_by", "approved_at", "aliases"} {
		if val := v.Header[k]; val != "" {
			out = append(out, k+": "+val)
		}
	}
	if len(v.ReplacedBy) > 0 {
		out = append(out, "replaced by: "+strings.Join(v.ReplacedBy, " "))
	}
	if len(v.CitedBy) == 0 {
		out = append(out, "cited by: none")
	}
	for _, c := range v.CitedBy {
		out = append(out, fmt.Sprintf("cited by: %s#%s (%s:%d)", c.Doc, c.Key, c.File, c.Line))
	}
	return strings.Join(out, "\n")
}

func docCommand(a *app) *cobra.Command {
	cmd := &cobra.Command{Use: "doc", Short: "create specs, conventions and other documents"}
	var code []string
	var purpose string
	newCmd := &cobra.Command{
		Use:   "new <type> <id> <title…>",
		Short: "create a document from its template",
		Args:  cobra.MinimumNArgs(3),
		RunE: func(c *cobra.Command, args []string) error {
			return a.mutate(func(e *engine.Engine, r *changesResult) error {
				_, err := e.NewDoc(args[0], args[1], strings.Join(args[2:], " "), code, purpose)
				return err
			})
		},
	}
	newCmd.Flags().StringArrayVar(&code, "code", nil, "code glob covered by the document (repeatable; braces allowed)")
	newCmd.Flags().StringVar(&purpose, "purpose", "", "purpose (type other)")
	cmd.AddCommand(newCmd)
	return cmd
}

func specCommand(a *app) *cobra.Command {
	cmd := &cobra.Command{Use: "spec", Short: "record and inspect the decision links of specs and conventions"}
	record := func(verified bool) func(c *cobra.Command, args []string) error {
		return func(c *cobra.Command, args []string) error {
			return a.mutate(func(e *engine.Engine, r *changesResult) error {
				for _, id := range args {
					rec, err := e.Record(id, verified)
					if err != nil {
						return err
					}
					r.Records = append(r.Records, rec)
				}
				return nil
			})
		}
	}
	cmd.AddCommand(
		&cobra.Command{Use: "record <id>…", Short: "write the history entry for the marker changes and stamp the markers",
			Args: cobra.MinimumNArgs(1), RunE: record(false)},
		&cobra.Command{Use: "verify <id>…", Short: "acknowledge that a drifting spec is still accurate",
			Args: cobra.MinimumNArgs(1), RunE: record(true)},
		&cobra.Command{Use: "history <id>", Short: "replayed decision-link history, oldest first", Args: cobra.ExactArgs(1),
			RunE: func(c *cobra.Command, args []string) error {
				cfg, err := a.config()
				if err != nil {
					return err
				}
				e, err := engine.Open(cfg)
				if err != nil {
					return err
				}
				v, err := e.History(args[0])
				if err != nil {
					return err
				}
				return a.emit(historyResult(v))
			}},
	)
	return cmd
}

type historyResult engine.HistoryView

func (v historyResult) Text() string {
	out := []string{fmt.Sprintf("%s (%s)", v.Doc, v.File)}
	for _, e := range v.Entries {
		var parts []string
		switch {
		case e.Verified:
			parts = append(parts, "verified")
		case len(e.Ops) == 0:
			parts = append(parts, "created")
		}
		for _, op := range e.Ops {
			parts = append(parts, fmt.Sprintf("%s %s %s", op.Kind, op.Key, strings.Join(op.IDs, ",")))
		}
		out = append(out, fmt.Sprintf("  %s  %-12s %s", e.Stamp, e.Author, strings.Join(parts, " ; ")))
	}
	for _, i := range v.Issues {
		out = append(out, "  ! "+i)
	}
	return strings.Join(out, "\n")
}

func cleanCommand(a *app) *cobra.Command {
	var empty bool
	cmd := &cobra.Command{
		Use:   "clean --empty",
		Short: "remove empty decision folders",
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, args []string) error {
			if !empty {
				return fmt.Errorf("nothing to clean: pass --empty")
			}
			return a.mutate(func(e *engine.Engine, r *changesResult) error {
				err := e.CleanEmpty()
				if err == nil && len(e.Changes) == 0 {
					r.Note = "no empty folder"
				}
				return err
			})
		},
	}
	cmd.Flags().BoolVar(&empty, "empty", false, "remove empty folders under the decision folder")
	return cmd
}
