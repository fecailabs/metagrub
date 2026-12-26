package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/fecailabs/metagrub/internal/crawl"
	"github.com/fecailabs/metagrub/internal/docmeta"
	"github.com/fecailabs/metagrub/internal/report"
)

type outputFlags struct {
	jsonOut bool
	out     string
	quiet   bool
	noColor bool
}

func addOutputFlags(fs *flag.FlagSet, o *outputFlags) {
	fs.BoolVar(&o.jsonOut, "json", false, "print findings as JSON")
	fs.StringVar(&o.out, "o", "", "write findings JSON document to path")
	fs.BoolVar(&o.quiet, "q", false, "suppress progress output")
	fs.BoolVar(&o.noColor, "nc", false, "disable colored output")
}

func splitArgs(fs *flag.FlagSet, args []string) []string {
	var flags, rest []string
	i := 0
	for i < len(args) {
		tok := args[i]
		if tok == "--" {
			rest = append(rest, args[i+1:]...)
			break
		}
		if len(tok) > 1 && tok[0] == '-' {
			name := strings.TrimLeft(tok, "-")
			flags = append(flags, tok)
			i++
			if strings.Contains(name, "=") {
				continue
			}
			f := fs.Lookup(name)
			if f == nil {
				continue
			}
			if bv, ok := f.Value.(interface{ IsBoolFlag() bool }); ok && bv.IsBoolFlag() {
				continue
			}
			if i < len(args) {
				flags = append(flags, args[i])
				i++
			}
			continue
		}
		rest = append(rest, tok)
		i++
	}
	return append(flags, rest...)
}

func useColor(w io.Writer, disabled bool) bool {
	if disabled {
		return false
	}
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

func logTo(w io.Writer, quiet bool) func(string, ...any) {
	if quiet {
		return func(string, ...any) {}
	}
	return func(format string, args ...any) {
		fmt.Fprintf(w, format+"\n", args...)
	}
}

func runRead(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("read", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprintln(stderr, usageText) }
	var out outputFlags
	addOutputFlags(fs, &out)
	if err := fs.Parse(splitArgs(fs, args)); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "metagrub read: exactly one file path is required")
		return 2
	}
	path := fs.Arg(0)
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(stderr, "metagrub read: %v\n", err)
		return 1
	}
	kind := docmeta.Detect(path, data)
	if kind == "" {
		fmt.Fprintf(stderr, "metagrub read: unsupported document type for %s\n", path)
		return 1
	}
	meta, err := docmeta.Extract(kind, data)
	if err != nil {
		fmt.Fprintf(stderr, "metagrub read: %v\n", err)
		return 1
	}
	finding := docmeta.Finding{URL: path, Type: kind, Size: int64(len(data)), Meta: meta}
	return emitFindings([]docmeta.Finding{finding}, out, useColor(stdout, out.noColor), stdout, stderr)
}

func emitFindings(findings []docmeta.Finding, out outputFlags, color bool, stdout, stderr io.Writer) int {
	if out.out != "" {
		data, err := report.FindingsJSON(findings)
		if err == nil {
			err = os.WriteFile(out.out, append(data, '\n'), 0o644)
		}
		if err != nil {
			fmt.Fprintf(stderr, "metagrub: write findings file: %v\n", err)
			return 1
		}
	}
	if out.jsonOut {
		data, err := report.FindingsJSON(findings)
		if err != nil {
			fmt.Fprintf(stderr, "metagrub: encode findings: %v\n", err)
			return 1
		}
		fmt.Fprintln(stdout, string(data))
	} else {
		fmt.Fprint(stdout, report.FindingsText(findings, color))
	}
	if len(findings) == 0 && !out.quiet {
		fmt.Fprintln(stderr, "metagrub: no matching documents found")
	}
	return 0
}

func runCrawlMode(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("crawl", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprintln(stderr, usageText) }
	var opts crawl.Options
	var out outputFlags
	var types string
	fs.IntVar(&opts.Depth, "depth", 1, "recursion depth for same-host pages")
	fs.StringVar(&types, "types", strings.Join(docmeta.SupportedTypes(), ","), "comma separated document extensions")
	fs.IntVar(&opts.Concurrency, "c", 8, "concurrent document downloads")
	fs.DurationVar(&opts.Timeout, "t", 30*time.Second, "per request timeout")
	fs.Int64Var(&opts.MaxSize, "max-size", 20*1024*1024, "maximum document size in bytes")
	addOutputFlags(fs, &out)
	if err := fs.Parse(splitArgs(fs, args)); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "metagrub crawl: exactly one seed url is required")
		return 2
	}
	parsed, err := docmeta.ParseTypes(types)
	if err != nil {
		fmt.Fprintf(stderr, "metagrub crawl: %v\n", err)
		return 2
	}
	opts.Types = parsed
	opts.Seed = fs.Arg(0)
	opts.Log = logTo(stderr, out.quiet)
	findings, err := crawl.Run(opts)
	if err != nil {
		fmt.Fprintf(stderr, "metagrub crawl: %v\n", err)
		return 1
	}
	return emitFindings(findings, out, useColor(stdout, out.noColor), stdout, stderr)
}

func runSummary(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("summary", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprintln(stderr, usageText) }
	var asJSON bool
	fs.BoolVar(&asJSON, "json", false, "print tallies as JSON")
	if err := fs.Parse(splitArgs(fs, args)); err != nil {
		return 2
	}
	if fs.NArg() > 1 {
		fmt.Fprintln(stderr, "metagrub summary: at most one findings file path is required")
		return 2
	}
	var data []byte
	var err error
	if fs.NArg() == 1 && fs.Arg(0) != "-" {
		data, err = os.ReadFile(fs.Arg(0))
	} else {
		data, err = io.ReadAll(os.Stdin)
	}
	if err != nil {
		fmt.Fprintf(stderr, "metagrub summary: %v\n", err)
		return 1
	}
	findings, err := report.LoadFindings(data)
	if err != nil {
		fmt.Fprintf(stderr, "metagrub summary: %v\n", err)
		return 1
	}
	if asJSON {
		raw, err := report.SummaryJSON(findings)
		if err != nil {
			fmt.Fprintf(stderr, "metagrub summary: %v\n", err)
			return 1
		}
		fmt.Fprintln(stdout, string(raw))
	} else {
		fmt.Fprint(stdout, report.SummaryText(findings))
	}
	return 0
}
