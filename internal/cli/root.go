// Package cli wires the kd commands. Commands produce a value rendered as text or JSON.
package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/kahojin/kahdocs/internal/version"
)

// Exit codes.
const (
	ExitOK     = 0
	ExitFailed = 1 // a check failed
	ExitError  = 2 // usage, configuration or command error
)

// exitError carries an exit code through cobra.
type exitError struct {
	code int
	err  error
}

func (e *exitError) Error() string { return e.err.Error() }

// failed makes a command exit with ExitFailed after printing its output.
var errFailed = errors.New("failed")

type app struct {
	out     io.Writer
	errOut  io.Writer
	json    bool
	workDir string
}

// Texter is implemented by results that have a text rendering.
type Texter interface {
	Text() string
}

// emit prints a result as JSON (--json) or text.
func (a *app) emit(v any) error {
	if a.json {
		enc := json.NewEncoder(a.out)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		return enc.Encode(v)
	}
	switch t := v.(type) {
	case Texter:
		if s := t.Text(); s != "" {
			fmt.Fprintln(a.out, s)
		}
	case string:
		if t != "" {
			fmt.Fprintln(a.out, t)
		}
	default:
		fmt.Fprintln(a.out, v)
	}
	return nil
}

func newRoot(a *app) *cobra.Command {
	root := &cobra.Command{
		Use:           "kd",
		Short:         "Kahdocs: specs and decisions as the single source of truth",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.PersistentFlags().BoolVar(&a.json, "json", false, "JSON output")
	root.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "print the kd version",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.emit(versionResult{Version: version.Version})
		},
	})
	for _, add := range commands {
		root.AddCommand(add(a))
	}
	return root
}

type versionResult struct {
	Version string `json:"version"`
}

func (v versionResult) Text() string { return "kd " + v.Version }

// commands registered by the other files of the package.
var commands []func(*app) *cobra.Command

// Run executes kd with the given arguments and returns the exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	wd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return ExitError
	}
	return RunIn(wd, args, stdout, stderr)
}

// RunIn executes kd as if started from dir (used by tests).
func RunIn(dir string, args []string, stdout, stderr io.Writer) int {
	a := &app{out: stdout, errOut: stderr, workDir: dir}
	root := newRoot(a)
	root.SetArgs(args)
	root.SetOut(stdout)
	root.SetErr(stderr)
	err := root.Execute()
	if err == nil {
		return ExitOK
	}
	if errors.Is(err, errFailed) {
		return ExitFailed
	}
	var ee *exitError
	if errors.As(err, &ee) {
		fmt.Fprintln(stderr, "error:", ee.err)
		return ee.code
	}
	fmt.Fprintln(stderr, "error:", err)
	return ExitError
}
