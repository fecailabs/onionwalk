package cli

import (
	"fmt"
	"io"
)

func runLinks(args []string, stdout, stderr io.Writer) int {
	fmt.Fprintln(stderr, "onionwalk: links is not implemented yet")
	return 1
}
