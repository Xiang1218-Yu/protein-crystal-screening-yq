package service

import (
	"testing"

	"protein-crystal-screening-yq/internal/domain"
)

func TestBug005OrphanAssessmentInsightReturnsNotFound(t *testing.T) {
	runtime := NewRuntime(Policy{
		MaximumResolution: 2.8, MinimumCompleteness: 90, MinimumSignal: 2,
	})
	runtime.State.Diffractions["orphan-run"] = domain.DiffractionRun{
		ID: "orphan-run", ObservationID: "observation-1", Resolution: 2.5,
		Completeness: 95, Signal: 5, Status: domain.DiffractionCandidate,
	}
	_, err := runtime.Diffractions.Insight("orphan-run")
	if err == nil {
		t.Fatal("orphan diffraction insight returned success")
	}
	if err.Kind != domain.NotFound {
		t.Fatalf("error kind = %s, want not_found", err.Kind)
	}
}

func TestBug005OrphanAssessmentStoredInsight(t *testing.T) {
	runtime := NewRuntime(Policy{
		MaximumResolution: 2.8, MinimumCompleteness: 90, MinimumSignal: 2,
	})
	observation := domain.CrystalObservation{ID: "observation-1"}
	runtime.State.Observations[observation.ID] = observation
	run, _, err := runtime.Diffractions.Record(DiffractionInput{
		ObservationID: observation.ID.String(), Beamline: "BL-1",
		Resolution: 2.5, Completeness: 95, Signal: 5,
	}, "test")
	if err != nil {
		t.Fatalf("record diffraction: %v", err)
	}
	insight, err := runtime.Diffractions.Insight(run.ID)
	if err != nil {
		t.Fatalf("insight: %v", err)
	}
	if insight.Assessment.ID.Empty() {
		t.Fatal("stored assessment was not returned")
	}
}
