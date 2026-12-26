package cli

import (
	"flag"
	"fmt"
	"io"

	"github.com/fecailabs/onionwalk/internal/version"
)

func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		Usage(stderr)
		return 2
	}
	switch args[0] {
	case "walk":
		return runWalk(args[1:], stdout, stderr)
	case "check":
		return runCheck(args[1:], stdout, stderr)
	case "links":
		return runLinks(args[1:], stdout, stderr)
	case "-version", "--version", "version":
		fmt.Fprintf(stdout, "onionwalk %s\n", version.Version)
		return 0
	case "help", "-h", "--help":
		Usage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "onionwalk: unknown mode %q\n\n", args[0])
		Usage(stderr)
		return 2
	}
}

func Usage(w io.Writer) {
	fmt.Fprintf(w, usageText, version.Version)
}

const usageText = `onionwalk %s - crawl .onion services through a SOCKS5 proxy

Usage:
  onionwalk walk --url http://foo.onion/ [flags]
  onionwalk check -f list.txt [flags]
  onionwalk links -f page.html [flags]
  onionwalk -version

Modes:
  walk    breadth-first crawl staying on .onion hosts
  check   probe every .onion URL in a list for availability
  links   extract links and title from a saved HTML file

Flags:
  --url address       seed .onion URL for walk, base URL for links
  --depth n           maximum crawl depth (walk, default 1)
  --max n             maximum pages to fetch (walk, default 25)
  -f path             input file: URL list for check, HTML for links
  -c n                concurrent fetches (default 4)
  -t duration         per request timeout (default 30s)
  --proxy address     SOCKS5 proxy address (default 127.0.0.1:9050)
  --proxy-auth u:p    SOCKS5 username/password authentication
  --json              print JSON instead of text
  -o path             write output to path instead of stdout
  -q                  suppress progress output on stderr
  -version            print the onionwalk version
`

func newFlagSet(name string, stderr io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	return fs
}

func parseFlags(fs *flag.FlagSet, args []string, stderr io.Writer) int {
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "onionwalk: unexpected argument %q\n", fs.Arg(0))
		return 2
	}
	return 0
}
