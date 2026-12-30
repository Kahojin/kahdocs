package cli

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/kahojin/kahdocs/internal/config"
	"github.com/kahojin/kahdocs/internal/version"
)

func init() { commands = append(commands, pinCommand) }

func pinCommand(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "pin [<version>]",
		Short: "set kd_version, the exact version the project launcher (.kahdocs/kd) runs",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			cfg, err := a.config()
			if err != nil {
				return err
			}
			v := version.Release()
			if len(args) == 1 {
				v = args[0]
			}
			if _, err := version.Parse(v); err != nil {
				return &exitError{ExitError, err}
			}
			if cfg.Kahdocs != "" {
				if ok, err := version.Satisfies(v, cfg.Kahdocs); err != nil || !ok {
					return &exitError{ExitError, fmt.Errorf("%s does not satisfy the project constraint kahdocs = %q: update it first", v, cfg.Kahdocs)}
				}
			}
			if err := config.SetTopLevel(filepath.Join(cfg.Root, config.Dir, config.File), "kd_version", v); err != nil {
				return err
			}
			return a.emit(fmt.Sprintf("kd_version = %q in %s/%s", v, config.Dir, config.File))
		},
	}
}
