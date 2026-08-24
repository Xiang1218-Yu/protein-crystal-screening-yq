package service_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"protein-crystal-screening-yq/internal/domain"
	"protein-crystal-screening-yq/internal/service"
	transporthttp "protein-crystal-screening-yq/internal/transport/http"
)

func TestBug001SampleGateStateEvidenceMatchesStoredSample(t *testing.T) {
	runtime := serviceRuntime(t)
	sample, err := runtime.Samples.Create(service.SampleInput{
		Name: "blocked-gate-state", Purity: 80, Aggregation: 14,
		Concentration: 3, StabilityScore: 0.4,
	}, "test")
	if err != nil {
		t.Fatalf("create sample: %v", err)
	}
	status, _ := sampleGateDetail(t, runtime, sample.ID.String())
	if status != domain.SampleBlocked {
		t.Fatalf("detail gate status = %s, want blocked", status)
	}
}

func TestBug001SampleGateStateEligibleEvidenceRegression(t *testing.T) {
	runtime := service.NewRuntime(service.Policy{
		MinimumPurity: 92, MaximumAggregation: 8, MinimumStability: 0.55,
	})
	sample, err := runtime.Samples.Create(service.SampleInput{
		Name: "eligible-gate-state", Purity: 96, Aggregation: 2,
		Concentration: 3, StabilityScore: 0.8,
	}, "test")
	if err != nil {
		t.Fatalf("create sample: %v", err)
	}
	_, band := sampleGateDetail(t, runtime, sample.ID.String())
	if band != "高" {
		t.Fatalf("confidence band = %s, want high", band)
	}
}

func serviceRuntime(t *testing.T) *service.Runtime {
	t.Helper()
	return service.NewRuntime(service.Policy{
		MinimumPurity: 92, MaximumAggregation: 8, MinimumStability: 0.55,
	})
}

func sampleGateDetail(t *testing.T, runtime *service.Runtime, id string) (domain.SampleStatus, string) {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, "/v1/sample-insight?id="+id, nil)
	response := httptest.NewRecorder()
	transporthttp.NewRouter(runtime).ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("sample insight status = %d, want 200", response.Code)
	}
	var payload struct {
		Evidence struct {
			GateStatus domain.SampleStatus `json:"gate_status"`
			Confidence string              `json:"confidence_band"`
		} `json:"evidence"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("decode sample insight: %v", err)
	}
	return payload.Evidence.GateStatus, payload.Evidence.Confidence
}
