package science

import (
	"testing"

	"protein-crystal-screening-yq/internal/domain"
)

func policy() MorphologyPolicy {
	return MorphologyPolicy{
		MinimumSize:          20,
		MinimumIntegrity:     0.62,
		MinimumBirefringence: 0.25,
		MinimumConfidence:    0.58,
	}
}

func passingMorphology(confidence float64) domain.CrystalObservation {
	return domain.CrystalObservation{
		CrystalCount:  3,
		SizeMicron:    40,
		Integrity:     0.8,
		Birefringence: 0.5,
		Confidence:    confidence,
	}
}

// Rule 6: low-confidence observations must go to independent review even when
// morphology would otherwise pass — the candidate gate is never reached.
func TestAssessMorphologyLowConfidenceReviewsBeforeCandidate(t *testing.T) {
	result := AssessMorphology(passingMorphology(0.4), policy())
	if result.Status != domain.ObservationReview {
		t.Fatalf("status = %q, want %q (confidence should gate candidate flow)", result.Status, domain.ObservationReview)
	}
}

// Sufficient confidence + passing morphology => candidate flow.
func TestAssessMorphologyHighConfidenceMorphologyPassIsCandidate(t *testing.T) {
	result := AssessMorphology(passingMorphology(0.9), policy())
	if result.Status != domain.ObservationCandidate {
		t.Fatalf("status = %q, want %q", result.Status, domain.ObservationCandidate)
	}
}

// Sufficient confidence but weak morphology with crystals => rescreen candidate
// (local-gradient rescreen, not an independent review).
func TestAssessMorphologyConfidentButWeakMorphologyRescreens(t *testing.T) {
	observation := domain.CrystalObservation{
		CrystalCount: 1, SizeMicron: 5, Integrity: 0.3, Birefringence: 0.1, Confidence: 0.9,
	}
	result := AssessMorphology(observation, policy())
	if result.Status != domain.ObservationRescreen {
		t.Fatalf("status = %q, want %q", result.Status, domain.ObservationRescreen)
	}
}

// Sufficient confidence, no crystals, weak morphology => negative.
func TestAssessMorphologyConfidentNoCrystalsIsNegative(t *testing.T) {
	observation := domain.CrystalObservation{
		CrystalCount: 0, SizeMicron: 0, Integrity: 0, Birefringence: 0, Confidence: 0.9,
	}
	result := AssessMorphology(observation, policy())
	if result.Status != domain.ObservationNegative {
		t.Fatalf("status = %q, want %q", result.Status, domain.ObservationNegative)
	}
}
