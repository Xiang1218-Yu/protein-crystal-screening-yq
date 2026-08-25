package service

import (
	"testing"
)

func TestBug010DiffractionStatusKeepsPartialQualityForReview(t *testing.T) {
	runtime, observationID := diffractionRuntime(t)
	run, _, err := runtime.Diffractions.Record(DiffractionInput{
		ObservationID: observationID, Beamline: "BL-7",
		Resolution: 3.5, Completeness: 96, Signal: 5,
	}, "test")
	if err != nil {
		t.Fatalf("record diffraction: %v", err)
	}
	if run.Status != "review" {
		t.Fatalf("diffraction status = %s, want review", run.Status)
	}
}

func TestBug010DiffractionStatusKeepsCompleteQualityAsCandidate(t *testing.T) {
	runtime, observationID := diffractionRuntime(t)
	run, _, err := runtime.Diffractions.Record(DiffractionInput{
		ObservationID: observationID, Beamline: "BL-7",
		Resolution: 2.2, Completeness: 98, Signal: 12,
	}, "test")
	if err != nil {
		t.Fatalf("record diffraction: %v", err)
	}
	if run.Status != "candidate" {
		t.Fatalf("diffraction status = %s, want candidate", run.Status)
	}
}

func diffractionRuntime(t *testing.T) (*Runtime, string) {
	t.Helper()
	runtime := NewRuntime(Policy{
		MinimumPurity:        92,
		MaximumAggregation:   8,
		MinimumStability:     0.55,
		MinimumCrystalSize:   50,
		MinimumIntegrity:     0.7,
		MinimumBirefringence: 0.7,
		MinimumConfidence:    0.8,
		MaximumResolution:    3,
		MinimumCompleteness:  90,
		MinimumSignal:        6,
	})
	sample, err := runtime.Samples.Create(SampleInput{
		Name: "diffraction-status", Purity: 96, Aggregation: 2,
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
	condition := runtime.Batches.Conditions(batch.ID)[0]
	observation, err := runtime.Observations.Create(ObservationInput{
		BatchID: batch.ID.String(), ConditionID: condition.ID.String(),
		CrystalCount: 1, SizeMicron: 80, Integrity: 0.95,
		Birefringence: 0.95, Confidence: 0.95, Morphology: "well-formed",
	}, "test")
	if err != nil {
		t.Fatalf("create observation: %v", err)
	}
	return runtime, observation.ID.String()
}
