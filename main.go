package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// FileReport is one row in the corpus report.
type FileReport struct {
	Path  string `json:"path"`
	Stats Stats  `json:"stats"`
}

// Report is the full JSON and text output payload.
type Report struct {
	Root   string       `json:"root"`
	Files  []FileReport `json:"files"`
	Totals Stats        `json:"totals"`
}

func collect(root string) (Report, error) {
	info, err := os.Stat(root)
	if err != nil {
		return Report{}, err
	}
	if !info.IsDir() {
		return Report{}, fmt.Errorf("%s is not a directory", root)
	}
	var files []FileReport
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		stats, err := CountFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			rel = path
		}
		files = append(files, FileReport{Path: filepath.ToSlash(rel), Stats: stats})
		return nil
	})
	if err != nil {
		return Report{}, err
	}
	sort.Slice(files, func(i, j int) bool {
		return files[i].Path < files[j].Path
	})
	totals := Stats{}
	for _, file := range files {
		totals.Tokens += file.Stats.Tokens
		totals.Bytes += file.Stats.Bytes
		totals.Lines += file.Stats.Lines
	}
	return Report{Root: root, Files: files, Totals: totals}, nil
}

func run(args []string, stdout, stderr *os.File) int {
	fs := flag.NewFlagSet("tokcount", flag.ContinueOnError)
	fs.SetOutput(stderr)
	jsonOut := fs.Bool("json", false, "emit JSON report")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: tokcount [--json] <corpus>")
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return 2
	}
	report, err := collect(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(stderr, "tokcount: %v\n", err)
		return 1
	}
	if *jsonOut {
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(report); err != nil {
			fmt.Fprintf(stderr, "tokcount: %v\n", err)
			return 1
		}
		return 0
	}
	for _, file := range report.Files {
		fmt.Fprintf(stdout, "%s\t%d\t%d\t%d\n", file.Path, file.Stats.Tokens, file.Stats.Lines, file.Stats.Bytes)
	}
	fmt.Fprintf(stdout, "total\t%d\t%d\t%d\n", report.Totals.Tokens, report.Totals.Lines, report.Totals.Bytes)
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
