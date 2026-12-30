package cli

import (
	"errors"
	"fmt"

	"github.com/pelletier/go-toml/v2"
	"github.com/spf13/cobra"

	"github.com/kahojin/kahdocs/internal/config"
)

func init() {
	commands = append(commands, func(a *app) *cobra.Command {
		return &cobra.Command{
			Use:   "config",
			Short: "print the configuration in force (defaults merged with .kahdocs/config.toml)",
			Args:  cobra.NoArgs,
			RunE: func(cmd *cobra.Command, args []string) error {
				cfg, err := a.config()
				if err != nil {
					return err
				}
				if a.json {
					return a.emit(cfg.Merged)
				}
				out, err := toml.Marshal(cfg.Merged)
				if err != nil {
					return err
				}
				return a.emit(fmt.Sprintf("# root: %s\n%s", cfg.Root, out))
			},
		}
	})
}

// config loads the project configuration from the working directory.
func (a *app) config() (*config.Config, error) {
	cfg, err := config.Load(a.workDir)
	if err != nil {
		if errors.Is(err, config.ErrNoProject) {
			return nil, &exitError{code: ExitError, err: err}
		}
		return nil, err
	}
	return cfg, nil
}
