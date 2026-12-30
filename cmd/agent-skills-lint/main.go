package main

import (
	"fmt"
	"io"
	"os"

	"github.com/berquerant/agent-skills/internal/lintcli"
)

func main() {
	os.Exit(mainExit())
}

func mainExit() int {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "%s: %v\n", lintcli.DefaultCLIName, err)
		return 1
	}
	return 0
}

func run(args []string, out io.Writer) error {
	return lintcli.Run(args, out)
}
