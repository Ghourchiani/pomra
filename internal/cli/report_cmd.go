package cli

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/BTF-Kabir-2020/pomra/internal/report"
)

func cmdReport(args []string) int {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "usage: pomra report summarize|diff …")
		return 1
	}
	switch args[0] {
	case "summarize", "summary", "card":
		return cmdReportSummarize(args[1:])
	case "diff":
		return cmdReportDiff(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "unknown report subcommand %q\n", args[0])
		return 1
	}
}

func cmdReportSummarize(args []string) int {
	f := parseFlags(args)
	path := f["file"]
	if path == "" {
		path = firstPositional(args)
	}
	if path == "" {
		fmt.Fprintln(os.Stderr, "usage: pomra report summarize --file report.json [--format text|md|json]")
		return 1
	}
	r, err := report.Load(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	card := report.Summarize(r)
	switch defaultStr(f["format"], "text") {
	case "json":
		b, _ := json.MarshalIndent(card, "", "  ")
		fmt.Println(string(b))
	case "md", "markdown":
		fmt.Print(card.Markdown())
	default:
		fmt.Print(card.Text())
	}
	return r.Overall.ExitCode
}

func cmdReportDiff(args []string) int {
	f := parseFlags(args)
	aPath := f["a"]
	bPath := f["b"]
	if aPath == "" || bPath == "" {
		pos := positionals(args)
		if len(pos) >= 2 {
			aPath, bPath = pos[0], pos[1]
		}
	}
	if aPath == "" || bPath == "" {
		fmt.Fprintln(os.Stderr, "usage: pomra diff --a baseline.json --b current.json")
		return 1
	}
	a, err := report.Load(aPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	b, err := report.Load(bPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	d := report.DiffAvsB(a, b)
	switch defaultStr(f["format"], "text") {
	case "json":
		raw, _ := json.MarshalIndent(d, "", "  ")
		fmt.Println(string(raw))
	default:
		fmt.Print(d.Text())
	}
	if d.Regressed {
		return 2
	}
	return 0
}

func cmdDiff(args []string) int {
	return cmdReportDiff(args)
}
