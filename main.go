package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const usageText = `tokcount estimates token counts for text files.

usage:
  tokcount [flags] <path>...

flags:
  --json             print a JSON report instead of a table
  --bytes-per-token  bytes per token inside a word run (default 4)
  --hidden           include dot files and dot directories
`

// Total sums the counts over every file in a report.
type Total struct {
	Files  int   `json:"files"`
	Bytes  int64 `json:"bytes"`
	Lines  int   `json:"lines"`
	Tokens int   `json:"tokens"`
}

// Report is the JSON document printed by --json.
type Report struct {
	Files []Result `json:"files"`
	Total Total    `json:"total"`
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "tokcount:", err)
		os.Exit(1)
	}
}

// run parses the command line, counts every path and writes the report.
func run(args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("tokcount", flag.ContinueOnError)
	flags.SetOutput(stderr)
	asJSON := flags.Bool("json", false, "print a JSON report")
	perToken := flags.Int("bytes-per-token", DefaultBytesPerToken, "bytes per token inside a word run")
	hidden := flags.Bool("hidden", false, "include dot files")
	flags.Usage = func() { fmt.Fprint(stderr, usageText) }

	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() == 0 {
		flags.Usage()
		return errors.New("no input paths")
	}

	counter := NewCounter(*perToken)
	report := Report{Files: []Result{}}
	for _, root := range flags.Args() {
		results, err := collect(counter, root, *hidden)
		if err != nil {
			return err
		}
		report.Files = append(report.Files, results...)
	}

	sort.Slice(report.Files, func(i, j int) bool {
		return report.Files[i].Path < report.Files[j].Path
	})
	for _, res := range report.Files {
		report.Total.Files++
		report.Total.Bytes += res.Bytes
		report.Total.Lines += res.Lines
		report.Total.Tokens += res.Tokens
	}

	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(report)
	}
	writeTable(stdout, report)
	return nil
}

// collect counts one file, or walks a directory tree when root is a directory.
func collect(counter Counter, root string, includeHidden bool) ([]Result, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		res, err := counter.CountFile(root)
		if err != nil {
			return nil, err
		}
		return []Result{res}, nil
	}

	var out []Result
	walkErr := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		hiddenName := strings.HasPrefix(entry.Name(), ".")
		if hiddenName && !includeHidden {
			if entry.IsDir() && path != root {
				return fs.SkipDir
			}
			if !entry.IsDir() {
				return nil
			}
		}
		if entry.IsDir() || !entry.Type().IsRegular() {
			return nil
		}
		res, err := counter.CountFile(path)
		if err != nil {
			return err
		}
		out = append(out, res)
		return nil
	})
	if walkErr != nil {
		return nil, walkErr
	}
	return out, nil
}

// writeTable prints one row per file and a total row.
func writeTable(w io.Writer, report Report) {
	fmt.Fprintf(w, "%10s %8s %10s  %s\n", "TOKENS", "LINES", "BYTES", "PATH")
	for _, res := range report.Files {
		fmt.Fprintf(w, "%10d %8d %10d  %s\n", res.Tokens, res.Lines, res.Bytes, res.Path)
	}
	total := report.Total
	fmt.Fprintf(w, "%10d %8d %10d  %d file(s)\n", total.Tokens, total.Lines, total.Bytes, total.Files)
}
