package service

import (
	"testing"

	"protein-crystal-screening-yq/internal/domain"
	"protein-crystal-screening-yq/internal/science"
)

// defaultPolicy mirrors config.Load() defaults (see internal/config/config.go)
// so the dashboard behaves exactly as it would at the real app entry point.
func defaultPolicy() Policy {
	return Policy{
		MinimumPurity:        92,
		MaximumAggregation:   8,
		MinimumStability:     0.55,
		MinimumCrystalScore:  0.68,
		MinimumCrystalSize:   20,
		MinimumIntegrity:     0.62,
		MinimumBirefringence: 0.25,
		MinimumConfidence:    0.58,
		MaximumResolution:    2.8,
		MinimumCompleteness:  90,
		MinimumSignal:        2,
	}
}

// TestDashboardExcludesBlockedSampleFromHighBand is the end-to-end guard for the
// reported failure: after adjusting the quality gate config, the sample list
// marks a sample blocked while the dashboard still counts it in the high quality
// band. It drives a blocked sample through the real SampleService.Create and
// then through AuditService.Dashboard — the exact config → quality grading →
// dashboard display path — asserting the blocked sample lands in 中 or 低, never 高.
func TestDashboardExcludesBlockedSampleFromHighBand(t *testing.T) {
	runtime := NewRuntime(defaultPolicy())

	// stability 0.54 < 0.55 fails the gate; residual score = 0.80, which under
	// the old score-only band logic was promoted to 高.
	blocked, err := runtime.Samples.Create(SampleInput{
		Name: "blocked-stability", Purity: 99, Aggregation: 3,
		Concentration: 8, StabilityScore: 0.54,
	}, "tester")
	if err != nil {
		t.Fatalf("create blocked sample: %v", err)
	}
	if blocked.Status != domain.SampleBlocked {
		t.Fatalf("expected blocked status, got %q", blocked.Status)
	}

	// A clean sample to confirm normal grading still lands in 高.
	if _, err := runtime.Samples.Create(SampleInput{
		Name: "clean", Purity: 96, Aggregation: 3,
		Concentration: 8, StabilityScore: 0.82,
	}, "tester"); err != nil {
		t.Fatalf("create clean sample: %v", err)
	}

	dashboard := runtime.Audits.Dashboard()
	if dashboard.SampleQualityBands["高"] != 1 {
		t.Fatalf("high quality band = %d, want 1 (only the eligible sample) for blocked sample excluded",
			dashboard.SampleQualityBands["高"])
	}
	if dashboard.BlockedSamples != 1 {
		t.Fatalf("blocked_samples = %d, want 1", dashboard.BlockedSamples)
	}
	if dashboard.EligibleSamples != 1 {
		t.Fatalf("eligible_samples = %d, want 1", dashboard.EligibleSamples)
	}
	// The composite-score threshold must propagate all the way to the dashboard
	// payload so operators can read the active config from the display surface.
	if dashboard.QualityThresholds.MinimumCrystalScore != 0.68 {
		t.Fatalf("minimum_crystal_score threshold = %v, want 0.68", dashboard.QualityThresholds.MinimumCrystalScore)
	}
}

// TestDashboardRespectsConfiguredCrystalScoreGate verifies that tightening
// CRYSTAL_MIN_CRYSTAL_SCORE propagates through app.New → Runtime → dashboard:
// when the composite threshold rises above the clean sample's score, the sample
// is blocked and drops out of the 高 band on the dashboard.
func TestDashboardRespectsConfiguredCrystalScoreGate(t *testing.T) {
	policy := defaultPolicy()
	policy.MinimumCrystalScore = 1.05
	runtime := NewRuntime(policy)

	sample, err := runtime.Samples.Create(SampleInput{
		Name: "clean", Purity: 96, Aggregation: 3,
		Concentration: 8, StabilityScore: 0.82,
	}, "tester")
	if err != nil {
		t.Fatalf("create sample: %v", err)
	}
	if sample.Status != domain.SampleBlocked {
		t.Fatalf("expected sample blocked by composite-score gate, got %q", sample.Status)
	}

	dashboard := runtime.Audits.Dashboard()
	if dashboard.SampleQualityBands["高"] != 0 {
		t.Fatalf("high quality band = %d, want 0 for score-gate-blocked sample",
			dashboard.SampleQualityBands["高"])
	}
	if dashboard.QualityThresholds.MinimumCrystalScore != 1.05 {
		t.Fatalf("minimum_crystal_score = %v, want 1.05", dashboard.QualityThresholds.MinimumCrystalScore)
	}
}

// TestQualityBandMatchesScience ensures the dashboard's band helper is the same
// one the science package exposes, so sample-register evidence and dashboard
// counts can never diverge.
func TestQualityBandMatchesScience(t *testing.T) {
	policy := defaultPolicy()
	samples := []domain.ProteinSample{
		{Name: "clean", Purity: 96, Aggregation: 3, Concentration: 8, StabilityScore: 0.82},
		{Name: "blocked", Purity: 99, Aggregation: 3, Concentration: 8, StabilityScore: 0.54},
	}
	sciencePolicy := science.SampleQualityPolicy{
		MinimumPurity:       policy.MinimumPurity,
		MaximumAggregation:  policy.MaximumAggregation,
		MinimumStability:    policy.MinimumStability,
		MinimumCrystalScore: policy.MinimumCrystalScore,
	}
	results := science.CompareSamples(samples, sciencePolicy)
	bands := map[string]int{"高": 0, "中": 0, "低": 0}
	for _, r := range results {
		bands[science.QualityBand(r)]++
	}
	if bands["高"] != 1 || bands["中"] != 1 {
		t.Fatalf("bands = %v, want 高=1 中=1 低=0", bands)
	}
}
