package science

import (
	"testing"

	"protein-crystal-screening-yq/internal/domain"
)

// defaultPolicy mirrors the config defaults wired in internal/config/config.go
// (CRYSTAL_MIN_PURITY 92, CRYSTAL_MAX_AGGREGATION 8, CRYSTAL_MIN_STABILITY
// 0.55, CRYSTAL_MIN_CRYSTAL_SCORE 0.68).
func defaultPolicy() SampleQualityPolicy {
	return SampleQualityPolicy{
		MinimumPurity:       92,
		MaximumAggregation:  8,
		MinimumStability:    0.55,
		MinimumCrystalScore: 0.68,
	}
}

// TestBlockedSampleNotInHighBand reproduces the reported failure: a sample
// that is blocked at the gate (stability just below threshold) still scored
// 0.80 under the old logic and was counted into the "高" quality band on the
// dashboard, contradicting the sample register's blocked badge. The fix routes
// band assignment through QualityBand, which never promotes a blocked sample.
func TestBlockedSampleNotInHighBand(t *testing.T) {
	// stability 0.54 < 0.55 fails the gate; score = 1 - 0.2 = 0.80 (the exact
	// value that previously landed a blocked sample in the 高 band).
	blocked := domain.ProteinSample{
		Name: "blocked-only-stability", Purity: 99, Aggregation: 3,
		Concentration: 8, StabilityScore: 0.54,
	}
	result := AssessSample(blocked, defaultPolicy())
	if result.Eligible {
		t.Fatalf("expected sample to be blocked, got eligible")
	}
	band := QualityBand(result)
	if band == "高" {
		t.Fatalf("blocked sample placed in high quality band = %q, want 0 for blocked sample", band)
	}
}

// TestDefaultThresholdsNormalGrading ensures that under the default thresholds
// a clean sample grades into the high band and is eligible — i.e. the normal
// grading path is unaffected by the new composite-score gate.
func TestDefaultThresholdsNormalGrading(t *testing.T) {
	clean := domain.ProteinSample{
		Name: "clean", Purity: 96, Aggregation: 3,
		Concentration: 8, StabilityScore: 0.82,
	}
	result := AssessSample(clean, defaultPolicy())
	if !result.Eligible {
		t.Fatalf("expected clean sample to be eligible under default thresholds, reasons=%v", result.Reasons)
	}
	if got := QualityBand(result); got != "高" {
		t.Fatalf("clean sample band = %q, want 高", got)
	}
}

// TestLowScoreGateBlocks confirms the composite-score gate, fed by config,
// now participates in eligibility so the dashboard band and sample register
// stay aligned when a tighter CRYSTAL_MIN_CRYSTAL_SCORE is configured. A clean
// sample scores the full 1.0; raising the threshold above 1.0 must block it
// purely on the score gate (exercising the gate in isolation from the
// dimension thresholds).
func TestLowScoreGateBlocks(t *testing.T) {
	strict := defaultPolicy()
	strict.MinimumCrystalScore = 1.05
	clean := domain.ProteinSample{
		Name: "clean-strict", Purity: 96, Aggregation: 3,
		Concentration: 8, StabilityScore: 0.82,
	}
	result := AssessSample(clean, strict)
	if result.Eligible {
		t.Fatalf("expected sample to be blocked by composite-score gate")
	}
	if got := QualityBand(result); got == "高" {
		t.Fatalf("score-gate-blocked sample placed in high band = %q", got)
	}
}

// TestCompareSamplesDashboardBands exercises the exact path the dashboard uses:
// CompareSamples → QualityBand aggregation. With one clean and one blocked
// sample, the high band must reflect only the eligible sample.
func TestCompareSamplesDashboardBands(t *testing.T) {
	samples := []domain.ProteinSample{
		{Name: "clean", Purity: 96, Aggregation: 3, Concentration: 8, StabilityScore: 0.82},
		{Name: "blocked", Purity: 99, Aggregation: 3, Concentration: 8, StabilityScore: 0.54},
	}
	results := CompareSamples(samples, defaultPolicy())
	bands := map[string]int{"高": 0, "中": 0, "低": 0}
	for _, r := range results {
		bands[QualityBand(r)]++
	}
	if bands["高"] != 1 {
		t.Fatalf("high quality band = %d, want 1 (only the eligible sample)", bands["高"])
	}
}
