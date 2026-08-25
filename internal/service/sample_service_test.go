package service

import (
	"testing"

	"protein-crystal-screening-yq/internal/domain"
	"protein-crystal-screening-yq/internal/science"
)

// testPolicy mirrors the demo thresholds documented in the README: pure enough
// samples become eligible, impure/aggregated ones become blocked.
func testPolicy() Policy {
	return Policy{
		MinimumPurity:      92,
		MaximumAggregation: 8,
		MinimumStability:   0.55,
	}
}

func sampleInput(name string, purity, aggregation float64) SampleInput {
	return SampleInput{
		ConstructID:    "construct-pxr17",
		Name:           name,
		Buffer:         "20 mM HEPES pH 7.5",
		Purity:         purity,
		Aggregation:     aggregation,
		Concentration:  8,
		StabilityScore: 0.82,
	}
}

// gateStatusRoundtrip is the invariant the quality detail view relies on: the
// evidence returned by the insight endpoint must carry the same gate status as
// the persisted sample in the list, for both eligible and blocked outcomes.
func gateStatusRoundtrip(t *testing.T, eligible bool) {
	service := &SampleService{state: NewState(), policy: testPolicy()}
	purity, aggregation := 96.0, 3.0
	if !eligible {
		purity, aggregation = 70.0, 20.0
	}
	sample, err := service.Create(sampleInput("PXR-17", purity, aggregation), "tester")
	if err != nil {
		t.Fatalf("create sample: %v", err)
	}

	// The list view reads sample.Status directly.
	listed := service.List()
	var listedStatus domain.SampleStatus
	for _, item := range listed {
		if item.ID == sample.ID {
			listedStatus = item.Status
		}
	}

	// The quality detail view reads evidence via the insight endpoint.
	evidence, err := service.Evidence(sample.ID)
	if err != nil {
		t.Fatalf("read evidence: %v", err)
	}

	if evidence.GateStatus != listedStatus {
		t.Fatalf("gate status mismatch: evidence=%s list=%s (expected them to match)",
			evidence.GateStatus, listedStatus)
	}
	if evidence.GateStatus == domain.SamplePending {
		t.Fatalf("gate status still pending after Create; expected eligible/blocked")
	}
	if eligible && evidence.GateStatus != domain.SampleEligible {
		t.Fatalf("expected eligible sample to report eligible gate, got %s", evidence.GateStatus)
	}
	if !eligible && evidence.GateStatus != domain.SampleBlocked {
		t.Fatalf("expected blocked sample to report blocked gate, got %s", evidence.GateStatus)
	}
}

func TestGateStatusMatchesListForEligibleSample(t *testing.T) {
	gateStatusRoundtrip(t, true)
}

func TestGateStatusMatchesListForBlockedSample(t *testing.T) {
	gateStatusRoundtrip(t, false)
}

// BuildEvidence must reflect the post-gate sample state, not the pending
// placeholder present before ApplyGate runs.
func TestBuildEvidenceReflectsAppliedGate(t *testing.T) {
	policy := science.SampleQualityPolicy{MinimumPurity: 92, MaximumAggregation: 8, MinimumStability: 0.55}
	blocked := domain.ProteinSample{Purity: 70, Aggregation: 20, StabilityScore: 0.82, Status: domain.SamplePending}
	blocked.ApplyGate(false, "blocked on purpose")
	if got := science.BuildEvidence(blocked, policy).GateStatus; got != domain.SampleBlocked {
		t.Fatalf("expected blocked evidence after ApplyGate, got %s", got)
	}
}
