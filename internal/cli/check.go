package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/kahojin/kahdocs/internal/checks"
)

func init() { commands = append(commands, checkCommand) }

type checkResult checks.Result

func (r checkResult) Text() string {
	var out []string
	for _, f := range r.Findings {
		loc := f.File
		if f.Line > 0 {
			loc = fmt.Sprintf("%s:%d", f.File, f.Line)
		}
		out = append(out, fmt.Sprintf("%-7s %s  %s", strings.ToUpper(f.Level), loc, f.Msg))
	}
	scope := ""
	if r.Base != "" {
		scope = " (since merge-base with " + r.Base + ")"
	}
	out = append(out, fmt.Sprintf("%d document(s) — %d error(s), %d warning(s)%s", r.Docs, r.Errors, r.Warnings, scope))
	return strings.Join(out, "\n")
}

func checkCommand(a *app) *cobra.Command {
	var opts checks.Options
	var strict bool
	cmd := &cobra.Command{
		Use:   "check",
		Short: "run every coherence check (read-only); exit 1 on error",
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, args []string) error {
			cfg, err := a.config()
			if err != nil {
				return err
			}
			res, err := checks.Run(cfg, opts)
			if err != nil {
				return err
			}
			if err := a.emit(checkResult(res)); err != nil {
				return err
			}
			if res.Errors > 0 || (strict && res.Warnings > 0) {
				return errFailed
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&opts.Base, "base", "", "also check every commit since the merge-base with this revision")
	cmd.Flags().BoolVar(&strict, "strict", false, "fail on warnings too")
	return cmd
}
