// Command snapdb previews a local app with an ephemeral database in KinD.
package main

import (
	"fmt"
	"io"
	"os"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes the CLI and returns the process exit code.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "--version" || args[0] == "-v") {
		_, _ = fmt.Fprintf(stdout, "snapdb %s\n", version)
		return 0
	}
	if len(args) > 0 {
		_, _ = fmt.Fprintf(stderr, "snapdb: unknown arguments %v\n", args)
		return 2
	}
	_, _ = fmt.Fprintln(stdout, "snapdb: not implemented yet")
	return 0
}
