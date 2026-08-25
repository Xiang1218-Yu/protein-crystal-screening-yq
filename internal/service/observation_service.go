package service

import (
	"strings"
	"time"

	"protein-crystal-screening-yq/internal/domain"
	"protein-crystal-screening-yq/internal/science"
)

type ObservationInput struct {
	BatchID       string  `json:"batch_id"`
	ConditionID   string  `json:"condition_id"`
	CrystalCount  int     `json:"crystal_count"`
	SizeMicron    float64 `json:"size_micron"`
	Integrity     float64 `json:"integrity"`
	Birefringence float64 `json:"birefringence"`
	Confidence    float64 `json:"confidence"`
	Morphology    string  `json:"morphology"`
}

type ObservationService struct {
	state  *State
	policy Policy
}

type ObservationInsight struct {
	Observation domain.CrystalObservation  `json:"observation"`
	Evidence    science.MorphologyEvidence `json:"evidence"`
	Action      string                     `json:"action"`
}

func (service *ObservationService) Create(input ObservationInput, actor string) (domain.CrystalObservation, *domain.AppError) {
	batchID := domain.ID(strings.TrimSpace(input.BatchID))
	conditionID := domain.ID(strings.TrimSpace(input.ConditionID))
	service.state.mu.RLock()
	batch, batchOK := service.state.Batches[batchID]
	condition, conditionOK := service.state.ConditionByID[conditionID]
	service.state.mu.RUnlock()
	if !batchOK {
		return domain.CrystalObservation{}, domain.Explain(domain.ErrNotFound, "批次 "+batchID.String())
	}
	if !conditionOK || condition.ConstructID != batch.ConstructID {
		return domain.CrystalObservation{}, domain.Explain(domain.ErrNotFound, "批次中的条件 "+conditionID.String())
	}
	observation := domain.CrystalObservation{
		ID:            domain.NewID("observation"),
		BatchID:       batchID,
		ConditionID:   conditionID,
		CrystalCount:  input.CrystalCount,
		SizeMicron:    input.SizeMicron,
		Integrity:     input.Integrity,
		Birefringence: input.Birefringence,
		Confidence:    input.Confidence,
		Morphology:    strings.TrimSpace(input.Morphology),
		ObservedAt:    time.Now().UTC().Format(time.RFC3339),
	}
	if err := observation.Validate(); err != nil {
		return domain.CrystalObservation{}, err
	}
	result := science.AssessMorphology(observation, science.MorphologyPolicy{
		MinimumSize:          service.policy.MinimumCrystalSize,
		MinimumIntegrity:     service.policy.MinimumIntegrity,
		MinimumBirefringence: service.policy.MinimumBirefringence,
		MinimumConfidence:    service.policy.MinimumConfidence,
	})
	observation.Mark(result.Status, result.Reason)
	service.state.mu.Lock()
	service.state.Observations[observation.ID] = observation
	updated := service.state.Batches[batchID]
	updated.RecordObservation(observation.ID, result.Status)
	updated.CloseIfReady()
	service.state.Batches[batchID] = updated
	observed, expected := updated.ObservationProgress()
	service.state.Events = append(service.state.Events, domain.NewEvent(
		domain.EventObservationAdded,
		observation.ID,
		result.Reason+"；批次进度 "+itoa(observed)+"/"+itoa(expected),
		actor,
	))
	if observation.NeedsIndependentReview() {
		recommendation := domain.NewRecommendation(observation.ID, result.Reason)
		service.state.Recommendations[recommendation.ID] = recommendation
		service.state.Events = append(service.state.Events, domain.NewEvent(domain.EventReviewRequested, recommendation.ID, "低置信度观察已请求独立复核", actor))
	}
	service.state.mu.Unlock()
	return observation, nil
}

func (service *ObservationService) Insight(id domain.ID) (ObservationInsight, *domain.AppError) {
	observation, err := service.Find(id)
	if err != nil {
		return ObservationInsight{}, err
	}
	return ObservationInsight{
		Observation: observation,
		Evidence:    science.EvidenceForObservation(observation),
		Action:      science.ObservationAction(observation.Status),
	}, nil
}

func (service *ObservationService) List() []domain.CrystalObservation {
	service.state.mu.RLock()
	defer service.state.mu.RUnlock()
	items := make([]domain.CrystalObservation, 0, len(service.state.Observations))
	for _, item := range service.state.Observations {
		items = append(items, item)
	}
	sortObservations(items)
	return items
}

func (service *ObservationService) Find(id domain.ID) (domain.CrystalObservation, *domain.AppError) {
	service.state.mu.RLock()
	defer service.state.mu.RUnlock()
	item, ok := service.state.Observations[id]
	if !ok {
		return domain.CrystalObservation{}, domain.Explain(domain.ErrNotFound, "观察 "+id.String())
	}
	return item, nil
}

func sortObservations(items []domain.CrystalObservation) {
	for i := 0; i < len(items); i++ {
		for j := i + 1; j < len(items); j++ {
			if items[j].ObservedAt > items[i].ObservedAt {
				items[i], items[j] = items[j], items[i]
			}
		}
	}
}
