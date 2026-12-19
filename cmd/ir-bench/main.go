package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/auto-ir/ir-bench/internal/bench"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "[ir-bench] error: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) > 0 && args[0] == "diff" {
		return runDiff(args[1:])
	}

	fs := flag.NewFlagSet("ir-bench", flag.ContinueOnError)
	binPath := fs.String("bin", filepath.Join("..", "auto-ir-agent", "bin", "ir-workbench"), "Path to compiled ir-workbench binary")
	scenariosDir := fs.String("scenarios-dir", "scenarios", "Directory containing scenario folders")
	modesRaw := fs.String("modes", "no-llm,delta", "Comma-separated modes: no-llm,delta,full,local-small")
	filter := fs.String("filter", "", "Optional substring filter on scenario ID")
	outDir := fs.String("out", filepath.Join("results", "latest"), "Output directory for summary.json and report.md")
	timeout := fs.Duration("timeout", 300*time.Second, "Per-scenario execution timeout")
	concurrency := fs.Int("concurrency", 1, "Maximum concurrent scenario investigations per mode")
	costPer1M := fs.Float64("cost-per-1m-tokens", 0, "Override blended USD cost per 1M total tokens (0 = auto-estimate by model)")
	verifyOnly := fs.Bool("verify-only", false, "Only verify scenario manifests and evidence SHA-256 checksums without executing")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if *verifyOnly {
		scs, err := bench.LoadScenarios(*scenariosDir, *filter, true)
		if err != nil {
			return err
		}
		fmt.Printf("[ir-bench] verified %d scenario(s) and SHA-256 checksums under %s\n", len(scs), *scenariosDir)
		return nil
	}

	var modes []bench.RunMode
	seen := make(map[bench.RunMode]bool)
	for _, tok := range strings.Split(*modesRaw, ",") {
		trimmed := strings.TrimSpace(tok)
		if trimmed == "" {
			continue
		}
		m, ok := bench.ParseRunMode(trimmed)
		if !ok {
			return fmt.Errorf("invalid mode %q (expected no-llm|delta|full|local-small)", trimmed)
		}
		if !seen[m] {
			seen[m] = true
			modes = append(modes, m)
		}
	}
	if len(modes) == 0 {
		return fmt.Errorf("at least one mode is required")
	}

	rep, err := bench.RunBenchmark(context.Background(), bench.RunConfig{
		BinaryPath:           *binPath,
		ScenariosDir:         *scenariosDir,
		Modes:                modes,
		Filter:               *filter,
		OutDir:               *outDir,
		Timeout:              *timeout,
		Concurrency:          *concurrency,
		CostOverrideUSDPer1M: *costPer1M,
		ProgressOut:          os.Stdout,
	})
	if err != nil {
		return err
	}

	fmt.Printf("\n[ir-bench] completed %d scenario(s) across %d mode(s); report: %s/report.md\n",
		rep.ScenarioCount, len(rep.Modes), *outDir)
	return nil
}

func runDiff(args []string) error {
	fs := flag.NewFlagSet("ir-bench diff", flag.ContinueOnError)
	outMD := fs.String("out", "", "Optional output path for markdown diff report")
	outJSON := fs.String("json", "", "Optional output path for structured JSON diff report")
	failOnRegression := fs.Bool("fail-on-regression", false, "Exit non-zero if Recall drops, FPR rises, or Errors increase")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 2 {
		return fmt.Errorf("usage: ir-bench diff [--out file.md] [--json file.json] [--fail-on-regression] <base-summary.json> <cand-summary.json>")
	}
	basePath, candPath := fs.Arg(0), fs.Arg(1)
	baseRep, err := bench.LoadBenchmarkReport(basePath)
	if err != nil {
		return err
	}
	candRep, err := bench.LoadBenchmarkReport(candPath)
	if err != nil {
		return err
	}

	baseLabel := summaryLabel(basePath)
	candLabel := summaryLabel(candPath)
	diff := bench.DiffReports(baseRep, candRep, baseLabel, candLabel)
	md := bench.RenderDiffMarkdown(diff)
	fmt.Print(md)

	if *outMD != "" {
		if err := os.MkdirAll(filepath.Dir(*outMD), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(*outMD, []byte(md), 0o644); err != nil {
			return err
		}
	}
	if *outJSON != "" {
		if err := os.MkdirAll(filepath.Dir(*outJSON), 0o755); err != nil {
			return err
		}
		b, err := json.MarshalIndent(diff, "", "  ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(*outJSON, append(b, '\n'), 0o644); err != nil {
			return err
		}
	}
	if *failOnRegression && diff.HasRegression {
		return fmt.Errorf("regression detected between %s and %s", baseLabel, candLabel)
	}
	return nil
}

func summaryLabel(path string) string {
	dir := filepath.Base(filepath.Dir(filepath.Clean(path)))
	base := filepath.Base(filepath.Clean(path))
	if base == "summary.json" && dir != "." && dir != "/" {
		return dir
	}
	return path
}
