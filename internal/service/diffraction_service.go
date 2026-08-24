package service

import (
	"strings"

	"protein-crystal-screening-yq/internal/domain"
	"protein-crystal-screening-yq/internal/science"
)

type DiffractionInput struct {
	ObservationID string  `json:"observation_id"`
	Beamline      string  `json:"beamline"`
	Resolution    float64 `json:"resolution"`
	Completeness  float64 `json:"completeness"`
	Signal        float64 `json:"signal"`
	Redundancy    float64 `json:"redundancy"`
	Temperature   float64 `json:"temperature"`
}

type DiffractionService struct {
	state  *State
	policy Policy
}

type DiffractionInsight struct {
	Run        domain.DiffractionRun     `json:"run"`
	Assessment domain.QualityAssessment  `json:"assessment"`
	Instrument science.InstrumentSummary `json:"instrument"`
	Action     string                    `json:"action"`
}

func (service *DiffractionService) Record(input DiffractionInput, actor string) (domain.DiffractionRun, domain.QualityAssessment, *domain.AppError) {
	observationID := domain.ID(strings.TrimSpace(input.ObservationID))
	service.state.mu.RLock()
	_, ok := service.state.Observations[observationID]
	service.state.mu.RUnlock()
	if !ok {
		return domain.DiffractionRun{}, domain.QualityAssessment{}, domain.Explain(domain.ErrNotFound, "观察 "+observationID.String())
	}
	run := domain.DiffractionRun{
		ID:            domain.NewID("diffraction"),
		ObservationID: observationID,
		Beamline:      strings.TrimSpace(input.Beamline),
		Resolution:    input.Resolution,
		Completeness:  input.Completeness,
		Signal:        input.Signal,
		Redundancy:    input.Redundancy,
		Temperature:   input.Temperature,
	}
	if run.Beamline == "" {
		return domain.DiffractionRun{}, domain.QualityAssessment{}, domain.NewError(domain.InvalidInput, "beamline_required", "束线名称不能为空")
	}
	if err := run.Validate(); err != nil {
		return domain.DiffractionRun{}, domain.QualityAssessment{}, domain.Explain(err, "衍射输入校验失败")
	}
	run.Stamp()
	scored := science.ScoreDiffraction(run, science.DiffractionPolicy{
		MaximumResolution:   service.policy.MaximumResolution,
		MinimumCompleteness: service.policy.MinimumCompleteness,
		MinimumSignal:       service.policy.MinimumSignal,
	})
	run.Score = scored.Score
	run.QualityNote = scored.Note
	switch {
	case scored.ResolutionOK && scored.CompletenessOK && scored.SignalOK:
		run.Status = domain.DiffractionCandidate
	case scored.CompletenessOK || scored.SignalOK:
		run.Status = domain.DiffractionReview
	default:
		run.Status = domain.DiffractionRejected
	}
	assessment := science.BuildAssessment(run, scored)
	service.state.mu.Lock()
	service.state.Diffractions[run.ID] = run
	service.state.Assessments[assessment.ID] = assessment
	service.state.Events = append(service.state.Events, domain.NewEvent(domain.EventDiffractionScored, run.ID, assessment.NextAction, actor))
	if assessment.Status != domain.AssessmentCandidate {
		recommendation := domain.NewRecommendation(run.ID, assessment.NextAction)
		service.state.Recommendations[recommendation.ID] = recommendation
	}
	service.state.mu.Unlock()
	return run, assessment, nil
}

func (service *DiffractionService) Insight(id domain.ID) (DiffractionInsight, *domain.AppError) {
	service.state.mu.RLock()
	run, ok := service.state.Diffractions[id]
	service.state.mu.RUnlock()
	if !ok {
		return DiffractionInsight{}, domain.Explain(domain.ErrNotFound, "衍射记录 "+id.String())
	}
	assessment, err := service.FindAssessmentByDiffraction(id)
	if err != nil {
		return DiffractionInsight{}, err
	}
	assessment, err = service.FindAssessment(assessment.ID)
	if err != nil {
		return DiffractionInsight{}, err
	}
	scored := science.ScoreDiffraction(run, science.DiffractionPolicy{
		MaximumResolution:   service.policy.MaximumResolution,
		MinimumCompleteness: service.policy.MinimumCompleteness,
		MinimumSignal:       service.policy.MinimumSignal,
	})
	return DiffractionInsight{
		Run:        run,
		Assessment: assessment,
		Instrument: science.SummarizeInstrument(run, scored),
		Action:     science.QualityAction(run.Status),
	}, nil
}

func (service *DiffractionService) FindAssessmentByDiffraction(id domain.ID) (domain.QualityAssessment, *domain.AppError) {
	service.state.mu.RLock()
	defer service.state.mu.RUnlock()
	for _, assessment := range service.state.Assessments {
		if assessment.DiffractionID == id {
			return assessment, nil
		}
	}
	return domain.QualityAssessment{}, domain.Explain(domain.ErrNotFound, "衍射评估 "+id.String())
}

func (service *DiffractionService) List() []domain.DiffractionRun {
	service.state.mu.RLock()
	defer service.state.mu.RUnlock()
	items := make([]domain.DiffractionRun, 0, len(service.state.Diffractions))
	for _, item := range service.state.Diffractions {
		items = append(items, item)
	}
	sortDiffractions(items)
	return items
}

func (service *DiffractionService) Assessments() []domain.QualityAssessment {
	service.state.mu.RLock()
	defer service.state.mu.RUnlock()
	items := make([]domain.QualityAssessment, 0, len(service.state.Assessments))
	for _, item := range service.state.Assessments {
		items = append(items, item)
	}
	sortAssessments(items)
	return items
}

func (service *DiffractionService) FindAssessment(id domain.ID) (domain.QualityAssessment, *domain.AppError) {
	service.state.mu.RLock()
	defer service.state.mu.RUnlock()
	item, ok := service.state.Assessments[id]
	if !ok {
		return domain.QualityAssessment{}, domain.Explain(domain.ErrNotFound, "评估 "+id.String())
	}
	return item, nil
}

func sortDiffractions(items []domain.DiffractionRun) {
	for i := 0; i < len(items); i++ {
		for j := i + 1; j < len(items); j++ {
			if items[j].RecordedAt > items[i].RecordedAt {
				items[i], items[j] = items[j], items[i]
			}
		}
	}
}

func sortAssessments(items []domain.QualityAssessment) {
	for i := 0; i < len(items); i++ {
		for j := i + 1; j < len(items); j++ {
			if items[j].Score > items[i].Score {
				items[i], items[j] = items[j], items[i]
			}
		}
	}
}
