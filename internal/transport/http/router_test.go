package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"protein-crystal-screening-yq/internal/service"
)

func insightPolicy() service.Policy {
	return service.Policy{
		MinimumPurity:      92,
		MaximumAggregation: 8,
		MinimumStability:   0.55,
	}
}

func newInsightRouter() *Router {
	return &Router{runtime: service.NewRuntime(insightPolicy()), mux: http.NewServeMux()}
}

func sampleInsightBody(t *testing.T, router *Router, id string) map[string]any {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/v1/sample-insight?id="+id, nil)
	rec := httptest.NewRecorder()
	router.handleSampleInsight(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("insight status %d, body %s", rec.Code, rec.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode insight: %v", err)
	}
	return payload
}

// The quality detail view reads evidence.gate_status from /v1/sample-insight.
// It must agree with the list view's status for both eligible and blocked
// samples and must never report the stale "pending" placeholder.
func testSampleInsightGateMatchesList(t *testing.T, eligible bool) {
	router := newInsightRouter()
	purity, aggregation := 96.0, 3.0
	if !eligible {
		purity, aggregation = 70.0, 20.0
	}
	sample, err := router.runtime.Samples.Create(service.SampleInput{
		ConstructID:    "construct-pxr17",
		Name:           "PXR-17",
		Buffer:         "20 mM HEPES pH 7.5",
		Purity:         purity,
		Aggregation:     aggregation,
		Concentration:  8,
		StabilityScore: 0.82,
	}, "tester")
	if err != nil {
		t.Fatalf("create sample: %v", err)
	}

	listed := router.runtime.Samples.List()
	var listStatus string
	for _, item := range listed {
		if item.ID == sample.ID {
			listStatus = string(item.Status)
		}
	}

	body := sampleInsightBody(t, router, sample.ID.String())
	evidence, ok := body["evidence"].(map[string]any)
	if !ok {
		t.Fatalf("missing evidence in insight response: %v", body)
	}
	gateStatus, ok := evidence["gate_status"].(string)
	if !ok {
		t.Fatalf("evidence.gate_status not a string: %v", evidence)
	}

	want := "eligible"
	if !eligible {
		want = "blocked"
	}
	if gateStatus != want {
		t.Fatalf("evidence.gate_status=%s want %s", gateStatus, want)
	}
	if gateStatus != listStatus {
		t.Fatalf("insight (%s) disagrees with list (%s)", gateStatus, listStatus)
	}
	if gateStatus == "pending" {
		t.Fatalf("detail view still shows pending after Create")
	}
}

func TestSampleInsightGateMatchesListEligible(t *testing.T) {
	testSampleInsightGateMatchesList(t, true)
}

func TestSampleInsightGateMatchesListBlocked(t *testing.T) {
	testSampleInsightGateMatchesList(t, false)
}
