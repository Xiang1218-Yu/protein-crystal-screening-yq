package http_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"protein-crystal-screening-yq/internal/service"
	transport "protein-crystal-screening-yq/internal/transport/http"
)

func TestBug005DashboardQualityPolicyUsesRuntimeThresholds(t *testing.T) {
	runtime := service.NewRuntime(service.Policy{
		MinimumPurity: 98, MaximumAggregation: 8, MinimumStability: 0.8,
		MinimumCrystalSize: 20, MinimumIntegrity: 0.62,
		MinimumBirefringence: 0.25, MinimumConfidence: 0.58,
	})
	sample, err := runtime.Samples.Create(service.SampleInput{
		Name: "custom-threshold-sample", Purity: 96, Aggregation: 2,
		Concentration: 3, StabilityScore: 0.7,
	}, "test")
	if err != nil {
		t.Fatalf("create sample: %v", err)
	}
	if string(sample.Status) != "blocked" {
		t.Fatalf("sample status = %q, want blocked", sample.Status)
	}

	handler := transport.NewRouter(runtime)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/v1/dashboard", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("dashboard status = %d, want 200", response.Code)
	}
	var payload struct {
		BlockedSamples     int            `json:"blocked_samples"`
		SampleQualityBands map[string]int `json:"sample_quality_bands"`
		QualityThresholds  struct {
			MinimumPurity float64 `json:"minimum_purity"`
		} `json:"quality_thresholds"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("decode dashboard: %v", err)
	}
	if payload.BlockedSamples != 1 {
		t.Fatalf("blocked samples = %d, want 1", payload.BlockedSamples)
	}
	if payload.SampleQualityBands["高"] != 0 {
		t.Fatalf("high quality band = %d, want 0 for blocked sample", payload.SampleQualityBands["高"])
	}
	if payload.QualityThresholds.MinimumPurity != 98 {
		t.Fatalf("dashboard minimum purity = %.2f, want 98", payload.QualityThresholds.MinimumPurity)
	}
}

func TestBug005DashboardQualityPolicyDefaultRegression(t *testing.T) {
	runtime := service.NewRuntime(service.Policy{
		MinimumPurity: 92, MaximumAggregation: 8, MinimumStability: 0.55,
		MinimumCrystalSize: 20, MinimumIntegrity: 0.62,
		MinimumBirefringence: 0.25, MinimumConfidence: 0.58,
	})
	if _, err := runtime.Samples.Create(service.SampleInput{
		Name: "default-threshold-sample", Purity: 96, Aggregation: 2,
		Concentration: 3, StabilityScore: 0.8,
	}, "test"); err != nil {
		t.Fatalf("create sample: %v", err)
	}
	dashboard := runtime.Audits.Dashboard()
	if dashboard.SampleQualityBands["高"] != 1 {
		t.Fatalf("high quality band = %d, want 1", dashboard.SampleQualityBands["高"])
	}
}
