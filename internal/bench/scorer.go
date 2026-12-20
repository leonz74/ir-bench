package bench

import (
	"encoding/json"
	"math"
	"os"
	"sort"
	"strings"
)

// caseReportJSON mirrors the subset of `case_report.json` emitted by `ir-workbench investigate`.
type caseReportJSON struct {
	ConfidencePct   float64 `json:"confidence_pct"`
	IngestionCounts struct {
		Total int `json:"total"`
	} `json:"ingestion_counts"`
	Hypothesis struct {
		Verdict    string  `json:"verdict"`
		Confidence float64 `json:"confidence"`
	} `json:"hypothesis"`
	ChronologicalFacts []struct {
		MITRETechID string `json:"mitre_tech_id"`
	} `json:"chronological_facts"`
	UnverifiedHypotheses []struct {
		MITRETechID string `json:"mitre_tech_id"`
	} `json:"unverified_hypotheses"`
	RuleMatches []struct {
		MITRETechID string `json:"mitre_tech_id"`
		RuleID      string `json:"rule_id"`
	} `json:"rule_matches"`
	Claims []struct {
		ClaimID   string `json:"claim_id"`
		Category  string `json:"category"`
		Status    string `json:"status"`
		Citations []struct {
			AnchorID     string `json:"anchor_id"`
			Domain       string `json:"domain"`
			ArtifactKind string `json:"artifact_kind"`
			Verified     bool   `json:"verified"`
			VerifyMethod string `json:"verify_method"`
			VerifyDetail string `json:"verify_detail"`
		} `json:"citations"`
	} `json:"claims"`
	ClaimVerification *struct {
		TotalClaims          int     `json:"total_claims"`
		VerifiedClaims       int     `json:"verified_claims"`
		TotalCitations       int     `json:"total_citations"`
		VerifiedCitations    int     `json:"verified_citations"`
		CitationValidityRate float64 `json:"citation_validity_rate"`
	} `json:"claim_verification"`
	LLMDiagnostics *struct {
		Model         string         `json:"model"`
		TotalTokens   int            `json:"total_tokens"`
		TokensByPhase map[string]int `json:"tokens_by_phase"`
		Errors        []any          `json:"errors"`
	} `json:"llm_diagnostics"`
}

// ParseCaseReport scores an existing `case_report.json` file against scenario ground truth.
func ParseCaseReport(reportPath string, sc Scenario, mode RunMode, wallSec float64) (ScenarioResult, error) {
	b, err := os.ReadFile(reportPath)
	if err != nil {
		return ScenarioResult{}, err
	}
	var cr caseReportJSON
	if err := json.Unmarshal(b, &cr); err != nil {
		return ScenarioResult{}, err
	}

	verdict := strings.TrimSpace(cr.Hypothesis.Verdict)
	predClass := classifyVerdict(verdict)

	res := ScenarioResult{
		ScenarioID:       sc.Meta.ID,
		Category:         sc.Meta.Category,
		Mode:             mode,
		ExpectedClass:    sc.Truth.ExpectedClass,
		ExpectedMITRE:    append([]string(nil), sc.Truth.MITRETechniques...),
		Verdict:          verdict,
		PredictedClass:   predClass,
		ConfidencePct:    cr.ConfidencePct,
		WallSeconds:      round2(wallSec),
		IngestedRecords:  cr.IngestionCounts.Total,
		FactsCount:       len(cr.ChronologicalFacts),
		UnverifiedCount:  len(cr.UnverifiedHypotheses),
		RuleMatchesCount: len(cr.RuleMatches),
	}

	if cr.ClaimVerification != nil {
		res.TotalClaims = cr.ClaimVerification.TotalClaims
		res.VerifiedClaims = cr.ClaimVerification.VerifiedClaims
		res.TotalCitations = cr.ClaimVerification.TotalCitations
		res.VerifiedCitations = cr.ClaimVerification.VerifiedCitations
		res.CitationValidity = cr.ClaimVerification.CitationValidityRate
	}
	res.CitationFailures = extractCitationFailures(cr)
	if cr.LLMDiagnostics != nil {
		res.LLMModel = strings.TrimSpace(cr.LLMDiagnostics.Model)
		res.TotalTokens = cr.LLMDiagnostics.TotalTokens
		res.TokensByPhase = cr.LLMDiagnostics.TokensByPhase
		res.LLMErrors = len(cr.LLMDiagnostics.Errors)
		if cost, _ := EstimateBlendedCostUSD(mode, res.TotalTokens, res.LLMModel, 0); cost > 0 {
			res.EstimatedCostUSD = cost
		}
	}

	res.SignalDetected = res.FactsCount > 0 || res.RuleMatchesCount > 0 || predClass == "INTRUSION"

	observedMITRE := collectObservedMITRE(cr)
	matched := matchExpectedMITRE(sc.Truth.MITRETechniques, observedMITRE)
	res.MatchedMITRE = matched
	res.MITREHit = len(matched) > 0
	if sc.Truth.ExpectedClass == ClassIntrusion {
		if expectedCount := countUniqueNonEmptyMITRE(sc.Truth.MITRETechniques); expectedCount > 0 {
			ratio := float64(len(matched)) / float64(expectedCount)
			if ratio > 1.0 {
				ratio = 1.0
			}
			res.EvidenceChainCompleteness = round4(ratio)
		}
	}
	return res, nil
}

func classifyVerdict(verdict string) string {
	switch strings.ToUpper(strings.TrimSpace(verdict)) {
	case "CONFIRMED_INTRUSION", "SUSPICIOUS_ACTIVITY":
		return "INTRUSION"
	case "BENIGN_OPERATIONS":
		return "BENIGN"
	case "INCONCLUSIVE_EVIDENCE_GAP", "":
		return "INCONCLUSIVE"
	default:
		return "INCONCLUSIVE"
	}
}

func collectObservedMITRE(cr caseReportJSON) map[string]bool {
	out := make(map[string]bool)
	add := func(raw string) {
		for _, tok := range strings.FieldsFunc(strings.ToUpper(strings.TrimSpace(raw)), func(r rune) bool {
			return r == ',' || r == ' ' || r == ';' || r == '/' || r == '|'
		}) {
			if strings.HasPrefix(tok, "T") {
				out[tok] = true
			}
		}
	}
	for _, f := range cr.ChronologicalFacts {
		add(f.MITRETechID)
	}
	for _, u := range cr.UnverifiedHypotheses {
		add(u.MITRETechID)
	}
	for _, rm := range cr.RuleMatches {
		add(rm.MITRETechID)
	}
	return out
}

func countUniqueNonEmptyMITRE(expected []string) int {
	seen := make(map[string]bool, len(expected))
	for _, exp := range expected {
		norm := strings.ToUpper(strings.TrimSpace(exp))
		if norm != "" {
			seen[norm] = true
		}
	}
	return len(seen)
}

func matchExpectedMITRE(expected []string, observed map[string]bool) []string {
	var hits []string
	seen := make(map[string]bool, len(expected))
	for _, exp := range expected {
		norm := strings.ToUpper(strings.TrimSpace(exp))
		if norm == "" || seen[norm] {
			continue
		}
		seen[norm] = true
		base := norm
		if dot := strings.IndexByte(norm, '.'); dot > 0 {
			base = norm[:dot]
		}
		matched := false
		for obs := range observed {
			obsBase := obs
			if dot := strings.IndexByte(obs, '.'); dot > 0 {
				obsBase = obs[:dot]
			}
			if obs == norm || obsBase == base {
				matched = true
				break
			}
		}
		if matched {
			hits = append(hits, norm)
		}
	}
	return hits
}

func extractCitationFailures(cr caseReportJSON) []CitationFailure {
	var out []CitationFailure
	for _, cl := range cr.Claims {
		for _, cit := range cl.Citations {
			if cit.Verified {
				continue
			}
			method := strings.TrimSpace(cit.VerifyMethod)
			if method == "" {
				method = "UNKNOWN"
			}
			detail := strings.TrimSpace(cit.VerifyDetail)
			if detail == "" {
				detail = "(none)"
			}
			out = append(out, CitationFailure{
				ClaimID:       strings.TrimSpace(cl.ClaimID),
				ClaimCategory: strings.TrimSpace(cl.Category),
				ClaimStatus:   strings.TrimSpace(cl.Status),
				AnchorID:      strings.TrimSpace(cit.AnchorID),
				Domain:        strings.TrimSpace(cit.Domain),
				ArtifactKind:  strings.TrimSpace(cit.ArtifactKind),
				VerifyMethod:  method,
				VerifyDetail:  detail,
			})
		}
	}
	return out
}

// CostEstimateMethodology documents the blended USD/1M-token pricing assumption used when separate prompt/completion token counts are absent.
const CostEstimateMethodology = "Blended USD per 1M total tokens (assumes ~80% input / 20% output when separate counts are unavailable); override via --cost-per-1m-tokens."

// EstimateBlendedCostUSD estimates API cost for a scenario run and returns (usd, assumedRatePer1M).
func EstimateBlendedCostUSD(mode RunMode, totalTokens int, model string, overrideUSDPer1M float64) (float64, float64) {
	if mode == ModeNoLLM || totalTokens <= 0 {
		return 0, 0
	}
	rate := overrideUSDPer1M
	if rate <= 0 {
		rate = defaultBlendedUSDPer1M(mode, model)
	}
	if rate <= 0 {
		return 0, 0
	}
	usd := float64(totalTokens) / 1_000_000.0 * rate
	return round6(usd), round4(rate)
}

func defaultBlendedUSDPer1M(mode RunMode, model string) float64 {
	m := strings.ToLower(strings.TrimSpace(model))
	if mode == ModeLocalSmall && (m == "" || strings.Contains(m, "ollama") || strings.Contains(m, "local") || strings.Contains(m, "qwen") || strings.Contains(m, "llama")) {
		return 0
	}
	switch {
	case strings.Contains(m, "ollama") || strings.Contains(m, "local"):
		return 0
	case strings.Contains(m, "deepseek-reasoner") || strings.Contains(m, "deepseek-r1"):
		return 0.88 // 80% $0.55 input + 20% $2.19 output
	case strings.Contains(m, "deepseek"):
		return 0.44 // 80% $0.27 input + 20% $1.10 output
	case strings.Contains(m, "4o-mini"):
		return 0.24 // 80% $0.15 input + 20% $0.60 output
	case strings.Contains(m, "gpt-4o"):
		return 4.00 // 80% $2.50 input + 20% $10.00 output
	case strings.Contains(m, "claude") || strings.Contains(m, "sonnet"):
		return 5.40 // 80% $3.00 input + 20% $15.00 output
	case strings.Contains(m, "gemini"):
		return 0.50
	default:
		return 0.50 // Conservative OpenAI-compatible blended fallback
	}
}

// SummarizeMode computes aggregate SOCBench, classification, signal, MITRE, citation, and resource metrics for one mode.
func SummarizeMode(mode RunMode, results []ScenarioResult) ModeSummary {
	return SummarizeModeWithCost(mode, results, 0)
}

// SummarizeModeWithCost computes aggregate metrics with an optional blended USD/1M-token override.
func SummarizeModeWithCost(mode RunMode, results []ScenarioResult, costOverrideUSDPer1M float64) ModeSummary {
	s := ModeSummary{
		Mode:       mode,
		ByCategory: make(map[string]CategoryMetrics),
	}

	var (
		walls         []float64
		sumCitations  float64
		citationRuns  int
		sumClaims     int
		sumVerified   int
		totalCites    int
		verifiedCites int
		intrusionHit  int
		signalHit     int
		mitreExpected int
		mitreHit      int
		sumChainComp  float64
		sumCostUSD    float64
		allFailures   []struct {
			scenarioID string
			failure    CitationFailure
		}
	)

	catBuckets := make(map[string][]ScenarioResult)
	for _, r := range results {
		if r.Mode != mode {
			continue
		}
		s.Scenarios++
		catBuckets[r.Category] = append(catBuckets[r.Category], r)
		walls = append(walls, r.WallSeconds)
		s.TotalWallSeconds += r.WallSeconds
		s.TotalTokens += r.TotalTokens
		s.LLMErrorsTotal += r.LLMErrors

		costUSD := r.EstimatedCostUSD
		if costOverrideUSDPer1M > 0 || (costUSD == 0 && r.TotalTokens > 0 && mode != ModeNoLLM) {
			costUSD, _ = EstimateBlendedCostUSD(mode, r.TotalTokens, r.LLMModel, costOverrideUSDPer1M)
		}
		sumCostUSD += costUSD

		if r.Error != "" {
			s.ErrorCount++
		}
		if r.TotalClaims > 0 {
			sumCitations += r.CitationValidity
			citationRuns++
			sumClaims += r.TotalClaims
			sumVerified += r.VerifiedClaims
		}
		totalCites += r.TotalCitations
		verifiedCites += r.VerifiedCitations
		for _, cf := range r.CitationFailures {
			allFailures = append(allFailures, struct {
				scenarioID string
				failure    CitationFailure
			}{scenarioID: r.ScenarioID, failure: cf})
		}

		switch r.ExpectedClass {
		case ClassIntrusion:
			s.IntrusionTotal++
			if r.PredictedClass == "INTRUSION" {
				s.TP++
				intrusionHit++
			} else {
				s.FN++
				if r.PredictedClass == "INCONCLUSIVE" {
					s.InconclusiveOnAttack++
				}
			}
			if r.SignalDetected {
				signalHit++
			}
			if len(r.ExpectedMITRE) > 0 {
				mitreExpected++
				if r.MITREHit {
					mitreHit++
				}
				chainComp := r.EvidenceChainCompleteness
				if chainComp == 0 && len(r.MatchedMITRE) > 0 {
					if expN := countUniqueNonEmptyMITRE(r.ExpectedMITRE); expN > 0 {
						chainComp = float64(len(r.MatchedMITRE)) / float64(expN)
						if chainComp > 1.0 {
							chainComp = 1.0
						}
					}
				}
				sumChainComp += chainComp
			}
		case ClassBenign:
			s.BenignTotal++
			if r.PredictedClass == "INTRUSION" {
				s.FP++
			} else {
				s.TN++
				if r.PredictedClass == "BENIGN" {
					s.BenignExactTN++
				} else if r.PredictedClass == "INCONCLUSIVE" {
					s.InconclusiveOnBenign++
				}
			}
		}
	}

	s.TotalClaims = sumClaims
	s.VerifiedClaims = sumVerified
	s.TotalCitations = totalCites
	s.VerifiedCitations = verifiedCites

	if s.TP+s.FP > 0 {
		s.Precision = round4(float64(s.TP) / float64(s.TP+s.FP))
	}
	if s.IntrusionTotal > 0 {
		s.Recall = round4(float64(intrusionHit) / float64(s.IntrusionTotal))
		s.SignalRecall = round4(float64(signalHit) / float64(s.IntrusionTotal))
	}
	if s.Precision+s.Recall > 0 {
		s.F1 = round4(2 * s.Precision * s.Recall / (s.Precision + s.Recall))
	}
	if s.BenignTotal > 0 {
		s.FPR = round4(float64(s.FP) / float64(s.BenignTotal))
	}
	if mitreExpected > 0 {
		s.MITRERecall = round4(float64(mitreHit) / float64(mitreExpected))
		s.MeanEvidenceChainCompleteness = round4(sumChainComp / float64(mitreExpected))
	}
	if citationRuns > 0 {
		s.MeanCitationValidity = round4(sumCitations / float64(citationRuns))
	}
	if totalCites > 0 {
		s.WeightedCitationValidity = round4(float64(verifiedCites) / float64(totalCites))
	}
	if sumClaims > 0 {
		s.VerifiedClaimRate = round4(float64(sumVerified) / float64(sumClaims))
	}
	if s.Scenarios > 0 {
		s.MeanWallSeconds = round2(s.TotalWallSeconds / float64(s.Scenarios))
		s.TotalWallSeconds = round2(s.TotalWallSeconds)
		s.MeanTokens = round2(float64(s.TotalTokens) / float64(s.Scenarios))
		s.P50WallSeconds = round2(percentileFloat64(walls, 0.50))
		s.P95WallSeconds = round2(percentileFloat64(walls, 0.95))
		s.TotalEstimatedCostUSD = round6(sumCostUSD)
		s.MeanEstimatedCostUSD = round6(sumCostUSD / float64(s.Scenarios))
	}
	if s.TotalTokens > 0 && s.TotalEstimatedCostUSD > 0 {
		s.AssumedUSDPer1MTokens = round4(s.TotalEstimatedCostUSD / float64(s.TotalTokens) * 1_000_000.0)
	}

	if len(allFailures) > 0 {
		s.CitationFailures = buildCitationFailureBreakdown(allFailures)
	}

	s.SOCBench = SOCBenchPillars{
		Efficacy: SOCBenchEfficacy{
			Recall:       s.Recall,
			Precision:    s.Precision,
			F1:           s.F1,
			FPR:          s.FPR,
			SignalRecall:                  s.SignalRecall,
			MITRERecall:                   s.MITRERecall,
			MeanEvidenceChainCompleteness: s.MeanEvidenceChainCompleteness,
		},
		Latency: SOCBenchLatency{
			MeanWallSeconds:  s.MeanWallSeconds,
			P50WallSeconds:   s.P50WallSeconds,
			P95WallSeconds:   s.P95WallSeconds,
			TotalWallSeconds: s.TotalWallSeconds,
		},
		Cost: SOCBenchCost{
			TotalTokens:           s.TotalTokens,
			MeanTokens:            s.MeanTokens,
			TotalEstimatedCostUSD: s.TotalEstimatedCostUSD,
			MeanEstimatedCostUSD:  s.MeanEstimatedCostUSD,
			AssumedUSDPer1MTokens: s.AssumedUSDPer1MTokens,
		},
		Reliability: SOCBenchReliability{
			MeanCitationValidity:     s.MeanCitationValidity,
			WeightedCitationValidity: s.WeightedCitationValidity,
			VerifiedClaimRate:        s.VerifiedClaimRate,
			ErrorCount:               s.ErrorCount,
			LLMErrorsTotal:           s.LLMErrorsTotal,
		},
	}

	for cat, crs := range catBuckets {
		s.ByCategory[cat] = summarizeCategory(cat, crs)
	}
	return s
}

func buildCitationFailureBreakdown(entries []struct {
	scenarioID string
	failure    CitationFailure
}) *CitationFailureBreakdown {
	byMethod := make(map[string]int)
	type key struct{ method, detail string }
	type agg struct {
		count     int
		scenarios map[string]bool
	}
	byDetail := make(map[key]*agg)

	for _, e := range entries {
		m := e.failure.VerifyMethod
		d := e.failure.VerifyDetail
		byMethod[m]++
		k := key{method: m, detail: d}
		a, ok := byDetail[k]
		if !ok {
			a = &agg{scenarios: make(map[string]bool)}
			byDetail[k] = a
		}
		a.count++
		a.scenarios[e.scenarioID] = true
	}

	reasons := make([]CitationFailureReason, 0, len(byDetail))
	for k, a := range byDetail {
		scs := make([]string, 0, len(a.scenarios))
		for sid := range a.scenarios {
			scs = append(scs, sid)
		}
		sort.Strings(scs)
		reasons = append(reasons, CitationFailureReason{
			VerifyMethod: k.method,
			VerifyDetail: k.detail,
			Count:        a.count,
			Scenarios:    scs,
		})
	}
	sort.Slice(reasons, func(i, j int) bool {
		if reasons[i].Count != reasons[j].Count {
			return reasons[i].Count > reasons[j].Count
		}
		if reasons[i].VerifyMethod != reasons[j].VerifyMethod {
			return reasons[i].VerifyMethod < reasons[j].VerifyMethod
		}
		return reasons[i].VerifyDetail < reasons[j].VerifyDetail
	})

	return &CitationFailureBreakdown{
		TotalUnverifiedCitations: len(entries),
		ByVerifyMethod:           byMethod,
		ByVerifyDetail:           reasons,
	}
}

func summarizeCategory(cat string, results []ScenarioResult) CategoryMetrics {
	cm := CategoryMetrics{
		Category:  cat,
		Scenarios: len(results),
	}
	var intr, ben, sigHit int
	var sumWall float64
	var sumTokens int
	for _, r := range results {
		sumWall += r.WallSeconds
		sumTokens += r.TotalTokens
		if r.Error != "" {
			cm.Errors++
		}
		if r.PredictedClass == "INCONCLUSIVE" {
			cm.Inconclusive++
		}
		if r.ExpectedClass == ClassIntrusion {
			intr++
			if r.PredictedClass == "INTRUSION" {
				cm.TP++
			} else {
				cm.FN++
			}
			if r.SignalDetected {
				sigHit++
			}
		} else {
			ben++
			if r.PredictedClass == "INTRUSION" {
				cm.FP++
			} else {
				cm.TN++
			}
		}
	}
	if intr > 0 {
		cm.Recall = round4(float64(cm.TP) / float64(intr))
		cm.SignalRecall = round4(float64(sigHit) / float64(intr))
	}
	if ben > 0 {
		cm.FPR = round4(float64(cm.FP) / float64(ben))
	}
	if len(results) > 0 {
		cm.MeanWallSec = round2(sumWall / float64(len(results)))
		cm.MeanTokens = round2(float64(sumTokens) / float64(len(results)))
	}
	return cm
}

// BuildAblationDeltas computes (LLM mode - no-llm) deltas when ModeNoLLM is present.
func BuildAblationDeltas(modes []RunMode, summaries map[RunMode]ModeSummary) []AblationDelta {
	base, hasBase := summaries[ModeNoLLM]
	if !hasBase {
		return nil
	}
	var deltas []AblationDelta
	for _, m := range modes {
		if m == ModeNoLLM {
			continue
		}
		cur, ok := summaries[m]
		if !ok {
			continue
		}
		f1Delta := round4(cur.F1 - base.F1)
		deltas = append(deltas, AblationDelta{
			Mode:                           m,
			RecallDelta:                    round4(cur.Recall - base.Recall),
			FPRDelta:                       round4(cur.FPR - base.FPR),
			F1Delta:                        f1Delta,
			MultiHopReasoningGain:          f1Delta,
			SignalRecallDelta:              round4(cur.SignalRecall - base.SignalRecall),
			MITRERecallDelta:               round4(cur.MITRERecall - base.MITRERecall),
			EvidenceChainCompletenessDelta: round4(cur.MeanEvidenceChainCompleteness - base.MeanEvidenceChainCompleteness),
			CitationValidityDelta:          round4(cur.MeanCitationValidity - base.MeanCitationValidity),
			MeanWallSecondsDelta:           round2(cur.MeanWallSeconds - base.MeanWallSeconds),
			P50WallSecondsDelta:            round2(cur.P50WallSeconds - base.P50WallSeconds),
			P95WallSecondsDelta:            round2(cur.P95WallSeconds - base.P95WallSeconds),
			TotalTokens:                    cur.TotalTokens,
			MeanTokens:                     cur.MeanTokens,
			TotalEstimatedCostUSD:          cur.TotalEstimatedCostUSD,
			MeanEstimatedCostUSD:           cur.MeanEstimatedCostUSD,
		})
	}
	return deltas
}

func percentileFloat64(vals []float64, p float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	if p <= 0 {
		cp := append([]float64(nil), vals...)
		sort.Float64s(cp)
		return cp[0]
	}
	if p >= 1 {
		cp := append([]float64(nil), vals...)
		sort.Float64s(cp)
		return cp[len(cp)-1]
	}
	cp := append([]float64(nil), vals...)
	sort.Float64s(cp)
	pos := p * float64(len(cp)-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	if lo == hi {
		return cp[lo]
	}
	return cp[lo] + (pos-float64(lo))*(cp[hi]-cp[lo])
}

func medianFloat64(vals []float64) float64 { return percentileFloat64(vals, 0.50) }

func round2(v float64) float64 { return math.Round(v*100) / 100 }
func round4(v float64) float64 { return math.Round(v*10000) / 10000 }
func round6(v float64) float64 { return math.Round(v*1000000) / 1000000 }
