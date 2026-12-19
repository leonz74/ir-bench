package bench

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// RunConfig configures a black-box `ir-bench` evaluation sweep.
type RunConfig struct {
	BinaryPath           string
	ScenariosDir         string
	Modes                []RunMode
	Filter               string
	OutDir               string
	Timeout              time.Duration
	Concurrency          int
	CostOverrideUSDPer1M float64
	ProgressOut          io.Writer
}

// RunBenchmark executes every selected scenario across every mode using a black-box CLI subprocess.
func RunBenchmark(ctx context.Context, cfg RunConfig) (BenchmarkReport, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 180 * time.Second
	}
	if cfg.OutDir == "" {
		cfg.OutDir = filepath.Join("results", "latest")
	}

	absBin, err := filepath.Abs(cfg.BinaryPath)
	if err != nil {
		return BenchmarkReport{}, fmt.Errorf("resolve binary path: %w", err)
	}
	if st, err := os.Stat(absBin); err != nil || st.IsDir() {
		return BenchmarkReport{}, fmt.Errorf("ir-workbench binary not found at %s (build it in auto-ir-agent with `make build`)", absBin)
	}

	scenarios, err := LoadScenarios(cfg.ScenariosDir, cfg.Filter, true)
	if err != nil {
		return BenchmarkReport{}, err
	}

	tmpRoot := filepath.Join(cfg.OutDir, "tmp")
	if err := os.MkdirAll(tmpRoot, 0o755); err != nil {
		return BenchmarkReport{}, fmt.Errorf("create temp output dir: %w", err)
	}
	defer os.RemoveAll(tmpRoot)

	conc := cfg.Concurrency
	if conc <= 0 {
		conc = 1
	}

	var results []ScenarioResult
	var logMu sync.Mutex
	for _, mode := range cfg.Modes {
		modeResults := make([]ScenarioResult, len(scenarios))
		sem := make(chan struct{}, conc)
		var wg sync.WaitGroup
		for idx, sc := range scenarios {
			wg.Add(1)
			go func(i int, s Scenario) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()

				res := runSingleScenario(ctx, absBin, tmpRoot, s, mode, cfg.Timeout)
				if cfg.CostOverrideUSDPer1M > 0 && res.TotalTokens > 0 {
					res.EstimatedCostUSD, _ = EstimateBlendedCostUSD(mode, res.TotalTokens, res.LLMModel, cfg.CostOverrideUSDPer1M)
				}
				modeResults[i] = res
				if cfg.ProgressOut != nil {
					logMu.Lock()
					fmt.Fprintf(cfg.ProgressOut, "[%s %d/%d] %s (%s) ... verdict=%s facts=%d cites=%.1f%% tokens=%d cost=$%.4f wall=%.2fs\n",
						mode, i+1, len(scenarios), s.Meta.ID, s.Meta.Format, res.Verdict, res.FactsCount, res.CitationValidity*100, res.TotalTokens, res.EstimatedCostUSD, res.WallSeconds)
					logMu.Unlock()
				}
			}(idx, sc)
		}
		wg.Wait()
		results = append(results, modeResults...)
	}

	summaries := make(map[RunMode]ModeSummary, len(cfg.Modes))
	for _, m := range cfg.Modes {
		summaries[m] = SummarizeModeWithCost(m, results, cfg.CostOverrideUSDPer1M)
	}

	report := BenchmarkReport{
		GeneratedAt:             time.Now().UTC(),
		BinaryPath:              filepath.Base(absBin),
		ScenariosDir:            filepath.Base(filepath.Clean(cfg.ScenariosDir)),
		ScenarioCount:           len(scenarios),
		CostOverrideUSDPer1M:    cfg.CostOverrideUSDPer1M,
		CostEstimateMethodology: CostEstimateMethodology,
		Modes:                   append([]RunMode(nil), cfg.Modes...),
		Summaries:               summaries,
		AblationDeltas:          BuildAblationDeltas(cfg.Modes, summaries),
		Results:                 results,
	}

	if err := WriteReport(cfg.OutDir, report); err != nil {
		return report, fmt.Errorf("write benchmark report: %w", err)
	}
	return report, nil
}

func runSingleScenario(ctx context.Context, absBin, tmpRoot string, sc Scenario, mode RunMode, timeout time.Duration) ScenarioResult {
	runDir := filepath.Join(tmpRoot, fmt.Sprintf("%s-%s-%d", mode, sc.Meta.ID, time.Now().UnixNano()))
	defer os.RemoveAll(runDir)

	args := []string{"investigate", "--case-id", "irbench-" + sc.Meta.ID, "--out", runDir}
	args = append(args, mode.ModeCLIFlags()...)
	args = append(args, sc.EvidencePath)

	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(runCtx, absBin, args...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	t0 := time.Now()
	err := cmd.Run()
	wallSec := time.Since(t0).Seconds()

	if err != nil {
		errMsg := strings.TrimSpace(stderr.String())
		if errMsg == "" {
			errMsg = err.Error()
		}
		if len(errMsg) > 240 {
			errMsg = errMsg[:240]
		}
		return ScenarioResult{
			ScenarioID:     sc.Meta.ID,
			Category:       sc.Meta.Category,
			Mode:           mode,
			ExpectedClass:  sc.Truth.ExpectedClass,
			ExpectedMITRE:  append([]string(nil), sc.Truth.MITRETechniques...),
			Verdict:        "ERROR",
			PredictedClass: "ERROR",
			WallSeconds:    round2(wallSec),
			Error:          errMsg,
		}
	}

	caseReportPath := filepath.Join(runDir, "case_report.json")
	res, pErr := ParseCaseReport(caseReportPath, sc, mode, wallSec)
	if pErr != nil {
		return ScenarioResult{
			ScenarioID:     sc.Meta.ID,
			Category:       sc.Meta.Category,
			Mode:           mode,
			ExpectedClass:  sc.Truth.ExpectedClass,
			ExpectedMITRE:  append([]string(nil), sc.Truth.MITRETechniques...),
			Verdict:        "ERROR",
			PredictedClass: "ERROR",
			WallSeconds:    round2(wallSec),
			Error:          fmt.Sprintf("parse case_report.json: %v", pErr),
		}
	}

	tracePath := filepath.Join(runDir, "agent_debug_trace.jsonl")
	if resolved, ok := readDeltaResolvedFromTrace(tracePath); ok {
		res.DeltaResolved = &resolved
	}
	return res
}

func readDeltaResolvedFromTrace(path string) (bool, bool) {
	f, err := os.Open(path)
	if err != nil {
		return false, false
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		var line struct {
			Event   string `json:"event"`
			Payload struct {
				CaseDeltaResolved *bool `json:"case_delta_resolved"`
			} `json:"payload"`
		}
		if json.Unmarshal(sc.Bytes(), &line) == nil && line.Event == "delta_routing" && line.Payload.CaseDeltaResolved != nil {
			return *line.Payload.CaseDeltaResolved, true
		}
	}
	return false, false
}
