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
  "claim_verification": {"total_claims": 3, "verified_claims": 3, "citation_validity_rate": 1.0},
  "llm_diagnostics": {"total_tokens": $TOKENS}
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
