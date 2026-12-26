package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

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
