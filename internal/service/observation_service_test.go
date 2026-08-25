package service

import (
	"testing"

	"protein-crystal-screening-yq/internal/domain"
)

// testPolicy matches the defaults used by app.New so the service behaves the same
// in tests as it does in production.
func testPolicy() Policy {
	return Policy{
		MinimumPurity:        92,
		MaximumAggregation:   8,
		MinimumStability:     0.55,
		MinimumCrystalSize:   20,
		MinimumIntegrity:     0.62,
		MinimumBirefringence: 0.25,
		MinimumConfidence:    0.58,
	}
}

// seedBatch sets up an eligible sample plus a running batch with one condition,
// returning the IDs the observation service needs.
func seedBatch(t *testing.T, runtime *Runtime) (domain.ID, domain.ID) {
	t.Helper()
	sample, err := runtime.Samples.Create(SampleInput{
		ConstructID:    "construct-A",
		Name:           "蛋白 A",
		Buffer:         "HEPES",
		Purity:         96,
		Aggregation:    4,
		Concentration:  12,
		StabilityScore: 0.8,
	}, "tester")
	if err != nil {
		t.Fatalf("seed sample: %v", err)
	}
	if !sample.CanStartBatch() {
		t.Fatalf("sample should be eligible to start a batch, gate=%q", sample.GateReason)
	}
	batch, err := runtime.Batches.Create(BatchInput{
		SampleID:          sample.ID.String(),
		BaseLabel:         "matrix",
		PHValues:          []float64{7.0},
		Precipitant:       "PEG 4000",
		PrecipitantValues: []float64{20},
		Salt:              "NaCl",
		SaltMolar:         0.2,
		Temperature:       18,
	}, "tester")
	if err != nil {
		t.Fatalf("seed batch: %v", err)
	}
	if len(batch.ConditionSet.Conditions) == 0 {
		t.Fatal("batch has no conditions")
	}
	return batch.ID, batch.ConditionSet.Conditions[0].ID
}

func observationInput(batchID, conditionID domain.ID, confidence float64) ObservationInput {
	return ObservationInput{
		BatchID:       batchID.String(),
		ConditionID:   conditionID.String(),
		CrystalCount:  3,
		SizeMicron:    40,
		Integrity:     0.8,
		Birefringence: 0.5,
		Confidence:    confidence,
		Morphology:    "针状",
	}
}

// recommendationForObservation finds the recommendation linked to an observation
// (if any) by matching SourceID.
func recommendationForObservation(runtime *Runtime, observationID domain.ID) (domain.RescreenRecommendation, bool) {
	for _, recommendation := range runtime.Recommendations.List() {
		if recommendation.SourceID == observationID {
			return recommendation, true
		}
	}
	return domain.RescreenRecommendation{}, false
}

func TestObservationLowConfidenceRequestsIndependentReview(t *testing.T) {
	runtime := NewRuntime(testPolicy())
	batchID, conditionID := seedBatch(t, runtime)

	// Morphology passes (size/integrity/birefringence ok) but confidence is below
	// the 0.58 floor, so the observation must land in review and trigger an
	// independent-review recommendation.
	observation, err := runtime.Observations.Create(observationInput(batchID, conditionID, 0.4), "observer")
	if err != nil {
		t.Fatalf("create observation: %v", err)
	}
	if observation.Status != domain.ObservationReview {
		t.Fatalf("status = %q, want %q", observation.Status, domain.ObservationReview)
	}
	if !observation.NeedsIndependentReview() {
		t.Fatal("NeedsIndependentReview() = false, want true")
	}
	recommendation, ok := recommendationForObservation(runtime, observation.ID)
	if !ok {
		t.Fatal("expected an independent-review recommendation to be created for the low-confidence observation")
	}
	if recommendation.Decision != domain.ReviewPending {
		t.Fatalf("recommendation decision = %q, want %q", recommendation.Decision, domain.ReviewPending)
	}
	if recommendation.Reason != observation.Reason {
		t.Fatalf("recommendation reason = %q, want %q", recommendation.Reason, observation.Reason)
	}

	// The reminder job relies on pending recommendations being visible through Reviews.List.
	pending := 0
	for _, item := range runtime.Reviews.List() {
		if item.Decision == domain.ReviewPending {
			pending++
		}
	}
	if pending != 1 {
		t.Fatalf("pending reviews = %d, want 1", pending)
	}

	// A review-requested audit event must be recorded so the dashboard reflects it.
	found := false
	for _, event := range runtime.Audits.Events(64) {
		if event.Type == domain.EventReviewRequested && event.EntityID == recommendation.ID {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected a review_requested audit event for the new recommendation")
	}
}

func TestObservationHighConfidenceMorphologyPassBecomesCandidate(t *testing.T) {
	runtime := NewRuntime(testPolicy())
	batchID, conditionID := seedBatch(t, runtime)

	// Confidence above the floor and morphology passing => candidate flow, no review.
	observation, err := runtime.Observations.Create(observationInput(batchID, conditionID, 0.9), "observer")
	if err != nil {
		t.Fatalf("create observation: %v", err)
	}
	if observation.Status != domain.ObservationCandidate {
		t.Fatalf("status = %q, want %q", observation.Status, domain.ObservationCandidate)
	}
	if observation.NeedsIndependentReview() {
		t.Fatal("NeedsIndependentReview() = true, want false for a candidate observation")
	}
	if _, ok := recommendationForObservation(runtime, observation.ID); ok {
		t.Fatal("candidate observation must not create a review recommendation")
	}
}
