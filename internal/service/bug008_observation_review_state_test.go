package service

import (
	"testing"

	"protein-crystal-screening-yq/internal/domain"
)

func TestBug008ObservationReviewStateLowConfidenceCreatesReview(t *testing.T) {
	runtime := NewRuntime(Policy{
		MinimumPurity: 92, MaximumAggregation: 8, MinimumStability: 0.55,
		MinimumCrystalSize: 50, MinimumIntegrity: 0.7,
		MinimumBirefringence: 0.7, MinimumConfidence: 0.8,
	})
	sample, err := runtime.Samples.Create(SampleInput{
		Name: "low-confidence-observation", Purity: 96, Aggregation: 2,
		Concentration: 3, StabilityScore: 0.8,
	}, "test")
	if err != nil {
		t.Fatalf("create sample: %v", err)
	}
	batch, err := runtime.Batches.Create(BatchInput{
		SampleID: sample.ID.String(), PHValues: []float64{6},
		Precipitant: "PEG", PrecipitantValues: []float64{20},
		Salt: "NaCl", SaltMolar: 0.1,
	}, "test")
	if err != nil {
		t.Fatalf("create batch: %v", err)
	}
	conditions := runtime.Batches.Conditions(batch.ID)
	observation, err := runtime.Observations.Create(ObservationInput{
		BatchID: batch.ID.String(), ConditionID: conditions[0].ID.String(),
		CrystalCount: 1, SizeMicron: 20, Integrity: 0.4,
		Birefringence: 0.4, Confidence: 0.3, Morphology: "fragmented",
	}, "test")
	if err != nil {
		t.Fatalf("create observation: %v", err)
	}
	if observation.Status != domain.ObservationReview {
		t.Fatalf("observation status = %s, want review", observation.Status)
	}
	if got := len(runtime.Reviews.List()); got != 1 {
		t.Fatalf("review recommendations = %d, want 1", got)
	}
}

func TestBug008ObservationReviewStateStrongCandidateRegression(t *testing.T) {
	runtime := NewRuntime(Policy{
		MinimumPurity: 92, MaximumAggregation: 8, MinimumStability: 0.55,
		MinimumCrystalSize: 50, MinimumIntegrity: 0.7,
		MinimumBirefringence: 0.7, MinimumConfidence: 0.8,
	})
	sample, err := runtime.Samples.Create(SampleInput{
		Name: "strong-observation", Purity: 96, Aggregation: 2,
		Concentration: 3, StabilityScore: 0.8,
	}, "test")
	if err != nil {
		t.Fatalf("create sample: %v", err)
	}
	batch, err := runtime.Batches.Create(BatchInput{
		SampleID: sample.ID.String(), PHValues: []float64{6},
		Precipitant: "PEG", PrecipitantValues: []float64{20},
		Salt: "NaCl", SaltMolar: 0.1,
	}, "test")
	if err != nil {
		t.Fatalf("create batch: %v", err)
	}
	conditions := runtime.Batches.Conditions(batch.ID)
	observation, err := runtime.Observations.Create(ObservationInput{
		BatchID: batch.ID.String(), ConditionID: conditions[0].ID.String(),
		CrystalCount: 2, SizeMicron: 80, Integrity: 0.95,
		Birefringence: 0.95, Confidence: 0.95, Morphology: "well-formed",
	}, "test")
	if err != nil {
		t.Fatalf("create observation: %v", err)
	}
	if observation.Status != domain.ObservationCandidate {
		t.Fatalf("observation status = %s, want candidate", observation.Status)
	}
}
