package main

import (
	"context"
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
	fs := flag.NewFlagSet("ir-bench", flag.ContinueOnError)
	binPath := fs.String("bin", filepath.Join("..", "auto-ir-agent", "bin", "ir-workbench"), "Path to compiled ir-workbench binary")
	scenariosDir := fs.String("scenarios-dir", "scenarios", "Directory containing scenario folders")
	modesRaw := fs.String("modes", "no-llm,delta", "Comma-separated modes: no-llm,delta,full,local-small")
	filter := fs.String("filter", "", "Optional substring filter on scenario ID")
	outDir := fs.String("out", filepath.Join("results", "latest"), "Output directory for summary.json and report.md")
	timeout := fs.Duration("timeout", 300*time.Second, "Per-scenario execution timeout")
	concurrency := fs.Int("concurrency", 1, "Maximum concurrent scenario investigations per mode")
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
		BinaryPath:   *binPath,
		ScenariosDir: *scenariosDir,
		Modes:        modes,
		Filter:       *filter,
		OutDir:       *outDir,
		Timeout:      *timeout,
		Concurrency:  *concurrency,
		ProgressOut:  os.Stdout,
	})
	if err != nil {
		return err
	}

	fmt.Printf("\n[ir-bench] completed %d scenario(s) across %d mode(s); report: %s/report.md\n",
		rep.ScenarioCount, len(rep.Modes), *outDir)
	return nil
}
