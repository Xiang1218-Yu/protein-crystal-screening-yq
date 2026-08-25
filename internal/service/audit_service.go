package service

import (
	"sort"

	"protein-crystal-screening-yq/internal/domain"
	"protein-crystal-screening-yq/internal/science"
)

type AuditService struct {
	state  *State
	policy Policy
}

type QualityThresholds struct {
	MinimumPurity       float64 `json:"minimum_purity"`
	MaximumAggregation  float64 `json:"maximum_aggregation"`
	MinimumStability    float64 `json:"minimum_stability"`
	MinimumCrystalScore float64 `json:"minimum_crystal_score"`
}

type Dashboard struct {
	SampleTotal           int                 `json:"sample_total"`
	EligibleSamples       int                 `json:"eligible_samples"`
	BlockedSamples        int                 `json:"blocked_samples"`
	BatchTotal            int                 `json:"batch_total"`
	ObservationTotal      int                 `json:"observation_total"`
	CandidateObservations int                 `json:"candidate_observations"`
	ReviewTotal           int                 `json:"review_total"`
	DiffractionTotal      int                 `json:"diffraction_total"`
	CandidateAssessments  int                 `json:"candidate_assessments"`
	ReviewSignals         int                 `json:"review_signals"`
	SampleQualityBands    map[string]int      `json:"sample_quality_bands"`
	QualityThresholds     QualityThresholds   `json:"quality_thresholds"`
	RecentEvents          []domain.AuditEvent `json:"recent_events"`
}

func (service *AuditService) Events(limit int) []domain.AuditEvent {
	service.state.mu.RLock()
	defer service.state.mu.RUnlock()
	events := append([]domain.AuditEvent(nil), service.state.Events...)
	sort.Slice(events, func(i, j int) bool {
		return events[i].CreatedAt > events[j].CreatedAt
	})
	if limit < 1 || limit > len(events) {
		limit = len(events)
	}
	return events[:limit]
}

func (service *AuditService) Dashboard() Dashboard {
	service.state.mu.RLock()
	defer service.state.mu.RUnlock()
	dashboard := Dashboard{
		SampleTotal:      len(service.state.Samples),
		BatchTotal:       len(service.state.Batches),
		ObservationTotal: len(service.state.Observations),
		DiffractionTotal: len(service.state.Diffractions),
		RecentEvents:     append([]domain.AuditEvent(nil), service.state.Events...),
		QualityThresholds: QualityThresholds{
			MinimumPurity:       service.policy.MinimumPurity,
			MaximumAggregation:  service.policy.MaximumAggregation,
			MinimumStability:    service.policy.MinimumStability,
			MinimumCrystalScore: service.policy.MinimumCrystalScore,
		},
		SampleQualityBands: map[string]int{"高": 0, "中": 0, "低": 0},
	}
	samples := make([]domain.ProteinSample, 0, len(service.state.Samples))
	for _, sample := range service.state.Samples {
		samples = append(samples, sample)
	}
	results := science.CompareSamples(samples, science.SampleQualityPolicy{
		MinimumPurity:       service.policy.MinimumPurity,
		MaximumAggregation:  service.policy.MaximumAggregation,
		MinimumStability:    service.policy.MinimumStability,
		MinimumCrystalScore: service.policy.MinimumCrystalScore,
	})
	for _, result := range results {
		dashboard.SampleQualityBands[science.QualityBand(result)]++
	}
	for _, event := range service.state.Events {
		if event.IsReviewSignal() {
			dashboard.ReviewSignals++
		}
	}
	for _, sample := range service.state.Samples {
		if sample.Status == domain.SampleEligible {
			dashboard.EligibleSamples++
		}
		if sample.Status == domain.SampleBlocked {
			dashboard.BlockedSamples++
		}
	}
	for _, observation := range service.state.Observations {
		if observation.Status == domain.ObservationCandidate {
			dashboard.CandidateObservations++
		}
		if observation.Status == domain.ObservationReview {
			dashboard.ReviewTotal++
		}
	}
	for _, assessment := range service.state.Assessments {
		if assessment.Candidate() {
			dashboard.CandidateAssessments++
		}
	}
	sort.Slice(dashboard.RecentEvents, func(i, j int) bool {
		return dashboard.RecentEvents[i].CreatedAt > dashboard.RecentEvents[j].CreatedAt
	})
	if len(dashboard.RecentEvents) > 8 {
		dashboard.RecentEvents = dashboard.RecentEvents[:8]
	}
	return dashboard
}
