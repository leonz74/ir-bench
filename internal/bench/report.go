package bench

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// WriteReport writes `summary.json` and `report.md` into outDir.
func WriteReport(outDir string, rep BenchmarkReport) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	jsonBytes, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(outDir, "summary.json"), append(jsonBytes, '\n'), 0o644); err != nil {
		return err
	}
	md := RenderMarkdownReport(rep)
	return os.WriteFile(filepath.Join(outDir, "report.md"), []byte(md), 0o644)
}

// RenderMarkdownReport renders a transparent, reproducible ablation report from BenchmarkReport.
func RenderMarkdownReport(rep BenchmarkReport) string {
	var b strings.Builder
	b.WriteString("# IR-Bench Ablation Report\n\n")
	b.WriteString(fmt.Sprintf("- **Generated**: `%s`\n", rep.GeneratedAt.Format("2006-01-02T15:04:05Z")))
	b.WriteString(fmt.Sprintf("- **Scenarios**: %d (pinned external public datasets with SHA-256 verification)\n", rep.ScenarioCount))
	b.WriteString(fmt.Sprintf("- **Binary**: `%s` (`investigate` black-box subprocess)\n", rep.BinaryPath))
	b.WriteString("- **Methodology**: No `ReplayLLMServer`; strict Eval Ownership isolation (ground truth derived strictly from upstream labels/MITRE tags).\n\n")

	b.WriteString("## 1. Mode Summary Comparison\n\n")
	b.WriteString("| Mode | Recall (Verdict) | Signal Recall | Precision | FPR | F1 | MITRE Recall | Citation Validity | Mean Wall | Mean Tokens | Total Tokens | Errors |\n")
	b.WriteString("| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |\n")
	for _, m := range rep.Modes {
		s := rep.Summaries[m]
		b.WriteString(fmt.Sprintf("| `%s` | %.1f%% (%d/%d) | %.1f%% | %.1f%% | %.1f%% (%d/%d) | %.3f | %.1f%% | %.1f%% | %.2fs | %.0f | %d | %d |\n",
			m,
			s.Recall*100, s.TP, s.IntrusionTotal,
			s.SignalRecall*100,
			s.Precision*100,
			s.FPR*100, s.FP, s.BenignTotal,
			s.F1,
			s.MITRERecall*100,
			s.MeanCitationValidity*100,
			s.MeanWallSeconds,
			s.MeanTokens,
			s.TotalTokens,
			s.ErrorCount,
		))
	}
	b.WriteString("\n")

	if len(rep.AblationDeltas) > 0 {
		b.WriteString("## 2. LLM Ablation Delta vs `no-llm`\n\n")
		b.WriteString("| Mode | Verdict Recall Δ | Signal Recall Δ | FPR Δ | MITRE Recall Δ | Citation Validity Δ | Mean Latency Δ | Total Tokens |\n")
		b.WriteString("| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |\n")
		for _, d := range rep.AblationDeltas {
			b.WriteString(fmt.Sprintf("| `%s` | %+.1f pp | %+.1f pp | %+.1f pp | %+.1f pp | %+.1f pp | %+.2fs | %d |\n",
				d.Mode,
				d.RecallDelta*100,
				d.SignalRecallDelta*100,
				d.FPRDelta*100,
				d.MITRERecallDelta*100,
				d.CitationValidityDelta*100,
				d.MeanWallSecondsDelta,
				d.TotalTokens,
			))
		}
		b.WriteString("\n")
	}

	b.WriteString("## 3. Category Breakdown\n\n")
	for _, m := range rep.Modes {
		s := rep.Summaries[m]
		b.WriteString(fmt.Sprintf("### Mode: `%s`\n\n", m))
		b.WriteString("| Category | Scenarios | TP | FP | TN | FN | Inconclusive | Recall | Signal Recall | FPR | Mean Wall | Mean Tokens |\n")
		b.WriteString("| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |\n")
		cats := make([]string, 0, len(s.ByCategory))
		for c := range s.ByCategory {
			cats = append(cats, c)
		}
		sort.Strings(cats)
		for _, c := range cats {
			cm := s.ByCategory[c]
			b.WriteString(fmt.Sprintf("| `%s` | %d | %d | %d | %d | %d | %d | %.1f%% | %.1f%% | %.1f%% | %.2fs | %.0f |\n",
				cm.Category, cm.Scenarios, cm.TP, cm.FP, cm.TN, cm.FN, cm.Inconclusive,
				cm.Recall*100, cm.SignalRecall*100, cm.FPR*100, cm.MeanWallSec, cm.MeanTokens,
			))
		}
		b.WriteString("\n")
	}

	b.WriteString("## 4. Per-Scenario Matrix\n\n")
	b.WriteString("| Scenario | Category | Mode | Expected | Verdict | Ingested | Facts | Rules | Claims | Cites | MITRE Hit | Tokens | Wall |\n")
	b.WriteString("| :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- | ---: | :--- | ---: | ---: |\n")
	for _, r := range rep.Results {
		mitreStatus := "n/a"
		if len(r.ExpectedMITRE) > 0 {
			if r.MITREHit {
				mitreStatus = strings.Join(r.MatchedMITRE, ",")
			} else {
				mitreStatus = "miss (" + strings.Join(r.ExpectedMITRE, ",") + ")"
			}
		}
		b.WriteString(fmt.Sprintf("| `%s` | `%s` | `%s` | %s | `%s` (%.1f%%) | %d | %d | %d | %d/%d | %.1f%% | %s | %d | %.2fs |\n",
			r.ScenarioID, r.Category, r.Mode, r.ExpectedClass,
			r.Verdict, r.ConfidencePct, r.IngestedRecords, r.FactsCount, r.RuleMatchesCount,
			r.VerifiedClaims, r.TotalClaims, r.CitationValidity*100, mitreStatus, r.TotalTokens, r.WallSeconds,
		))
	}
	b.WriteString("\n")
	return b.String()
}
