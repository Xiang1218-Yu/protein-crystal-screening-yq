package http

import (
	"net/http"

	"protein-crystal-screening-yq/internal/domain"
	"protein-crystal-screening-yq/internal/service"
)

type Router struct {
	runtime *service.Runtime
	mux     *http.ServeMux
}

func NewRouter(runtime *service.Runtime) http.Handler {
	router := &Router{runtime: runtime, mux: http.NewServeMux()}
	router.register()
	return withCORS(router.mux)
}

func (router *Router) register() {
	router.mux.HandleFunc("/healthz", router.handleHealth)
	router.mux.HandleFunc("/v1/samples", router.handleSamples)
	router.mux.HandleFunc("/v1/batches", router.handleBatches)
	router.mux.HandleFunc("/v1/observations", router.handleObservations)
	router.mux.HandleFunc("/v1/diffraction", router.handleDiffraction)
	router.mux.HandleFunc("/v1/diffractions", router.handleDiffractions)
	router.mux.HandleFunc("/v1/assessments", router.handleAssessments)
	router.mux.HandleFunc("/v1/protectants", router.handleProtectants)
	router.mux.HandleFunc("/v1/recommendations", router.handleRecommendations)
	router.mux.HandleFunc("/v1/reviews", router.handleReviews)
	router.mux.HandleFunc("/v1/events", router.handleEvents)
	router.mux.HandleFunc("/v1/dashboard", router.handleDashboard)
	router.mux.HandleFunc("/v1/sample-insight", router.handleSampleInsight)
	router.mux.HandleFunc("/v1/batch-insight", router.handleBatchInsight)
	router.mux.HandleFunc("/v1/observation-insight", router.handleObservationInsight)
	router.mux.HandleFunc("/v1/diffraction-insight", router.handleDiffractionInsight)
	router.mux.HandleFunc("/v1/protectant-plan", router.handleProtectantPlan)
}

func (router *Router) handleHealth(writer http.ResponseWriter, request *http.Request) {
	if !methodAllowed(writer, request, http.MethodGet) {
		return
	}
	writeJSON(writer, http.StatusOK, map[string]string{"status": "ok", "service": "protein-crystal-screening-yq"})
}

func (router *Router) handleSamples(writer http.ResponseWriter, request *http.Request) {
	switch request.Method {
	case http.MethodGet:
		writeJSON(writer, http.StatusOK, map[string]any{"items": router.runtime.Samples.List()})
	case http.MethodPost:
		var input service.SampleInput
		if err := decodeJSON(request, &input); err != nil {
			writeError(writer, err)
			return
		}
		sample, err := router.runtime.Samples.Create(input, "web-researcher")
		if err != nil {
			writeError(writer, err)
			return
		}
		writeJSON(writer, http.StatusCreated, map[string]any{"item": sample})
	default:
		methodAllowed(writer, request, http.MethodGet, http.MethodPost)
	}
}

func (router *Router) handleBatches(writer http.ResponseWriter, request *http.Request) {
	switch request.Method {
	case http.MethodGet:
		items := router.runtime.Batches.List()
		response := make([]map[string]any, 0, len(items))
		for _, item := range items {
			response = append(response, map[string]any{
				"id":                item.ID,
				"sample_id":         item.SampleID,
				"construct_id":      item.ConstructID,
				"condition_version": item.ConditionVersion(),
				"status":            item.Status,
				"observation_ids":   item.ObservationIDs,
			})
		}
		writeJSON(writer, http.StatusOK, map[string]any{"items": response})
	case http.MethodPost:
		var input service.BatchInput
		if err := decodeJSON(request, &input); err != nil {
			writeError(writer, err)
			return
		}
		batch, err := router.runtime.Batches.Create(input, "web-crystallographer")
		if err != nil {
			writeError(writer, err)
			return
		}
		writeJSON(writer, http.StatusCreated, map[string]any{"item": batch})
	default:
		methodAllowed(writer, request, http.MethodGet, http.MethodPost)
	}
}

func (router *Router) handleObservations(writer http.ResponseWriter, request *http.Request) {
	switch request.Method {
	case http.MethodGet:
		writeJSON(writer, http.StatusOK, map[string]any{"items": router.runtime.Observations.List()})
	case http.MethodPost:
		var input service.ObservationInput
		if err := decodeJSON(request, &input); err != nil {
			writeError(writer, err)
			return
		}
		observation, err := router.runtime.Observations.Create(input, "web-observer")
		if err != nil {
			writeError(writer, err)
			return
		}
		writeJSON(writer, http.StatusCreated, map[string]any{"item": observation})
	default:
		methodAllowed(writer, request, http.MethodGet, http.MethodPost)
	}
}

func (router *Router) handleDiffraction(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		methodAllowed(writer, request, http.MethodPost)
		return
	}
	var input service.DiffractionInput
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, err)
		return
	}
	run, assessment, err := router.runtime.Diffractions.Record(input, "web-beamline-operator")
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, map[string]any{"item": run, "assessment": assessment})
}

func (router *Router) handleDiffractions(writer http.ResponseWriter, request *http.Request) {
	if !methodAllowed(writer, request, http.MethodGet) {
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"items": router.runtime.Diffractions.List()})
}

func (router *Router) handleAssessments(writer http.ResponseWriter, request *http.Request) {
	if !methodAllowed(writer, request, http.MethodGet) {
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"items": router.runtime.Diffractions.Assessments()})
}

func (router *Router) handleProtectants(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		methodAllowed(writer, request, http.MethodPost)
		return
	}
	var input service.ProtectantInput
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, err)
		return
	}
	item, err := router.runtime.Recommendations.Protectant(input)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, map[string]any{"item": item})
}

func (router *Router) handleRecommendations(writer http.ResponseWriter, request *http.Request) {
	if !methodAllowed(writer, request, http.MethodGet) {
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"items": router.runtime.Recommendations.List()})
}

func (router *Router) handleReviews(writer http.ResponseWriter, request *http.Request) {
	switch request.Method {
	case http.MethodGet:
		writeJSON(writer, http.StatusOK, map[string]any{"items": router.runtime.Reviews.List()})
	case http.MethodPost:
		var input service.ReviewInput
		if err := decodeJSON(request, &input); err != nil {
			writeError(writer, err)
			return
		}
		item, err := router.runtime.Reviews.Decide(input, "web-reviewer")
		if err != nil {
			writeError(writer, err)
			return
		}
		writeJSON(writer, http.StatusOK, map[string]any{"item": item})
	default:
		methodAllowed(writer, request, http.MethodGet, http.MethodPost)
	}
}

func (router *Router) handleEvents(writer http.ResponseWriter, request *http.Request) {
	if !methodAllowed(writer, request, http.MethodGet) {
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"items": router.runtime.Audits.Events(30)})
}

func (router *Router) handleDashboard(writer http.ResponseWriter, request *http.Request) {
	if !methodAllowed(writer, request, http.MethodGet) {
		return
	}
	writeJSON(writer, http.StatusOK, router.runtime.Audits.Dashboard())
}

func (router *Router) handleSampleInsight(writer http.ResponseWriter, request *http.Request) {
	if !methodAllowed(writer, request, http.MethodGet) {
		return
	}
	id := domain.ID(request.URL.Query().Get("id"))
	evidence, err := router.runtime.Samples.Evidence(id)
	if err != nil {
		writeError(writer, err)
		return
	}
	action, err := router.runtime.Samples.Action(id)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"evidence": evidence, "action": action})
}

func (router *Router) handleBatchInsight(writer http.ResponseWriter, request *http.Request) {
	if !methodAllowed(writer, request, http.MethodGet) {
		return
	}
	insight, err := router.runtime.Batches.Insight(domain.ID(request.URL.Query().Get("id")))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, insight)
}

func (router *Router) handleObservationInsight(writer http.ResponseWriter, request *http.Request) {
	if !methodAllowed(writer, request, http.MethodGet) {
		return
	}
	insight, err := router.runtime.Observations.Insight(domain.ID(request.URL.Query().Get("id")))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, insight)
}

func (router *Router) handleDiffractionInsight(writer http.ResponseWriter, request *http.Request) {
	if !methodAllowed(writer, request, http.MethodGet) {
		return
	}
	insight, err := router.runtime.Diffractions.Insight(domain.ID(request.URL.Query().Get("id")))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, insight)
}

func (router *Router) handleProtectantPlan(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		methodAllowed(writer, request, http.MethodPost)
		return
	}
	var input service.ProtectantInput
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, err)
		return
	}
	plan, err := router.runtime.Recommendations.ProtectantPlan(input)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, plan)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Access-Control-Allow-Origin", "*")
		writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if request.Method == http.MethodOptions {
			writer.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(writer, request)
	})
}
