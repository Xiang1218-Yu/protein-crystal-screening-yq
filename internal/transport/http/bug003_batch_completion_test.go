package http_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"protein-crystal-screening-yq/internal/domain"
	"protein-crystal-screening-yq/internal/service"
	transport "protein-crystal-screening-yq/internal/transport/http"
)

func newBatchCompletionRuntime() *service.Runtime {
	return service.NewRuntime(service.Policy{
		MinimumPurity: 92, MaximumAggregation: 8, MinimumStability: 0.55,
		MinimumCrystalSize: 50, MinimumIntegrity: 0.7,
		MinimumBirefringence: 0.7, MinimumConfidence: 0.8,
	})
}

func createTwoConditionBatch(t *testing.T, runtime *service.Runtime) domain.ScreenBatch {
	t.Helper()
	sample, err := runtime.Samples.Create(service.SampleInput{
		Name: "batch-completion-sample", Purity: 96, Aggregation: 2,
		Concentration: 3, StabilityScore: 0.8,
	}, "test")
	if err != nil {
		t.Fatalf("create sample: %v", err)
	}
	batch, err := runtime.Batches.Create(service.BatchInput{
		SampleID: sample.ID.String(), PHValues: []float64{6, 7},
		Precipitant: "PEG", PrecipitantValues: []float64{20},
		Salt: "NaCl", SaltMolar: 0.1,
	}, "test")
	if err != nil {
		t.Fatalf("create batch: %v", err)
	}
	return batch
}

func TestBug003BatchCompletionWaitsForEveryObservation(t *testing.T) {
	runtime := newBatchCompletionRuntime()
	batch := createTwoConditionBatch(t, runtime)
	conditions := runtime.Batches.Conditions(batch.ID)
	for index, condition := range conditions {
		input := service.ObservationInput{
			BatchID: batch.ID.String(), ConditionID: condition.ID.String(),
			CrystalCount: 1, SizeMicron: 80, Integrity: 0.95,
			Birefringence: 0.95, Confidence: 0.95, Morphology: "well-formed",
		}
		if index == 0 {
			input.SizeMicron = 10
			input.Integrity = 0.2
			input.Birefringence = 0.2
		}
		if _, err := runtime.Observations.Create(input, "test"); err != nil {
			t.Fatalf("create observation %d: %v", index, err)
		}
	}

	handler := transport.NewRouter(runtime)
	request := httptest.NewRequest(http.MethodGet, "/v1/batch-insight?id="+batch.ID.String(), nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("batch insight status = %d, want 200", response.Code)
	}
	var payload struct {
		Status               string `json:"status"`
		ObservedCount        int    `json:"observed_count"`
		ExpectedObservations int    `json:"expected_observations"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("decode batch insight: %v", err)
	}
	if payload.Status != "review" {
		t.Fatalf("batch status = %q, want review", payload.Status)
	}
	if payload.ObservedCount != 2 || payload.ExpectedObservations != 2 {
		t.Fatalf("batch progress = %d/%d, want 2/2", payload.ObservedCount, payload.ExpectedObservations)
	}
}

func TestBug003BatchCompletionHandlesAllCandidates(t *testing.T) {
	runtime := newBatchCompletionRuntime()
	batch := createTwoConditionBatch(t, runtime)
	for _, condition := range runtime.Batches.Conditions(batch.ID) {
		if _, err := runtime.Observations.Create(service.ObservationInput{
			BatchID: batch.ID.String(), ConditionID: condition.ID.String(),
			CrystalCount: 2, SizeMicron: 80, Integrity: 0.95,
			Birefringence: 0.95, Confidence: 0.95, Morphology: "well-formed",
		}, "test"); err != nil {
			t.Fatalf("create candidate observation: %v", err)
		}
	}
	insight, err := runtime.Batches.Insight(batch.ID)
	if err != nil {
		t.Fatalf("read batch insight: %v", err)
	}
	if string(insight.Status) != "review" {
		t.Fatalf("batch status = %q, want review", insight.Status)
	}
}
