package http_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"protein-crystal-screening-yq/internal/service"
	transport "protein-crystal-screening-yq/internal/transport/http"
)

func TestBug003ErrorStatusMissingObservationKeepsNotFound(t *testing.T) {
	// POST /v1/diffraction must preserve the missing-observation status.
	handler := transport.NewRouter(service.NewRuntime(service.Policy{
		MaximumResolution: 2.8, MinimumCompleteness: 90, MinimumSignal: 2,
	}))
	request := httptest.NewRequest(http.MethodPost, "/v1/diffraction", bytes.NewBufferString(`{
		"observation_id":"missing-observation","beamline":"BL-1",
		"resolution":2.5,"completeness":95,"signal":5
	}`))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404; body=%s", response.Code, response.Body.String())
	}
}

func TestBug003ErrorStatusHealthEndpoint(t *testing.T) {
	handler := transport.NewRouter(service.NewRuntime(service.Policy{}))
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("health status = %d, want 200", response.Code)
	}
}
