package bench

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoadScenarios_VerifiesSHA256AndRejectsTamper(t *testing.T) {
	root := t.TempDir()
	scDir := filepath.Join(root, "benign-01-test")
	evDir := filepath.Join(scDir, "evidence")
	if err := os.MkdirAll(evDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	evBytes := []byte("sample-benign-telemetry-payload")
	if err := os.WriteFile(filepath.Join(evDir, "sample.log"), evBytes, 0o644); err != nil {
		t.Fatalf("write evidence: %v", err)
	}
	sum := sha256.Sum256(evBytes)
	wantSHA := hex.EncodeToString(sum[:])

	meta := ScenarioMeta{
		ID:              "benign-01-test",
		Title:           "Benign Sample",
		Category:        "benign",
		EvidenceFile:    "sample.log",
		Format:          "web_access_log",
		Provenance:      "external_public_dataset",
		UpstreamRepo:    "example/repo",
		UpstreamCommit:  "deadbeef",
		UpstreamPath:    "sample.log",
		UpstreamLicense: "MIT",
	}
	truth := GroundTruth{
		ScenarioID:      "benign-01-test",
		ExpectedClass:   ClassBenign,
		MITRETechniques: []string{},
		EvidenceSHA256:  wantSHA,
		Provenance:      "external_public_dataset",
		SourceURL:       "https://example.invalid/sample.log",
	}
	writeTestJSON(t, filepath.Join(scDir, "meta.json"), meta)
	writeTestJSON(t, filepath.Join(scDir, "ground_truth.json"), truth)

	scs, err := LoadScenarios(root, "", true)
	if err != nil {
		t.Fatalf("LoadScenarios valid: %v", err)
	}
	if len(scs) != 1 || scs[0].Meta.ID != "benign-01-test" {
		t.Fatalf("unexpected scenarios: %+v", scs)
	}

	// Tamper evidence -> SHA-256 verification must fail closed.
	if err := os.WriteFile(filepath.Join(evDir, "sample.log"), []byte("tampered"), 0o644); err != nil {
		t.Fatalf("overwrite tampered: %v", err)
	}
	if _, err := LoadScenarios(root, "", true); err == nil || !strings.Contains(err.Error(), "sha256 mismatch") {
		t.Fatalf("expected sha256 mismatch error, got %v", err)
	}
}

func TestSummarizeModeAndAblationDeltas(t *testing.T) {
	results := []ScenarioResult{
		{
			ScenarioID: "atk-1", Category: "lolbins", Mode: ModeNoLLM,
			ExpectedClass: ClassIntrusion, ExpectedMITRE: []string{"T1218.010"},
			Verdict: "CONFIRMED_INTRUSION", PredictedClass: "INTRUSION",
			FactsCount: 2, TotalClaims: 4, VerifiedClaims: 4, CitationValidity: 1.0,
			MatchedMITRE: []string{"T1218.010"}, MITREHit: true, SignalDetected: true,
			WallSeconds: 1.2, TotalTokens: 0,
		},
		{
			ScenarioID: "atk-2", Category: "lolbins", Mode: ModeNoLLM,
			ExpectedClass: ClassIntrusion, ExpectedMITRE: []string{"T1059.001"},
			Verdict: "INCONCLUSIVE_EVIDENCE_GAP", PredictedClass: "INCONCLUSIVE",
			FactsCount: 1, RuleMatchesCount: 1, TotalClaims: 2, VerifiedClaims: 1, CitationValidity: 0.5,
			SignalDetected: true, WallSeconds: 1.8, TotalTokens: 0,
		},
		{
			ScenarioID: "ben-1", Category: "benign", Mode: ModeNoLLM,
			ExpectedClass: ClassBenign, Verdict: "BENIGN_OPERATIONS", PredictedClass: "BENIGN",
			TotalClaims: 1, VerifiedClaims: 1, CitationValidity: 1.0,
			WallSeconds: 1.0, TotalTokens: 0,
		},
		{
			ScenarioID: "atk-1", Category: "lolbins", Mode: ModeDelta,
			ExpectedClass: ClassIntrusion, ExpectedMITRE: []string{"T1218.010"},
			Verdict: "CONFIRMED_INTRUSION", PredictedClass: "INTRUSION",
			FactsCount: 3, TotalClaims: 4, VerifiedClaims: 4, CitationValidity: 1.0,
			MatchedMITRE: []string{"T1218.010"}, MITREHit: true, SignalDetected: true,
			WallSeconds: 6.0, TotalTokens: 4000,
		},
		{
			ScenarioID: "atk-2", Category: "lolbins", Mode: ModeDelta,
			ExpectedClass: ClassIntrusion, ExpectedMITRE: []string{"T1059.001"},
			Verdict: "CONFIRMED_INTRUSION", PredictedClass: "INTRUSION",
			FactsCount: 2, RuleMatchesCount: 1, TotalClaims: 2, VerifiedClaims: 2, CitationValidity: 1.0,
			MatchedMITRE: []string{"T1059.001"}, MITREHit: true, SignalDetected: true,
			WallSeconds: 8.0, TotalTokens: 5000,
		},
		{
			ScenarioID: "ben-1", Category: "benign", Mode: ModeDelta,
			ExpectedClass: ClassBenign, Verdict: "BENIGN_OPERATIONS", PredictedClass: "BENIGN",
			TotalClaims: 1, VerifiedClaims: 1, CitationValidity: 1.0,
			WallSeconds: 4.0, TotalTokens: 0,
		},
	}

	sumNoLLM := SummarizeMode(ModeNoLLM, results)
	sumDelta := SummarizeMode(ModeDelta, results)
	if sumNoLLM.TP != 1 || sumNoLLM.FN != 1 || sumNoLLM.Recall != 0.5 || sumNoLLM.SignalRecall != 1.0 || sumNoLLM.FPR != 0 {
		t.Fatalf("unexpected no-llm summary: %+v", sumNoLLM)
	}
	if sumDelta.TP != 2 || sumDelta.FN != 0 || sumDelta.Recall != 1.0 || sumDelta.MITRERecall != 1.0 || sumDelta.TotalTokens != 9000 {
		t.Fatalf("unexpected delta summary: %+v", sumDelta)
	}

	deltas := BuildAblationDeltas([]RunMode{ModeNoLLM, ModeDelta}, map[RunMode]ModeSummary{
		ModeNoLLM: sumNoLLM,
		ModeDelta: sumDelta,
	})
	if len(deltas) != 1 || deltas[0].RecallDelta != 0.5 || deltas[0].TotalTokens != 9000 {
		t.Fatalf("unexpected ablation deltas: %+v", deltas)
	}

	md := RenderMarkdownReport(BenchmarkReport{
		GeneratedAt:    time.Date(2026, 12, 19, 1, 0, 0, 0, time.UTC),
		BinaryPath:     "ir-workbench",
		ScenariosDir:   "scenarios",
		ScenarioCount:  3,
		Modes:          []RunMode{ModeNoLLM, ModeDelta},
		Summaries:      map[RunMode]ModeSummary{ModeNoLLM: sumNoLLM, ModeDelta: sumDelta},
		AblationDeltas: deltas,
		Results:        results,
	})
	if !strings.Contains(md, "IR-Bench Ablation Report") || !strings.Contains(md, "+50.0 pp") {
		t.Fatalf("unexpected markdown report:\n%s", md)
	}
	if !strings.Contains(md, "SOCBench 4-Pillar Summary") || !strings.Contains(md, "P95 Wall") {
		t.Fatalf("expected SOCBench 4-pillar table with P95 Wall:\n%s", md)
	}
	if strings.Contains(md, "%!") {
		t.Fatalf("markdown report contains fmt error:\n%s", md)
	}
}

func TestSOCBenchMetrics_P95CostAndCitationDiagnostics(t *testing.T) {
	if got := percentileFloat64([]float64{10, 20, 30, 40, 50}, 0.50); got != 30 {
		t.Fatalf("p50 mismatch: got %.2f want 30", got)
	}
	if got := percentileFloat64([]float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 100}, 0.95); got < 50 || got > 60 {
		t.Fatalf("expected interpolated p95 in (50,60), got %.2f", got)
	}
	if usd, rate := EstimateBlendedCostUSD(ModeNoLLM, 10000, "deepseek-chat", 0); usd != 0 || rate != 0 {
		t.Fatalf("no-llm cost must be 0, got usd=%v rate=%v", usd, rate)
	}
	if usd, rate := EstimateBlendedCostUSD(ModeDelta, 1_000_000, "deepseek-chat", 0); usd != 0.44 || rate != 0.44 {
		t.Fatalf("deepseek-chat blended cost mismatch: usd=%v rate=%v", usd, rate)
	}
	if usd, rate := EstimateBlendedCostUSD(ModeLocalSmall, 500_000, "ollama/qwen2.5", 0); usd != 0 || rate != 0 {
		t.Fatalf("local ollama cost must be 0, got usd=%v rate=%v", usd, rate)
	}
	if usd, rate := EstimateBlendedCostUSD(ModeDelta, 1_000_000, "custom-model", 1.25); usd != 1.25 || rate != 1.25 {
		t.Fatalf("cost override mismatch: usd=%v rate=%v", usd, rate)
	}

	results := []ScenarioResult{
		{
			ScenarioID: "s1", Category: "cat", Mode: ModeDelta, ExpectedClass: ClassIntrusion,
			Verdict: "CONFIRMED_INTRUSION", PredictedClass: "INTRUSION",
			WallSeconds: 2.0, TotalTokens: 100_000, LLMModel: "deepseek-chat",
			TotalClaims: 2, VerifiedClaims: 1, TotalCitations: 4, VerifiedCitations: 2, CitationValidity: 0.5,
			CitationFailures: []CitationFailure{
				{ClaimID: "c1", VerifyMethod: "RESULT_QUOTE_MISMATCH", VerifyDetail: "quote not found in slice"},
				{ClaimID: "c2", VerifyMethod: "RESULT_QUOTE_MISMATCH", VerifyDetail: "quote not found in slice"},
			},
		},
		{
			ScenarioID: "s2", Category: "cat", Mode: ModeDelta, ExpectedClass: ClassIntrusion,
			Verdict: "CONFIRMED_INTRUSION", PredictedClass: "INTRUSION",
			WallSeconds: 100.0, TotalTokens: 200_000, LLMModel: "deepseek-chat",
			TotalClaims: 2, VerifiedClaims: 2, TotalCitations: 2, VerifiedCitations: 1, CitationValidity: 0.5,
			CitationFailures: []CitationFailure{
				{ClaimID: "c3", VerifyMethod: "MISSING_ANCHOR", VerifyDetail: "anchor missing"},
				{ClaimID: "c4", VerifyMethod: "RESULT_QUOTE_MISMATCH", VerifyDetail: "quote not found in slice"},
			},
		},
	}

	sum := SummarizeModeWithCost(ModeDelta, results, 0)
	if sum.P50WallSeconds != 51.0 || sum.P95WallSeconds <= 90.0 {
		t.Fatalf("unexpected latency percentiles: p50=%.2f p95=%.2f", sum.P50WallSeconds, sum.P95WallSeconds)
	}
	if sum.WeightedCitationValidity != 0.5 || sum.TotalCitations != 6 || sum.VerifiedCitations != 3 {
		t.Fatalf("unexpected weighted citation validity: %+v", sum)
	}
	if sum.TotalEstimatedCostUSD != round6(0.30*0.44) || sum.SOCBench.Cost.TotalEstimatedCostUSD != sum.TotalEstimatedCostUSD {
		t.Fatalf("unexpected cost estimate: %+v", sum.SOCBench.Cost)
	}
	if sum.CitationFailures == nil || sum.CitationFailures.TotalUnverifiedCitations != 4 {
		t.Fatalf("unexpected citation failure breakdown: %+v", sum.CitationFailures)
	}
	if sum.CitationFailures.ByVerifyDetail[0].VerifyMethod != "RESULT_QUOTE_MISMATCH" || sum.CitationFailures.ByVerifyDetail[0].Count != 3 {
		t.Fatalf("expected RESULT_QUOTE_MISMATCH ranked first with count 3, got %+v", sum.CitationFailures.ByVerifyDetail)
	}
	if len(sum.CitationFailures.ByVerifyDetail[0].Scenarios) != 2 {
		t.Fatalf("expected 2 affected scenarios, got %+v", sum.CitationFailures.ByVerifyDetail[0].Scenarios)
	}
}

func TestDiffReports_AndBackfillV01(t *testing.T) {
	tmp := t.TempDir()
	// Simulate a v0.1-style summary JSON missing P95, Cost, and SOCBench fields.
	baseRaw := `{
  "generated_at": "2026-12-18T17:34:47Z",
  "binary_path": "ir-workbench",
  "scenarios_dir": "scenarios",
  "scenario_count": 2,
  "modes": ["delta"],
  "summaries": {
    "delta": {
      "mode": "delta", "scenarios": 2, "intrusion_total": 1, "benign_total": 1,
      "tp": 1, "fp": 1, "tn": 0, "fn": 0, "precision": 0.5, "recall": 1.0, "f1": 0.6667, "fpr": 1.0,
      "signal_recall": 1.0, "mitre_recall": 1.0, "mean_citation_validity": 0.6, "verified_claim_rate": 0.7,
      "mean_wall_seconds": 80.0, "p50_wall_seconds": 80.0, "total_wall_seconds": 160.0,
      "total_tokens": 100000, "mean_tokens": 50000.0
    }
  },
  "results": [
    {"scenario_id": "a1", "category": "c", "mode": "delta", "expected_class": "INTRUSION", "verdict": "CONFIRMED_INTRUSION", "predicted_class": "INTRUSION", "wall_seconds": 100.0, "total_tokens": 60000, "citation_validity": 0.6, "total_claims": 2, "verified_claims": 1},
    {"scenario_id": "b1", "category": "c", "mode": "delta", "expected_class": "BENIGN", "verdict": "SUSPICIOUS_ACTIVITY", "predicted_class": "INTRUSION", "wall_seconds": 60.0, "total_tokens": 40000, "citation_validity": 0.6, "total_claims": 2, "verified_claims": 1}
  ]
}`
	basePath := filepath.Join(tmp, "v01.json")
	if err := os.WriteFile(basePath, []byte(baseRaw), 0o644); err != nil {
		t.Fatalf("write base: %v", err)
	}
	baseRep, err := LoadBenchmarkReport(basePath)
	if err != nil {
		t.Fatalf("LoadBenchmarkReport: %v", err)
	}
	if baseRep.Summaries[ModeDelta].P95WallSeconds <= 90 || baseRep.Summaries[ModeDelta].TotalEstimatedCostUSD <= 0 {
		t.Fatalf("expected v0.1 backfill for P95 and cost, got %+v", baseRep.Summaries[ModeDelta])
	}

	candResults := []ScenarioResult{
		{
			ScenarioID: "a1", Category: "c", Mode: ModeDelta, ExpectedClass: ClassIntrusion,
			Verdict: "CONFIRMED_INTRUSION", PredictedClass: "INTRUSION",
			WallSeconds: 20.0, TotalTokens: 15000, LLMModel: "deepseek-chat",
			TotalClaims: 2, VerifiedClaims: 2, TotalCitations: 4, VerifiedCitations: 4, CitationValidity: 1.0,
		},
		{
			ScenarioID: "b1", Category: "c", Mode: ModeDelta, ExpectedClass: ClassBenign,
			Verdict: "BENIGN_OPERATIONS", PredictedClass: "BENIGN",
			WallSeconds: 10.0, TotalTokens: 5000, LLMModel: "deepseek-chat",
			TotalClaims: 2, VerifiedClaims: 2, TotalCitations: 2, VerifiedCitations: 2, CitationValidity: 1.0,
		},
	}
	candRep := BenchmarkReport{
		ScenarioCount: 2,
		Modes:         []RunMode{ModeDelta},
		Summaries:     map[RunMode]ModeSummary{ModeDelta: SummarizeModeWithCost(ModeDelta, candResults, 0)},
		Results:       candResults,
	}

	diff := DiffReports(baseRep, candRep, "v0.1", "v0.2")
	if diff.HasRegression {
		t.Fatalf("expected no regression, got %+v", diff.ModeDiffs)
	}
	md := diff.ModeDiffs[0]
	if md.FPRDelta != -1.0 || md.MeanWallSpeedup != 5.33 || md.TokenReductionFactor != 5.0 {
		t.Fatalf("unexpected mode diff: %+v", md)
	}
	rendered := RenderDiffMarkdown(diff)
	if strings.Contains(rendered, "%!") || !strings.Contains(rendered, "PASS") || !strings.Contains(rendered, "5.33x") || !strings.Contains(rendered, "5.00x") {
		t.Fatalf("unexpected rendered diff:\n%s", rendered)
	}

	// Verify regression flag trips when FPR rises.
	regCand := candRep
	regResults := append([]ScenarioResult(nil), candResults...)
	regResults[1].Verdict = "SUSPICIOUS_ACTIVITY"
	regResults[1].PredictedClass = "INTRUSION"
	regCand.Results = regResults
	regCand.Summaries = map[RunMode]ModeSummary{ModeDelta: SummarizeModeWithCost(ModeDelta, regResults, 0)}
	regBase := candRep
	regDiff := DiffReports(regBase, regCand, "good", "bad")
	if !regDiff.HasRegression {
		t.Fatalf("expected regression flag on FPR jump")
	}
}

func TestRunBenchmark_BlackBoxSubprocess(t *testing.T) {
	tmp := t.TempDir()
	scRoot := filepath.Join(tmp, "scenarios")
	for _, spec := range []struct {
		id  string
		cat string
		cls ExpectedClass
	}{
		{"atk-01-mock", "lolbins_obfuscation", ClassIntrusion},
		{"atk-02-mock", "web_network_c2", ClassIntrusion},
	} {
		scDir := filepath.Join(scRoot, spec.id)
		evDir := filepath.Join(scDir, "evidence")
		if err := os.MkdirAll(evDir, 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		evData := []byte("mock-evtx-" + spec.id)
		if err := os.WriteFile(filepath.Join(evDir, "sample.evtx"), evData, 0o644); err != nil {
			t.Fatalf("write evtx: %v", err)
		}
		sum := sha256.Sum256(evData)

		writeTestJSON(t, filepath.Join(scDir, "meta.json"), ScenarioMeta{
			ID:              spec.id,
			Title:           "Mock Blackbox " + spec.id,
			Category:        spec.cat,
			EvidenceFile:    "sample.evtx",
			Format:          "evtx",
			Provenance:      "external_public_dataset",
			UpstreamRepo:    "example/repo",
			UpstreamCommit:  "abc123",
			UpstreamPath:    "sample.evtx",
			UpstreamLicense: "GPL-2.0",
		})
		writeTestJSON(t, filepath.Join(scDir, "ground_truth.json"), GroundTruth{
			ScenarioID:      spec.id,
			ExpectedClass:   spec.cls,
			MITRETechniques: []string{"T1218.010"},
			EvidenceSHA256:  hex.EncodeToString(sum[:]),
			Provenance:      "external_public_dataset",
			SourceURL:       "https://example.invalid/sample.evtx",
		})
	}

	// Executable shell stub simulating `ir-workbench investigate --case-id ... --out <dir> ...`
	stubPath := filepath.Join(tmp, "mock-workbench.sh")
	stubScript := `#!/bin/sh
OUT=""
TOKENS=0
while [ $# -gt 0 ]; do
  case "$1" in
    --out) OUT="$2"; shift 2 ;;
    --llm-mode)
      if [ "$2" = "delta" ]; then TOKENS=1234; fi
      shift 2 ;;
    *) shift ;;
  esac
done
mkdir -p "$OUT"
cat > "$OUT/case_report.json" <<EOF
{
  "confidence_pct": 88.5,
  "ingestion_counts": {"total": 12},
  "hypothesis": {"verdict": "CONFIRMED_INTRUSION", "confidence": 0.885},
  "chronological_facts": [{"mitre_tech_id": "T1218.010"}],
  "claims": [
    {
      "claim_id": "clm-1", "category": "timeline", "status": "DOWNGRADED",
      "citations": [
        {"anchor_id": "anc-1", "domain": "process", "artifact_kind": "evtx", "verified": true, "verify_method": "ANCHOR_DIGEST_MATCHED", "verify_detail": "ok"},
        {"anchor_id": "anc-2", "domain": "process", "artifact_kind": "evtx", "verified": false, "verify_method": "RESULT_QUOTE_MISMATCH", "verify_detail": "quote absent from slice"}
      ]
    }
  ],
  "claim_verification": {"total_claims": 3, "verified_claims": 2, "total_citations": 2, "verified_citations": 1, "citation_validity_rate": 0.5},
  "llm_diagnostics": {"model": "deepseek-chat", "total_tokens": $TOKENS}
}
EOF
`
	if err := os.WriteFile(stubPath, []byte(stubScript), 0o755); err != nil {
		t.Fatalf("write stub: %v", err)
	}

	outDir := filepath.Join(tmp, "results")
	rep, err := RunBenchmark(context.Background(), RunConfig{
		BinaryPath:   stubPath,
		ScenariosDir: scRoot,
		Modes:        []RunMode{ModeNoLLM, ModeDelta},
		OutDir:       outDir,
		Timeout:      15 * time.Second,
		Concurrency:  2,
	})
	if err != nil {
		t.Fatalf("RunBenchmark failed: %v", err)
	}
	if rep.Summaries[ModeNoLLM].Recall != 1.0 || rep.Summaries[ModeDelta].TotalTokens != 2468 {
		t.Fatalf("unexpected blackbox summaries: noLLM=%+v delta=%+v", rep.Summaries[ModeNoLLM], rep.Summaries[ModeDelta])
	}
	if rep.Summaries[ModeDelta].CitationFailures == nil || rep.Summaries[ModeDelta].CitationFailures.TotalUnverifiedCitations != 2 {
		t.Fatalf("expected 2 unverified citations parsed from claims, got %+v", rep.Summaries[ModeDelta].CitationFailures)
	}
	if rep.Summaries[ModeDelta].TotalEstimatedCostUSD <= 0 {
		t.Fatalf("expected positive cost estimate for deepseek-chat run, got %+v", rep.Summaries[ModeDelta])
	}
	if len(rep.Results) != 4 || rep.Results[0].ScenarioID != "atk-01-mock" || rep.Results[1].ScenarioID != "atk-02-mock" {
		t.Fatalf("expected deterministic scenario ordering under concurrency, got %+v", rep.Results)
	}
	if _, err := os.Stat(filepath.Join(outDir, "report.md")); err != nil {
		t.Fatalf("expected report.md written: %v", err)
	}
	if _, err := os.Stat(filepath.Join(outDir, "summary.json")); err != nil {
		t.Fatalf("expected summary.json written: %v", err)
	}
}

func TestEvidenceChainCompletenessAndMultiHopGain(t *testing.T) {
	tmp := t.TempDir()
	reportPath := filepath.Join(tmp, "case_report.json")
	raw := `{
  "confidence_pct": 92.0,
  "ingestion_counts": {"total": 10},
  "hypothesis": {"verdict": "CONFIRMED_INTRUSION", "confidence": 0.92},
  "chronological_facts": [{"mitre_tech_id": "T1110.001|T1078"}],
  "claim_verification": {"total_claims": 2, "verified_claims": 2, "total_citations": 2, "verified_citations": 2, "citation_validity_rate": 1.0}
}`
	if err := os.WriteFile(reportPath, []byte(raw), 0o644); err != nil {
		t.Fatalf("write case_report: %v", err)
	}
	sc := Scenario{
		Meta: ScenarioMeta{ID: "mh-test", Category: "multi_hop_chain"},
		Truth: GroundTruth{
			ScenarioID:      "mh-test",
			ExpectedClass:   ClassIntrusion,
			MITRETechniques: []string{"T1110.001", "T1078", "T1548.003", "T1053.003"},
		},
	}
	resNoLLM, err := ParseCaseReport(reportPath, sc, ModeNoLLM, 1.0)
	if err != nil {
		t.Fatalf("ParseCaseReport: %v", err)
	}
	if !resNoLLM.MITREHit || len(resNoLLM.MatchedMITRE) != 2 {
		t.Fatalf("expected pipe-delimited MITRE parse to match 2 techniques, got %+v", resNoLLM.MatchedMITRE)
	}
	if resNoLLM.EvidenceChainCompleteness != 0.5 {
		t.Fatalf("expected chain completeness 0.5, got %v", resNoLLM.EvidenceChainCompleteness)
	}

	// Simulate multi-hop reasoning gain: no-llm misses mh-2 (F1=0.6667), delta catches both (F1=1.0).
	all := []ScenarioResult{
		resNoLLM,
		{
			ScenarioID: "mh-2", Category: "multi_hop_chain", Mode: ModeNoLLM,
			ExpectedClass: ClassIntrusion, ExpectedMITRE: []string{"T1613", "T1611"},
			Verdict: "INCONCLUSIVE_EVIDENCE_GAP", PredictedClass: "INCONCLUSIVE",
			SignalDetected: true, WallSeconds: 1.0,
		},
		{
			ScenarioID: "mh-test", Category: "multi_hop_chain", Mode: ModeDelta,
			ExpectedClass: ClassIntrusion, ExpectedMITRE: []string{"T1110.001", "T1078", "T1548.003", "T1053.003"},
			Verdict: "CONFIRMED_INTRUSION", PredictedClass: "INTRUSION",
			MatchedMITRE: []string{"T1110.001", "T1078", "T1548.003", "T1053.003"},
			MITREHit: true, EvidenceChainCompleteness: 1.0, SignalDetected: true,
			WallSeconds: 5.0, TotalTokens: 8000,
		},
		{
			ScenarioID: "mh-2", Category: "multi_hop_chain", Mode: ModeDelta,
			ExpectedClass: ClassIntrusion, ExpectedMITRE: []string{"T1613", "T1611"},
			Verdict: "CONFIRMED_INTRUSION", PredictedClass: "INTRUSION",
			MatchedMITRE: []string{"T1613", "T1611"},
			MITREHit: true, EvidenceChainCompleteness: 1.0, SignalDetected: true,
			WallSeconds: 6.0, TotalTokens: 9000,
		},
	}
	sumBase := SummarizeMode(ModeNoLLM, all)
	sumDelta := SummarizeMode(ModeDelta, all)
	if sumBase.MeanEvidenceChainCompleteness != 0.25 {
		t.Fatalf("expected base MeanEvidenceChainCompleteness 0.25, got %v", sumBase.MeanEvidenceChainCompleteness)
	}
	if sumDelta.MeanEvidenceChainCompleteness != 1.0 || sumDelta.SOCBench.Efficacy.MeanEvidenceChainCompleteness != 1.0 {
		t.Fatalf("expected delta MeanEvidenceChainCompleteness 1.0, got %+v", sumDelta)
	}
	deltas := BuildAblationDeltas([]RunMode{ModeNoLLM, ModeDelta}, map[RunMode]ModeSummary{
		ModeNoLLM: sumBase, ModeDelta: sumDelta,
	})
	wantGain := round4(sumDelta.F1 - sumBase.F1)
	if len(deltas) != 1 || deltas[0].MultiHopReasoningGain != wantGain || deltas[0].F1Delta != wantGain || wantGain <= 0.3 {
		t.Fatalf("expected MultiHopReasoningGain=%v, got %+v", wantGain, deltas)
	}
	if deltas[0].EvidenceChainCompletenessDelta != 0.75 {
		t.Fatalf("expected chain completeness delta 0.75, got %v", deltas[0].EvidenceChainCompletenessDelta)
	}
	md := RenderMarkdownReport(BenchmarkReport{
		GeneratedAt:    time.Date(2026, 12, 20, 8, 0, 0, 0, time.UTC),
		BinaryPath:     "ir-workbench",
		ScenariosDir:   "scenarios-hard",
		ScenarioCount:  2,
		Modes:          []RunMode{ModeNoLLM, ModeDelta},
		Summaries:      map[RunMode]ModeSummary{ModeNoLLM: sumBase, ModeDelta: sumDelta},
		AblationDeltas: deltas,
		Results:        all,
	})
	if !strings.Contains(md, "Multi-Hop Gain (F1 Δ)") || !strings.Contains(md, "| Chain |") || !strings.Contains(md, "(2/4)") || strings.Contains(md, "%!") {
		t.Fatalf("unexpected hard-suite markdown report:\n%s", md)
	}
}

func writeTestJSON(t *testing.T, path string, v any) {
	t.Helper()
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatalf("marshal %s: %v", path, err)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
