// Command kd is the Kahdocs command-line tool.
package main

import (
	"os"

	"github.com/kahojin/kahdocs/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
