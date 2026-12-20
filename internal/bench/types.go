package bench

import "time"

// ExpectedClass classifies a benchmark scenario's ground-truth security disposition.
type ExpectedClass string

const (
	ClassIntrusion ExpectedClass = "INTRUSION"
	ClassBenign    ExpectedClass = "BENIGN"
)

// RunMode selects the investigation execution mode passed to `ir-workbench investigate`.
type RunMode string

const (
	ModeNoLLM      RunMode = "no-llm"
	ModeDelta      RunMode = "delta"
	ModeFull       RunMode = "full"
	ModeLocalSmall RunMode = "local-small"
)

// ParseRunMode canonicalizes a CLI run mode string.
func ParseRunMode(raw string) (RunMode, bool) {
	switch raw {
	case string(ModeNoLLM):
		return ModeNoLLM, true
	case string(ModeDelta):
		return ModeDelta, true
	case string(ModeFull):
		return ModeFull, true
	case string(ModeLocalSmall):
		return ModeLocalSmall, true
	default:
		return "", false
	}
}

// ModeCLIFlags returns the black-box CLI flags appended before the target path.
func (m RunMode) ModeCLIFlags() []string {
	switch m {
	case ModeNoLLM:
		return []string{"--no-llm"}
	case ModeDelta:
		return []string{"--llm-mode", "delta"}
	case ModeFull:
		return []string{"--llm-mode", "full"}
	case ModeLocalSmall:
		return []string{"--llm-mode", "delta", "--llm-profile", "local-small"}
	default:
		return nil
	}
}

// ScenarioMeta stores scenario identification, format, and upstream provenance metadata.
type ScenarioMeta struct {
	ID              string `json:"id"`
	Title           string `json:"title"`
	Category        string `json:"category"`
	EvidenceFile    string `json:"evidence_file"`
	Format          string `json:"format"`
	Provenance      string `json:"provenance"`
	UpstreamRepo    string `json:"upstream_repo"`
	UpstreamCommit  string `json:"upstream_commit"`
	UpstreamPath    string `json:"upstream_path"`
	UpstreamLicense string `json:"upstream_license"`
}

// GroundTruth stores independently authored/upstream labels and checksum verification.
type GroundTruth struct {
	ScenarioID      string        `json:"scenario_id"`
	ExpectedClass   ExpectedClass `json:"expected_class"`
	MITRETechniques []string      `json:"mitre_techniques"`
	EvidenceSHA256  string        `json:"evidence_sha256"`
	Provenance      string        `json:"provenance"`
	SourceURL       string        `json:"source_url"`
}

// Scenario pairs metadata, ground truth, and local filesystem paths.
type Scenario struct {
	Meta         ScenarioMeta
	Truth        GroundTruth
	Dir          string
	EvidencePath string
}

// CitationFailure captures one unverified citation returned inside `case_report.json`.
type CitationFailure struct {
	ClaimID       string `json:"claim_id"`
	ClaimCategory string `json:"claim_category,omitempty"`
	ClaimStatus   string `json:"claim_status,omitempty"`
	AnchorID      string `json:"anchor_id,omitempty"`
	Domain        string `json:"domain,omitempty"`
	ArtifactKind  string `json:"artifact_kind,omitempty"`
	VerifyMethod  string `json:"verify_method"`
	VerifyDetail  string `json:"verify_detail"`
}

// CitationFailureReason aggregates unverified citations sharing a (VerifyMethod, VerifyDetail) pair.
type CitationFailureReason struct {
	VerifyMethod string   `json:"verify_method"`
	VerifyDetail string   `json:"verify_detail"`
	Count        int      `json:"count"`
	Scenarios    []string `json:"scenarios,omitempty"`
}

// CitationFailureBreakdown summarizes unverified citation diagnostics across a mode run.
type CitationFailureBreakdown struct {
	TotalUnverifiedCitations int                     `json:"total_unverified_citations"`
	ByVerifyMethod           map[string]int          `json:"by_verify_method,omitempty"`
	ByVerifyDetail           []CitationFailureReason `json:"by_verify_detail,omitempty"`
}

// SOCBenchEfficacy groups detection accuracy and grounding efficacy metrics.
type SOCBenchEfficacy struct {
	Recall       float64 `json:"recall"`
	Precision    float64 `json:"precision"`
	F1           float64 `json:"f1"`
	FPR          float64 `json:"fpr"`
	SignalRecall float64 `json:"signal_recall"`
	MITRERecall                   float64 `json:"mitre_recall"`
	MeanEvidenceChainCompleteness float64 `json:"mean_evidence_chain_completeness,omitempty"`
}

// SOCBenchLatency groups wall-clock latency distribution metrics (seconds).
type SOCBenchLatency struct {
	MeanWallSeconds  float64 `json:"mean_wall_seconds"`
	P50WallSeconds   float64 `json:"p50_wall_seconds"`
	P95WallSeconds   float64 `json:"p95_wall_seconds"`
	TotalWallSeconds float64 `json:"total_wall_seconds"`
}

// SOCBenchCost groups token consumption and estimated blended USD cost metrics.
type SOCBenchCost struct {
	TotalTokens           int     `json:"total_tokens"`
	MeanTokens            float64 `json:"mean_tokens"`
	TotalEstimatedCostUSD float64 `json:"total_estimated_cost_usd"`
	MeanEstimatedCostUSD  float64 `json:"mean_estimated_cost_usd"`
	AssumedUSDPer1MTokens float64 `json:"assumed_usd_per_1m_tokens"`
}

// SOCBenchReliability groups citation verification validity and execution/LLM error metrics.
type SOCBenchReliability struct {
	MeanCitationValidity     float64 `json:"mean_citation_validity"`
	WeightedCitationValidity float64 `json:"weighted_citation_validity"`
	VerifiedClaimRate        float64 `json:"verified_claim_rate"`
	ErrorCount               int     `json:"error_count"`
	LLMErrorsTotal           int     `json:"llm_errors_total"`
}

// SOCBenchPillars organizes metrics along the four SOCBench evaluation pillars.
type SOCBenchPillars struct {
	Efficacy    SOCBenchEfficacy    `json:"efficacy"`
	Latency     SOCBenchLatency     `json:"latency"`
	Cost        SOCBenchCost        `json:"cost"`
	Reliability SOCBenchReliability `json:"reliability"`
}

// ScenarioResult records the measured output for one (scenario, mode) run.
type ScenarioResult struct {
	ScenarioID        string            `json:"scenario_id"`
	Category          string            `json:"category"`
	Mode              RunMode           `json:"mode"`
	ExpectedClass     ExpectedClass     `json:"expected_class"`
	ExpectedMITRE     []string          `json:"expected_mitre,omitempty"`
	Verdict           string            `json:"verdict"`
	PredictedClass    string            `json:"predicted_class"` // "INTRUSION", "BENIGN", "INCONCLUSIVE", "ERROR"
	ConfidencePct     float64           `json:"confidence_pct"`
	WallSeconds       float64           `json:"wall_seconds"`
	TotalTokens       int               `json:"total_tokens"`
	TokensByPhase     map[string]int    `json:"tokens_by_phase,omitempty"`
	EstimatedCostUSD  float64           `json:"estimated_cost_usd,omitempty"`
	LLMModel          string            `json:"llm_model,omitempty"`
	IngestedRecords   int               `json:"ingested_records"`
	FactsCount        int               `json:"facts_count"`
	UnverifiedCount   int               `json:"unverified_count"`
	RuleMatchesCount  int               `json:"rule_matches_count"`
	TotalClaims       int               `json:"total_claims"`
	VerifiedClaims    int               `json:"verified_claims"`
	TotalCitations    int               `json:"total_citations,omitempty"`
	VerifiedCitations int               `json:"verified_citations,omitempty"`
	CitationValidity  float64           `json:"citation_validity"`
	CitationFailures  []CitationFailure `json:"citation_failures,omitempty"`
	MatchedMITRE              []string          `json:"matched_mitre,omitempty"`
	EvidenceChainCompleteness float64           `json:"evidence_chain_completeness,omitempty"`
	SignalDetected            bool              `json:"signal_detected"`
	MITREHit          bool              `json:"mitre_hit"`
	DeltaResolved     *bool             `json:"delta_resolved,omitempty"`
	LLMErrors         int               `json:"llm_errors,omitempty"`
	Error             string            `json:"error,omitempty"`
}

// CategoryMetrics summarizes detection and signal performance inside one scenario category.
type CategoryMetrics struct {
	Category     string  `json:"category"`
	Scenarios    int     `json:"scenarios"`
	TP           int     `json:"tp"`
	FP           int     `json:"fp"`
	TN           int     `json:"tn"`
	FN           int     `json:"fn"`
	Inconclusive int     `json:"inconclusive"`
	Errors       int     `json:"errors"`
	Recall       float64 `json:"recall"`
	FPR          float64 `json:"fpr"`
	SignalRecall float64 `json:"signal_recall"`
	MeanWallSec  float64 `json:"mean_wall_seconds"`
	MeanTokens   float64 `json:"mean_tokens"`
}

// ModeSummary aggregates classification, citation, MITRE, latency, cost, and token metrics across scenarios.
type ModeSummary struct {
	Mode                     RunMode                    `json:"mode"`
	Scenarios                int                        `json:"scenarios"`
	IntrusionTotal           int                        `json:"intrusion_total"`
	BenignTotal              int                        `json:"benign_total"`
	TP                       int                        `json:"tp"`
	FP                       int                        `json:"fp"`
	TN                       int                        `json:"tn"`
	FN                       int                        `json:"fn"`
	BenignExactTN            int                        `json:"benign_exact_tn"`
	InconclusiveOnAttack     int                        `json:"inconclusive_on_attack"`
	InconclusiveOnBenign     int                        `json:"inconclusive_on_benign"`
	ErrorCount               int                        `json:"error_count"`
	LLMErrorsTotal           int                        `json:"llm_errors_total,omitempty"`
	Precision                float64                    `json:"precision"`
	Recall                   float64                    `json:"recall"`
	F1                       float64                    `json:"f1"`
	FPR                      float64                    `json:"fpr"`
	SignalRecall             float64                    `json:"signal_recall"`
	MITRERecall                   float64                    `json:"mitre_recall"`
	MeanEvidenceChainCompleteness float64                    `json:"mean_evidence_chain_completeness,omitempty"`
	TotalClaims                   int                        `json:"total_claims,omitempty"`
	VerifiedClaims           int                        `json:"verified_claims,omitempty"`
	TotalCitations           int                        `json:"total_citations,omitempty"`
	VerifiedCitations        int                        `json:"verified_citations,omitempty"`
	MeanCitationValidity     float64                    `json:"mean_citation_validity"`
	WeightedCitationValidity float64                    `json:"weighted_citation_validity"`
	VerifiedClaimRate        float64                    `json:"verified_claim_rate"`
	MeanWallSeconds          float64                    `json:"mean_wall_seconds"`
	P50WallSeconds           float64                    `json:"p50_wall_seconds"`
	P95WallSeconds           float64                    `json:"p95_wall_seconds"`
	TotalWallSeconds         float64                    `json:"total_wall_seconds"`
	TotalTokens              int                        `json:"total_tokens"`
	MeanTokens               float64                    `json:"mean_tokens"`
	TotalEstimatedCostUSD    float64                    `json:"total_estimated_cost_usd"`
	MeanEstimatedCostUSD     float64                    `json:"mean_estimated_cost_usd"`
	AssumedUSDPer1MTokens    float64                    `json:"assumed_usd_per_1m_tokens,omitempty"`
	SOCBench                 SOCBenchPillars            `json:"socbench"`
	CitationFailures         *CitationFailureBreakdown  `json:"citation_failures,omitempty"`
	ByCategory               map[string]CategoryMetrics `json:"by_category"`
}

// AblationDelta measures one LLM mode relative to the zero-token `no-llm` baseline.
type AblationDelta struct {
	Mode                           RunMode `json:"mode"`
	RecallDelta                    float64 `json:"recall_delta"`
	FPRDelta                       float64 `json:"fpr_delta"`
	F1Delta                        float64 `json:"f1_delta"`
	MultiHopReasoningGain          float64 `json:"multi_hop_reasoning_gain"`
	SignalRecallDelta              float64 `json:"signal_recall_delta"`
	MITRERecallDelta               float64 `json:"mitre_recall_delta"`
	EvidenceChainCompletenessDelta float64 `json:"evidence_chain_completeness_delta,omitempty"`
	CitationValidityDelta          float64 `json:"citation_validity_delta"`
	MeanWallSecondsDelta           float64 `json:"mean_wall_seconds_delta"`
	P50WallSecondsDelta            float64 `json:"p50_wall_seconds_delta"`
	P95WallSecondsDelta            float64 `json:"p95_wall_seconds_delta"`
	TotalTokens                    int     `json:"total_tokens"`
	MeanTokens                     float64 `json:"mean_tokens"`
	TotalEstimatedCostUSD          float64 `json:"total_estimated_cost_usd"`
	MeanEstimatedCostUSD           float64 `json:"mean_estimated_cost_usd"`
}

// BenchmarkReport is the top-level artifact written to `summary.json` and `report.md`.
type BenchmarkReport struct {
	GeneratedAt             time.Time               `json:"generated_at"`
	BinaryPath              string                  `json:"binary_path"`
	ScenariosDir            string                  `json:"scenarios_dir"`
	ScenarioCount           int                     `json:"scenario_count"`
	CostOverrideUSDPer1M    float64                 `json:"cost_override_usd_per_1m,omitempty"`
	CostEstimateMethodology string                  `json:"cost_estimate_methodology,omitempty"`
	Modes                   []RunMode               `json:"modes"`
	Summaries               map[RunMode]ModeSummary `json:"summaries"`
	AblationDeltas          []AblationDelta         `json:"ablation_deltas,omitempty"`
	Results                 []ScenarioResult        `json:"results"`
}
