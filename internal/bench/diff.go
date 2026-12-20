package bench

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

// ModeDiff captures metric deltas between a baseline and candidate run for one execution mode.
type ModeDiff struct {
	Mode                           RunMode        `json:"mode"`
	BaseScenarios                  int            `json:"base_scenarios"`
	CandScenarios                  int            `json:"cand_scenarios"`
	RecallDelta                    float64        `json:"recall_delta"`
	BaseRecall                     float64        `json:"base_recall"`
	CandRecall                     float64        `json:"cand_recall"`
	SignalRecallDelta              float64        `json:"signal_recall_delta"`
	PrecisionDelta                 float64        `json:"precision_delta"`
	FPRDelta                       float64        `json:"fpr_delta"`
	BaseFPR                        float64        `json:"base_fpr"`
	CandFPR                        float64        `json:"cand_fpr"`
	F1Delta                        float64        `json:"f1_delta"`
	MITRERecallDelta               float64        `json:"mitre_recall_delta"`
	EvidenceChainCompletenessDelta float64        `json:"evidence_chain_completeness_delta,omitempty"`
	MeanCitationValidityDelta      float64        `json:"mean_citation_validity_delta"`
	WeightedCitationValidityDelta  float64        `json:"weighted_citation_validity_delta"`
	VerifiedClaimRateDelta         float64        `json:"verified_claim_rate_delta"`
	BaseMeanWallSeconds            float64        `json:"base_mean_wall_seconds"`
	CandMeanWallSeconds            float64        `json:"cand_mean_wall_seconds"`
	MeanWallSecondsDelta           float64        `json:"mean_wall_seconds_delta"`
	MeanWallSpeedup                float64        `json:"mean_wall_speedup,omitempty"`
	BaseP50WallSeconds             float64        `json:"base_p50_wall_seconds"`
	CandP50WallSeconds             float64        `json:"cand_p50_wall_seconds"`
	P50WallSecondsDelta            float64        `json:"p50_wall_seconds_delta"`
	BaseP95WallSeconds             float64        `json:"base_p95_wall_seconds"`
	CandP95WallSeconds             float64        `json:"cand_p95_wall_seconds"`
	P95WallSecondsDelta            float64        `json:"p95_wall_seconds_delta"`
	BaseTotalTokens                int            `json:"base_total_tokens"`
	CandTotalTokens                int            `json:"cand_total_tokens"`
	BaseMeanTokens                 float64        `json:"base_mean_tokens"`
	CandMeanTokens                 float64        `json:"cand_mean_tokens"`
	MeanTokensDelta                float64        `json:"mean_tokens_delta"`
	TokenReductionFactor           float64        `json:"token_reduction_factor,omitempty"`
	BaseTotalCostUSD               float64        `json:"base_total_cost_usd"`
	CandTotalCostUSD               float64        `json:"cand_total_cost_usd"`
	TotalCostUSDDelta              float64        `json:"total_cost_usd_delta"`
	BaseErrorCount                 int            `json:"base_error_count"`
	CandErrorCount                 int            `json:"cand_error_count"`
	ErrorCountDelta                int            `json:"error_count_delta"`
	CitationMethodDeltas           map[string]int `json:"citation_method_deltas,omitempty"`
	HasRegression                  bool           `json:"has_regression"`
	RegressionReasons              []string       `json:"regression_reasons,omitempty"`
}

// ScenarioDiff compares one (mode, scenario) result between baseline and candidate.
type ScenarioDiff struct {
	Mode                  RunMode `json:"mode"`
	ScenarioID            string  `json:"scenario_id"`
	ExpectedClass         string  `json:"expected_class"`
	Status                string  `json:"status"` // improved, regressed, changed, unchanged, added, removed
	BaseVerdict           string  `json:"base_verdict,omitempty"`
	CandVerdict           string  `json:"cand_verdict,omitempty"`
	BaseCitationValidity  float64 `json:"base_citation_validity"`
	CandCitationValidity  float64 `json:"cand_citation_validity"`
	CitationValidityDelta float64 `json:"citation_validity_delta"`
	BaseWallSeconds       float64 `json:"base_wall_seconds"`
	CandWallSeconds       float64 `json:"cand_wall_seconds"`
	WallSecondsDelta      float64 `json:"wall_seconds_delta"`
	BaseTokens            int     `json:"base_tokens"`
	CandTokens            int     `json:"cand_tokens"`
	TokensDelta           int     `json:"tokens_delta"`
}

// DiffReport is the structured comparison output produced by `ir-bench diff`.
type DiffReport struct {
	BaseLabel     string         `json:"base_label"`
	CandLabel     string         `json:"cand_label"`
	BaseScenarios int            `json:"base_scenarios"`
	CandScenarios int            `json:"cand_scenarios"`
	ModeDiffs     []ModeDiff     `json:"mode_diffs"`
	ScenarioDiffs []ScenarioDiff `json:"scenario_diffs"`
	HasRegression bool           `json:"has_regression"`
}

// LoadBenchmarkReport reads a `summary.json` artifact and backfills v0.2 SOCBench fields if loading an older v0.1 report.
func LoadBenchmarkReport(path string) (BenchmarkReport, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return BenchmarkReport{}, fmt.Errorf("read summary %s: %w", path, err)
	}
	var rep BenchmarkReport
	if err := json.Unmarshal(b, &rep); err != nil {
		return BenchmarkReport{}, fmt.Errorf("parse summary %s: %w", path, err)
	}
	if rep.Summaries == nil {
		rep.Summaries = make(map[RunMode]ModeSummary)
	}
	for _, m := range rep.Modes {
		cur, has := rep.Summaries[m]
		if !has {
			if len(rep.Results) > 0 {
				rep.Summaries[m] = SummarizeModeWithCost(m, rep.Results, rep.CostOverrideUSDPer1M)
			}
			continue
		}
		if cur.P95WallSeconds == 0 && len(rep.Results) > 0 {
			rebuilt := SummarizeModeWithCost(m, rep.Results, rep.CostOverrideUSDPer1M)
			cur.P95WallSeconds = rebuilt.P95WallSeconds
			if cur.P50WallSeconds == 0 {
				cur.P50WallSeconds = rebuilt.P50WallSeconds
			}
			if cur.TotalEstimatedCostUSD == 0 {
				cur.TotalEstimatedCostUSD = rebuilt.TotalEstimatedCostUSD
				cur.MeanEstimatedCostUSD = rebuilt.MeanEstimatedCostUSD
				cur.AssumedUSDPer1MTokens = rebuilt.AssumedUSDPer1MTokens
			}
			if cur.TotalCitations == 0 && rebuilt.TotalCitations > 0 {
				cur.TotalCitations = rebuilt.TotalCitations
				cur.VerifiedCitations = rebuilt.VerifiedCitations
				cur.WeightedCitationValidity = rebuilt.WeightedCitationValidity
			}
			if cur.CitationFailures == nil && rebuilt.CitationFailures != nil {
				cur.CitationFailures = rebuilt.CitationFailures
			}
			if cur.MeanEvidenceChainCompleteness == 0 && rebuilt.MeanEvidenceChainCompleteness > 0 {
				cur.MeanEvidenceChainCompleteness = rebuilt.MeanEvidenceChainCompleteness
			}
			cur.SOCBench = rebuilt.SOCBench
			rep.Summaries[m] = cur
		} else if cur.MeanEvidenceChainCompleteness == 0 && len(rep.Results) > 0 {
			rebuilt := SummarizeModeWithCost(m, rep.Results, rep.CostOverrideUSDPer1M)
			if rebuilt.MeanEvidenceChainCompleteness > 0 {
				cur.MeanEvidenceChainCompleteness = rebuilt.MeanEvidenceChainCompleteness
				cur.SOCBench.Efficacy.MeanEvidenceChainCompleteness = rebuilt.MeanEvidenceChainCompleteness
				rep.Summaries[m] = cur
			}
		}
	}
	return rep, nil
}

// DiffReports computes SOCBench pillar deltas and per-scenario status changes between base and cand reports.
func DiffReports(base, cand BenchmarkReport, baseLabel, candLabel string) DiffReport {
	out := DiffReport{
		BaseLabel:     baseLabel,
		CandLabel:     candLabel,
		BaseScenarios: base.ScenarioCount,
		CandScenarios: cand.ScenarioCount,
	}

	modeSet := make(map[RunMode]bool)
	for _, m := range base.Modes {
		modeSet[m] = true
	}
	for _, m := range cand.Modes {
		modeSet[m] = true
	}
	modes := make([]RunMode, 0, len(modeSet))
	for m := range modeSet {
		modes = append(modes, m)
	}
	sort.Slice(modes, func(i, j int) bool {
		return modeRank(modes[i]) < modeRank(modes[j])
	})

	for _, m := range modes {
		bSum, hasB := base.Summaries[m]
		cSum, hasC := cand.Summaries[m]
		if !hasB || !hasC {
			continue
		}
		md := ModeDiff{
			Mode:                          m,
			BaseScenarios:                 bSum.Scenarios,
			CandScenarios:                 cSum.Scenarios,
			BaseRecall:                    bSum.Recall,
			CandRecall:                    cSum.Recall,
			RecallDelta:                   round4(cSum.Recall - bSum.Recall),
			SignalRecallDelta:             round4(cSum.SignalRecall - bSum.SignalRecall),
			PrecisionDelta:                round4(cSum.Precision - bSum.Precision),
			BaseFPR:                       bSum.FPR,
			CandFPR:                       cSum.FPR,
			FPRDelta:                      round4(cSum.FPR - bSum.FPR),
			F1Delta:                        round4(cSum.F1 - bSum.F1),
			MITRERecallDelta:               round4(cSum.MITRERecall - bSum.MITRERecall),
			EvidenceChainCompletenessDelta: round4(cSum.MeanEvidenceChainCompleteness - bSum.MeanEvidenceChainCompleteness),
			MeanCitationValidityDelta:      round4(cSum.MeanCitationValidity - bSum.MeanCitationValidity),
			WeightedCitationValidityDelta: round4(cSum.WeightedCitationValidity - bSum.WeightedCitationValidity),
			VerifiedClaimRateDelta:        round4(cSum.VerifiedClaimRate - bSum.VerifiedClaimRate),
			BaseMeanWallSeconds:           bSum.MeanWallSeconds,
			CandMeanWallSeconds:           cSum.MeanWallSeconds,
			MeanWallSecondsDelta:          round2(cSum.MeanWallSeconds - bSum.MeanWallSeconds),
			BaseP50WallSeconds:            bSum.P50WallSeconds,
			CandP50WallSeconds:            cSum.P50WallSeconds,
			P50WallSecondsDelta:           round2(cSum.P50WallSeconds - bSum.P50WallSeconds),
			BaseP95WallSeconds:            bSum.P95WallSeconds,
			CandP95WallSeconds:            cSum.P95WallSeconds,
			P95WallSecondsDelta:           round2(cSum.P95WallSeconds - bSum.P95WallSeconds),
			BaseTotalTokens:               bSum.TotalTokens,
			CandTotalTokens:               cSum.TotalTokens,
			BaseMeanTokens:                bSum.MeanTokens,
			CandMeanTokens:                cSum.MeanTokens,
			MeanTokensDelta:               round2(cSum.MeanTokens - bSum.MeanTokens),
			BaseTotalCostUSD:              bSum.TotalEstimatedCostUSD,
			CandTotalCostUSD:              cSum.TotalEstimatedCostUSD,
			TotalCostUSDDelta:             round6(cSum.TotalEstimatedCostUSD - bSum.TotalEstimatedCostUSD),
			BaseErrorCount:                bSum.ErrorCount,
			CandErrorCount:                cSum.ErrorCount,
			ErrorCountDelta:               cSum.ErrorCount - bSum.ErrorCount,
		}
		if cSum.MeanWallSeconds > 0 && bSum.MeanWallSeconds > 0 {
			md.MeanWallSpeedup = round2(bSum.MeanWallSeconds / cSum.MeanWallSeconds)
		}
		if cSum.MeanTokens > 0 && bSum.MeanTokens > 0 {
			md.TokenReductionFactor = round2(bSum.MeanTokens / cSum.MeanTokens)
		}
		if bSum.CitationFailures != nil || cSum.CitationFailures != nil {
			methodDelta := make(map[string]int)
			if bSum.CitationFailures != nil {
				for k, v := range bSum.CitationFailures.ByVerifyMethod {
					methodDelta[k] -= v
				}
			}
			if cSum.CitationFailures != nil {
				for k, v := range cSum.CitationFailures.ByVerifyMethod {
					methodDelta[k] += v
				}
			}
			for k, v := range methodDelta {
				if v == 0 {
					delete(methodDelta, k)
				}
			}
			if len(methodDelta) > 0 {
				md.CitationMethodDeltas = methodDelta
			}
		}
		if md.FPRDelta > 0.0001 {
			md.HasRegression = true
			md.RegressionReasons = append(md.RegressionReasons, fmt.Sprintf("FPR increased %+.1f pp", md.FPRDelta*100))
		}
		if md.RecallDelta < -0.0001 {
			md.HasRegression = true
			md.RegressionReasons = append(md.RegressionReasons, fmt.Sprintf("Recall decreased %+.1f pp", md.RecallDelta*100))
		}
		if md.ErrorCountDelta > 0 {
			md.HasRegression = true
			md.RegressionReasons = append(md.RegressionReasons, fmt.Sprintf("Errors increased %+d", md.ErrorCountDelta))
		}
		if md.HasRegression {
			out.HasRegression = true
		}
		out.ModeDiffs = append(out.ModeDiffs, md)
	}

	type pairKey struct {
		mode RunMode
		id   string
	}
	baseMap := make(map[pairKey]ScenarioResult, len(base.Results))
	candMap := make(map[pairKey]ScenarioResult, len(cand.Results))
	allKeys := make(map[pairKey]bool)
	for _, r := range base.Results {
		k := pairKey{mode: r.Mode, id: r.ScenarioID}
		baseMap[k] = r
		allKeys[k] = true
	}
	for _, r := range cand.Results {
		k := pairKey{mode: r.Mode, id: r.ScenarioID}
		candMap[k] = r
		allKeys[k] = true
	}

	sortedKeys := make([]pairKey, 0, len(allKeys))
	for k := range allKeys {
		sortedKeys = append(sortedKeys, k)
	}
	sort.Slice(sortedKeys, func(i, j int) bool {
		if sortedKeys[i].mode != sortedKeys[j].mode {
			return modeRank(sortedKeys[i].mode) < modeRank(sortedKeys[j].mode)
		}
		return sortedKeys[i].id < sortedKeys[j].id
	})

	for _, k := range sortedKeys {
		br, hasB := baseMap[k]
		cr, hasC := candMap[k]
		switch {
		case hasB && !hasC:
			out.ScenarioDiffs = append(out.ScenarioDiffs, ScenarioDiff{
				Mode: k.mode, ScenarioID: k.id, ExpectedClass: string(br.ExpectedClass),
				Status: "removed", BaseVerdict: br.Verdict,
				BaseCitationValidity: br.CitationValidity, BaseWallSeconds: br.WallSeconds, BaseTokens: br.TotalTokens,
			})
		case !hasB && hasC:
			out.ScenarioDiffs = append(out.ScenarioDiffs, ScenarioDiff{
				Mode: k.mode, ScenarioID: k.id, ExpectedClass: string(cr.ExpectedClass),
				Status: "added", CandVerdict: cr.Verdict,
				CandCitationValidity: cr.CitationValidity, CandWallSeconds: cr.WallSeconds, CandTokens: cr.TotalTokens,
			})
		default:
			status := classifyScenarioDelta(br, cr)
			out.ScenarioDiffs = append(out.ScenarioDiffs, ScenarioDiff{
				Mode: k.mode, ScenarioID: k.id, ExpectedClass: string(cr.ExpectedClass),
				Status:                status,
				BaseVerdict:           br.Verdict,
				CandVerdict:           cr.Verdict,
				BaseCitationValidity:  br.CitationValidity,
				CandCitationValidity:  cr.CitationValidity,
				CitationValidityDelta: round4(cr.CitationValidity - br.CitationValidity),
				BaseWallSeconds:       br.WallSeconds,
				CandWallSeconds:       cr.WallSeconds,
				WallSecondsDelta:      round2(cr.WallSeconds - br.WallSeconds),
				BaseTokens:            br.TotalTokens,
				CandTokens:            cr.TotalTokens,
				TokensDelta:           cr.TotalTokens - br.TotalTokens,
			})
		}
	}

	return out
}

func classifyScenarioDelta(base, cand ScenarioResult) string {
	bOK := isCorrectClassification(base)
	cOK := isCorrectClassification(cand)
	if !bOK && cOK {
		return "improved"
	}
	if bOK && !cOK {
		return "regressed"
	}
	if base.Verdict == "INCONCLUSIVE_EVIDENCE_GAP" && cand.Verdict == "BENIGN_OPERATIONS" && cand.ExpectedClass == ClassBenign {
		return "improved"
	}
	if base.Verdict == "BENIGN_OPERATIONS" && cand.Verdict == "INCONCLUSIVE_EVIDENCE_GAP" && cand.ExpectedClass == ClassBenign {
		return "regressed"
	}
	if base.Verdict != cand.Verdict || (cand.CitationValidity-base.CitationValidity) >= 0.05 || (base.CitationValidity-cand.CitationValidity) >= 0.05 {
		if cand.CitationValidity-base.CitationValidity >= 0.05 && base.Verdict == cand.Verdict {
			return "improved"
		}
		if base.CitationValidity-cand.CitationValidity >= 0.05 && base.Verdict == cand.Verdict {
			return "regressed"
		}
		return "changed"
	}
	return "unchanged"
}

func isCorrectClassification(r ScenarioResult) bool {
	if r.ExpectedClass == ClassIntrusion {
		return r.PredictedClass == "INTRUSION"
	}
	return r.PredictedClass == "BENIGN" || r.PredictedClass == "INCONCLUSIVE"
}

func modeRank(m RunMode) string {
	switch m {
	case ModeNoLLM:
		return "0-" + string(m)
	case ModeDelta:
		return "1-" + string(m)
	case ModeFull:
		return "2-" + string(m)
	case ModeLocalSmall:
		return "3-" + string(m)
	default:
		return "9-" + string(m)
	}
}

// RenderDiffMarkdown renders a concise SOCBench comparison report between two runs.
func RenderDiffMarkdown(d DiffReport) string {
	var b strings.Builder
	b.WriteString("# IR-Bench Diff Report\n\n")
	b.WriteString(fmt.Sprintf("- **Base**: `%s` (%d scenarios)\n", d.BaseLabel, d.BaseScenarios))
	b.WriteString(fmt.Sprintf("- **Candidate**: `%s` (%d scenarios)\n", d.CandLabel, d.CandScenarios))
	if d.HasRegression {
		b.WriteString("- **Gate Status**: `REGRESSION DETECTED`\n\n")
	} else {
		b.WriteString("- **Gate Status**: `PASS (no Recall/FPR/Error regression)`\n\n")
	}

	b.WriteString("## 1. SOCBench 4-Pillar Mode Diff\n\n")
	b.WriteString("| Mode | Recall Δ | Signal Δ | FPR Δ | F1 Δ | MITRE Δ | Mean Cite Δ | Wtd Cite Δ | Mean Wall (Speedup) | P50 Wall Δ | P95 Wall Δ | Mean Tokens (Reduction) | Est. Cost Δ | Errors Δ |\n")
	b.WriteString("| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |\n")
	for _, md := range d.ModeDiffs {
		speedup := "n/a"
		if md.MeanWallSpeedup > 0 {
			speedup = fmt.Sprintf("%.2fx", md.MeanWallSpeedup)
		}
		tokRed := "n/a"
		if md.TokenReductionFactor > 0 {
			tokRed = fmt.Sprintf("%.2fx", md.TokenReductionFactor)
		}
		b.WriteString(fmt.Sprintf("| `%s` | %+.1f pp | %+.1f pp | %+.1f pp | %+.3f | %+.1f pp | %+.1f pp | %+.1f pp | %.2f→%.2fs (%s) | %+.2fs | %+.2fs | %.0f→%.0f (%s) | %s | %+d |\n",
			md.Mode,
			md.RecallDelta*100,
			md.SignalRecallDelta*100,
			md.FPRDelta*100,
			md.F1Delta,
			md.MITRERecallDelta*100,
			md.MeanCitationValidityDelta*100,
			md.WeightedCitationValidityDelta*100,
			md.BaseMeanWallSeconds, md.CandMeanWallSeconds, speedup,
			md.P50WallSecondsDelta,
			md.P95WallSecondsDelta,
			md.BaseMeanTokens, md.CandMeanTokens, tokRed,
			formatSignedUSD(md.TotalCostUSDDelta),
			md.ErrorCountDelta,
		))
	}
	b.WriteString("\n")

	var methodLines []string
	for _, md := range d.ModeDiffs {
		if len(md.CitationMethodDeltas) == 0 {
			continue
		}
		keys := make([]string, 0, len(md.CitationMethodDeltas))
		for k := range md.CitationMethodDeltas {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			methodLines = append(methodLines, fmt.Sprintf("| `%s` | `%s` | %+d |", md.Mode, k, md.CitationMethodDeltas[k]))
		}
	}
	if len(methodLines) > 0 {
		b.WriteString("## 2. Citation Failure Method Deltas\n\n")
		b.WriteString("| Mode | VerifyMethod | Unverified Count Δ |\n")
		b.WriteString("| :--- | :--- | ---: |\n")
		for _, ln := range methodLines {
			b.WriteString(ln + "\n")
		}
		b.WriteString("\n")
	}

	var changed []ScenarioDiff
	for _, sd := range d.ScenarioDiffs {
		if sd.Status != "unchanged" {
			changed = append(changed, sd)
		}
	}
	b.WriteString(fmt.Sprintf("## 3. Scenario Changes (%d changed/added/removed of %d)\n\n", len(changed), len(d.ScenarioDiffs)))
	if len(changed) == 0 {
		b.WriteString("_No verdict or significant citation-validity changes._\n")
		return b.String()
	}
	b.WriteString("| Mode | Scenario | Status | Verdict (Base → Cand) | Cite Δ | Wall Δ | Tokens Δ |\n")
	b.WriteString("| :--- | :--- | :--- | :--- | ---: | ---: | ---: |\n")
	for _, sd := range changed {
		b.WriteString(fmt.Sprintf("| `%s` | `%s` | `%s` | `%s` → `%s` | %+.1f pp | %+.2fs | %+d |\n",
			sd.Mode, sd.ScenarioID, sd.Status,
			sd.BaseVerdict, sd.CandVerdict,
			sd.CitationValidityDelta*100, sd.WallSecondsDelta, sd.TokensDelta,
		))
	}
	b.WriteString("\n")
	return b.String()
}

func formatSignedUSD(v float64) string {
	if v < 0 {
		return fmt.Sprintf("-$%.4f", -v)
	}
	return fmt.Sprintf("+$%.4f", v)
}
