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

// RenderMarkdownReport renders a transparent, reproducible SOCBench 4-pillar ablation report from BenchmarkReport.
func RenderMarkdownReport(rep BenchmarkReport) string {
	var b strings.Builder
	b.WriteString("# IR-Bench Ablation Report\n\n")
	b.WriteString(fmt.Sprintf("- **Generated**: `%s`\n", rep.GeneratedAt.Format("2006-01-02T15:04:05Z")))
	b.WriteString(fmt.Sprintf("- **Scenarios**: %d (pinned external public datasets with SHA-256 verification)\n", rep.ScenarioCount))
	b.WriteString(fmt.Sprintf("- **Binary**: `%s` (`investigate` black-box subprocess)\n", rep.BinaryPath))
	if rep.CostEstimateMethodology != "" {
		b.WriteString(fmt.Sprintf("- **Cost Basis**: %s\n", rep.CostEstimateMethodology))
	}
	b.WriteString("- **Methodology**: No `ReplayLLMServer`; strict Eval Ownership isolation (ground truth derived strictly from upstream labels/MITRE tags).\n\n")

	b.WriteString("## 1. SOCBench 4-Pillar Summary\n\n")
	b.WriteString("| Mode | Recall | Signal | Precision | FPR | F1 | MITRE | Chain | Mean Cite | Wtd Cite | Claim Rate | Mean Wall | P50 Wall | P95 Wall | Mean Tokens | Total Tokens | Est. Cost (Mean/Total) | Errors |\n")
	b.WriteString("| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |\n")
	for _, m := range rep.Modes {
		s := rep.Summaries[m]
		b.WriteString(fmt.Sprintf("| `%s` | %.1f%% (%d/%d) | %.1f%% | %.1f%% | %.1f%% (%d/%d) | %.3f | %.1f%% | %.1f%% | %.1f%% | %.1f%% | %.1f%% | %.2fs | %.2fs | %.2fs | %.0f | %d | $%.4f / $%.4f | %d |\n",
			m,
			s.Recall*100, s.TP, s.IntrusionTotal,
			s.SignalRecall*100,
			s.Precision*100,
			s.FPR*100, s.FP, s.BenignTotal,
			s.F1,
			s.MITRERecall*100,
			s.MeanEvidenceChainCompleteness*100,
			s.MeanCitationValidity*100,
			s.WeightedCitationValidity*100,
			s.VerifiedClaimRate*100,
			s.MeanWallSeconds,
			s.P50WallSeconds,
			s.P95WallSeconds,
			s.MeanTokens,
			s.TotalTokens,
			s.MeanEstimatedCostUSD,
			s.TotalEstimatedCostUSD,
			s.ErrorCount,
		))
	}
	b.WriteString("\n")

	if len(rep.AblationDeltas) > 0 {
		b.WriteString("## 2. LLM Ablation Delta vs `no-llm`\n\n")
		b.WriteString("| Mode | Verdict Recall Δ | Multi-Hop Gain (F1 Δ) | Signal Recall Δ | FPR Δ | MITRE Recall Δ | Chain Completeness Δ | Citation Validity Δ | Mean / P50 / P95 Latency Δ | Total Tokens | Est. Cost |\n")
		b.WriteString("| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |\n")
		for _, d := range rep.AblationDeltas {
			b.WriteString(fmt.Sprintf("| `%s` | %+.1f pp | %+.3f | %+.1f pp | %+.1f pp | %+.1f pp | %+.1f pp | %+.1f pp | %+.2fs / %+.2fs / %+.2fs | %d | $%.4f |\n",
				d.Mode,
				d.RecallDelta*100,
				d.MultiHopReasoningGain,
				d.SignalRecallDelta*100,
				d.FPRDelta*100,
				d.MITRERecallDelta*100,
				d.EvidenceChainCompletenessDelta*100,
				d.CitationValidityDelta*100,
				d.MeanWallSecondsDelta,
				d.P50WallSecondsDelta,
				d.P95WallSecondsDelta,
				d.TotalTokens,
				d.TotalEstimatedCostUSD,
			))
		}
		b.WriteString("\n")
	}

	b.WriteString("## 3. Citation Failure Diagnostics (`VerifyMethod` / `VerifyDetail`)\n\n")
	anyFailures := false
	for _, m := range rep.Modes {
		s := rep.Summaries[m]
		if s.CitationFailures == nil || s.CitationFailures.TotalUnverifiedCitations == 0 {
			continue
		}
		anyFailures = true
		cf := s.CitationFailures
		b.WriteString(fmt.Sprintf("### Mode: `%s` (%d unverified citation(s))\n\n", m, cf.TotalUnverifiedCitations))
		b.WriteString("| VerifyMethod | Count | Share |\n")
		b.WriteString("| :--- | ---: | ---: |\n")
		methods := make([]string, 0, len(cf.ByVerifyMethod))
		for k := range cf.ByVerifyMethod {
			methods = append(methods, k)
		}
		sort.Slice(methods, func(i, j int) bool {
			if cf.ByVerifyMethod[methods[i]] != cf.ByVerifyMethod[methods[j]] {
				return cf.ByVerifyMethod[methods[i]] > cf.ByVerifyMethod[methods[j]]
			}
			return methods[i] < methods[j]
		})
		for _, meth := range methods {
			cnt := cf.ByVerifyMethod[meth]
			b.WriteString(fmt.Sprintf("| `%s` | %d | %.1f%% |\n", meth, cnt, float64(cnt)/float64(cf.TotalUnverifiedCitations)*100))
		}
		b.WriteString("\n")
		if len(cf.ByVerifyDetail) > 0 {
			b.WriteString("| VerifyMethod | VerifyDetail | Count | Scenarios |\n")
			b.WriteString("| :--- | :--- | ---: | :--- |\n")
			for _, r := range cf.ByVerifyDetail {
				detail := strings.ReplaceAll(r.VerifyDetail, "|", "\\|")
				b.WriteString(fmt.Sprintf("| `%s` | %s | %d | `%s` |\n",
					r.VerifyMethod, detail, r.Count, strings.Join(r.Scenarios, "`, `")))
			}
			b.WriteString("\n")
		}
	}
	if !anyFailures {
		b.WriteString("_No unverified citation entries reported across modes._\n\n")
	}

	b.WriteString("## 4. Category Breakdown\n\n")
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

	b.WriteString("## 5. Per-Scenario Matrix\n\n")
	b.WriteString("| Scenario | Category | Mode | Expected | Verdict | Ingested | Facts | Rules | Claims | Cites | MITRE Hit | Tokens | Est. USD | Wall |\n")
	b.WriteString("| :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- | ---: | :--- | ---: | ---: | ---: |\n")
	for _, r := range rep.Results {
		mitreStatus := "n/a"
		if len(r.ExpectedMITRE) > 0 {
			if r.MITREHit {
				mitreStatus = fmt.Sprintf("%s (%d/%d)", strings.Join(r.MatchedMITRE, ","), len(r.MatchedMITRE), countUniqueNonEmptyMITRE(r.ExpectedMITRE))
			} else {
				mitreStatus = fmt.Sprintf("miss (0/%d: %s)", countUniqueNonEmptyMITRE(r.ExpectedMITRE), strings.Join(r.ExpectedMITRE, ","))
			}
		}
		b.WriteString(fmt.Sprintf("| `%s` | `%s` | `%s` | %s | `%s` (%.1f%%) | %d | %d | %d | %d/%d | %.1f%% | %s | %d | $%.4f | %.2fs |\n",
			r.ScenarioID, r.Category, r.Mode, r.ExpectedClass,
			r.Verdict, r.ConfidencePct, r.IngestedRecords, r.FactsCount, r.RuleMatchesCount,
			r.VerifiedClaims, r.TotalClaims, r.CitationValidity*100, mitreStatus, r.TotalTokens, r.EstimatedCostUSD, r.WallSeconds,
		))
	}
	b.WriteString("\n")
	return b.String()
}
