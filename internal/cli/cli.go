package cli

import (
	"fmt"
	"io"
)

const Version = "0.1.0"

const usageText = `usage: metagrub <mode> [flags]

modes:
  crawl <url>     crawl a page for linked documents and extract their metadata
  read <file>     extract metadata from one local document
  summary <file>  aggregate authors and producers from a findings JSON file, - reads stdin

flags:
  --depth n       crawl recursion depth for same-host pages (default 1)
  --types list    comma separated document extensions (default pdf,doc,docx,xls,xlsx,ppt,pptx,odt)
  -c n            concurrent document downloads (default 8)
  -t duration     per request timeout (default 30s)
  --max-size n    maximum document size in bytes (default 20971520)
  --json          print findings as JSON
  -o path         write a findings JSON document to path
  -q              quiet, suppress progress output on stderr
  -nc             disable colored output
  -version        print version and exit

metagrub is for authorised security testing and research only.`

func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, usageText)
		return 2
	}
	switch args[0] {
	case "-version", "--version":
		fmt.Fprintf(stdout, "metagrub %s\n", Version)
		return 0
	case "read":
		return runRead(args[1:], stdout, stderr)
	case "crawl":
		return runCrawlMode(args[1:], stdout, stderr)
	case "summary":
		return runSummary(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "metagrub: unknown mode %q\n\n", args[0])
		fmt.Fprintln(stderr, usageText)
		return 2
	}
}
