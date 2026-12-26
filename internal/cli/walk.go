package cli

import (
	"fmt"
	"io"
)

func runWalk(args []string, stdout, stderr io.Writer) int {
	fmt.Fprintln(stderr, "onionwalk: walk is not implemented yet")
	return 1
}
