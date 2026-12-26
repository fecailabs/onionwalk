package cli

import (
	"fmt"
	"io"
)

func runCheck(args []string, stdout, stderr io.Writer) int {
	fmt.Fprintln(stderr, "onionwalk: check is not implemented yet")
	return 1
}
