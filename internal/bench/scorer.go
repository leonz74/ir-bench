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
	ClaimVerification *struct {
		TotalClaims          int     `json:"total_claims"`
		VerifiedClaims       int     `json:"verified_claims"`
		CitationValidityRate float64 `json:"citation_validity_rate"`
	} `json:"claim_verification"`
	LLMDiagnostics *struct {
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
		res.CitationValidity = cr.ClaimVerification.CitationValidityRate
	}
	if cr.LLMDiagnostics != nil {
		res.TotalTokens = cr.LLMDiagnostics.TotalTokens
		res.TokensByPhase = cr.LLMDiagnostics.TokensByPhase
		res.LLMErrors = len(cr.LLMDiagnostics.Errors)
	}

	res.SignalDetected = res.FactsCount > 0 || res.RuleMatchesCount > 0 || predClass == "INTRUSION"

	observedMITRE := collectObservedMITRE(cr)
	matched := matchExpectedMITRE(sc.Truth.MITRETechniques, observedMITRE)
	res.MatchedMITRE = matched
	res.MITREHit = len(matched) > 0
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
			return r == ',' || r == ' ' || r == ';' || r == '/'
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

func matchExpectedMITRE(expected []string, observed map[string]bool) []string {
	var hits []string
	for _, exp := range expected {
		norm := strings.ToUpper(strings.TrimSpace(exp))
		if norm == "" {
			continue
		}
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

// SummarizeMode computes aggregate classification, signal, MITRE, citation, and resource metrics for one mode.
func SummarizeMode(mode RunMode, results []ScenarioResult) ModeSummary {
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
		intrusionHit  int
		signalHit     int
		mitreExpected int
		mitreHit      int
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

		if r.Error != "" {
			s.ErrorCount++
		}
		if r.TotalClaims > 0 {
			sumCitations += r.CitationValidity
			citationRuns++
			sumClaims += r.TotalClaims
			sumVerified += r.VerifiedClaims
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
	}
	if citationRuns > 0 {
		s.MeanCitationValidity = round4(sumCitations / float64(citationRuns))
	}
	if sumClaims > 0 {
		s.VerifiedClaimRate = round4(float64(sumVerified) / float64(sumClaims))
	}
	if s.Scenarios > 0 {
		s.MeanWallSeconds = round2(s.TotalWallSeconds / float64(s.Scenarios))
		s.TotalWallSeconds = round2(s.TotalWallSeconds)
		s.MeanTokens = round2(float64(s.TotalTokens) / float64(s.Scenarios))
		s.P50WallSeconds = round2(medianFloat64(walls))
	}

	for cat, crs := range catBuckets {
		s.ByCategory[cat] = summarizeCategory(cat, crs)
	}
	return s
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
		deltas = append(deltas, AblationDelta{
			Mode:                  m,
			RecallDelta:           round4(cur.Recall - base.Recall),
			FPRDelta:              round4(cur.FPR - base.FPR),
			SignalRecallDelta:     round4(cur.SignalRecall - base.SignalRecall),
			MITRERecallDelta:      round4(cur.MITRERecall - base.MITRERecall),
			CitationValidityDelta: round4(cur.MeanCitationValidity - base.MeanCitationValidity),
			MeanWallSecondsDelta:  round2(cur.MeanWallSeconds - base.MeanWallSeconds),
			TotalTokens:           cur.TotalTokens,
			MeanTokens:            cur.MeanTokens,
		})
	}
	return deltas
}

func medianFloat64(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	cp := append([]float64(nil), vals...)
	sort.Float64s(cp)
	mid := len(cp) / 2
	if len(cp)%2 == 1 {
		return cp[mid]
	}
	return (cp[mid-1] + cp[mid]) / 2.0
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }
func round4(v float64) float64 { return math.Round(v*10000) / 10000 }
