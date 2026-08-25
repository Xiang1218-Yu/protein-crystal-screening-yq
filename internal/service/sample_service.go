package service

import (
	"strings"
	"sync"
	"time"

	"protein-crystal-screening-yq/internal/domain"
	"protein-crystal-screening-yq/internal/science"
)

type Policy struct {
	MinimumPurity        float64
	MaximumAggregation   float64
	MinimumStability     float64
	MinimumCrystalSize   float64
	MinimumIntegrity     float64
	MinimumBirefringence float64
	MinimumConfidence    float64
	MinimumCrystalScore  float64
	MaximumResolution    float64
	MinimumCompleteness  float64
	MinimumSignal        float64
}

type State struct {
	mu              sync.RWMutex
	Samples         map[domain.ID]domain.ProteinSample
	Batches         map[domain.ID]domain.ScreenBatch
	Observations    map[domain.ID]domain.CrystalObservation
	Diffractions    map[domain.ID]domain.DiffractionRun
	Assessments     map[domain.ID]domain.QualityAssessment
	Recommendations map[domain.ID]domain.RescreenRecommendation
	Events          []domain.AuditEvent
	ConditionByID   map[domain.ID]domain.CrystallizationCondition
	SampleEvidence  map[domain.ID]science.SampleEvidence
}

func NewState() *State {
	return &State{
		Samples:         make(map[domain.ID]domain.ProteinSample),
		Batches:         make(map[domain.ID]domain.ScreenBatch),
		Observations:    make(map[domain.ID]domain.CrystalObservation),
		Diffractions:    make(map[domain.ID]domain.DiffractionRun),
		Assessments:     make(map[domain.ID]domain.QualityAssessment),
		Recommendations: make(map[domain.ID]domain.RescreenRecommendation),
		ConditionByID:   make(map[domain.ID]domain.CrystallizationCondition),
		SampleEvidence:  make(map[domain.ID]science.SampleEvidence),
		Events:          make([]domain.AuditEvent, 0, 64),
	}
}

type Runtime struct {
	State           *State
	Policy          Policy
	Samples         *SampleService
	Batches         *BatchService
	Observations    *ObservationService
	Diffractions    *DiffractionService
	Recommendations *RecommendationService
	Reviews         *ReviewService
	Audits          *AuditService
}

func NewRuntime(policy Policy) *Runtime {
	state := NewState()
	runtime := &Runtime{State: state, Policy: policy}
	runtime.Samples = &SampleService{state: state, policy: policy}
	runtime.Batches = &BatchService{state: state, policy: policy}
	runtime.Observations = &ObservationService{state: state, policy: policy}
	runtime.Diffractions = &DiffractionService{state: state, policy: policy}
	runtime.Recommendations = &RecommendationService{state: state, policy: policy}
	runtime.Reviews = &ReviewService{state: state}
	runtime.Audits = &AuditService{
		state:  state,
		policy: policy,
	}
	return runtime
}

type SampleInput struct {
	ConstructID    string  `json:"construct_id"`
	Name           string  `json:"name"`
	Buffer         string  `json:"buffer"`
	Purity         float64 `json:"purity"`
	Aggregation    float64 `json:"aggregation"`
	Concentration  float64 `json:"concentration"`
	StabilityScore float64 `json:"stability_score"`
}

type SampleService struct {
	state  *State
	policy Policy
}

func (service *SampleService) Create(input SampleInput, actor string) (domain.ProteinSample, *domain.AppError) {
	sample := domain.ProteinSample{
		ID:             domain.NewID("sample"),
		ConstructID:    domain.ID(strings.TrimSpace(input.ConstructID)),
		Name:           strings.TrimSpace(input.Name),
		Buffer:         strings.TrimSpace(input.Buffer),
		Purity:         input.Purity,
		Aggregation:    input.Aggregation,
		Concentration:  input.Concentration,
		StabilityScore: input.StabilityScore,
		Status:         domain.SamplePending,
		CreatedAt:      time.Now().UTC().Format(time.RFC3339),
		UpdatedAt:      time.Now().UTC().Format(time.RFC3339),
	}
	if sample.ConstructID.Empty() {
		sample.ConstructID = domain.NewID("construct")
	}
	if err := sample.Validate(); err != nil {
		return domain.ProteinSample{}, err
	}
	result := science.AssessSample(sample, science.SampleQualityPolicy{
		MinimumPurity:       service.policy.MinimumPurity,
		MaximumAggregation:  service.policy.MaximumAggregation,
		MinimumStability:    service.policy.MinimumStability,
		MinimumCrystalScore: service.policy.MinimumCrystalScore,
	})
	evidence := science.BuildEvidence(sample, science.SampleQualityPolicy{
		MinimumPurity:       service.policy.MinimumPurity,
		MaximumAggregation:  service.policy.MaximumAggregation,
		MinimumStability:    service.policy.MinimumStability,
		MinimumCrystalScore: service.policy.MinimumCrystalScore,
	})
	sample.ApplyGate(result.Eligible, science.SampleGateReason(result))
	service.state.mu.Lock()
	service.state.Samples[sample.ID] = sample
	service.state.SampleEvidence[sample.ID] = evidence
	service.state.Events = append(service.state.Events, domain.NewEvent(domain.EventSampleEvaluated, sample.ID, sample.GateReason, actor))
	service.state.mu.Unlock()
	eligibleCount := service.EligibleCount()
	service.state.mu.Lock()
	service.state.Events = append(service.state.Events, domain.NewEvent(domain.EventSampleEvaluated, sample.ID, "当前可筛选样品数："+itoa(eligibleCount), "quality-engine"))
	service.state.mu.Unlock()
	return sample, nil
}

func (service *SampleService) Evidence(id domain.ID) (science.SampleEvidence, *domain.AppError) {
	service.state.mu.RLock()
	defer service.state.mu.RUnlock()
	evidence, ok := service.state.SampleEvidence[id]
	if !ok {
		return science.SampleEvidence{}, domain.Explain(domain.ErrNotFound, "样品证据 "+id.String())
	}
	return evidence, nil
}

func (service *SampleService) Action(id domain.ID) (string, *domain.AppError) {
	sample, err := service.Find(id)
	if err != nil {
		return "", err
	}
	result := science.AssessSample(sample, science.SampleQualityPolicy{
		MinimumPurity:       service.policy.MinimumPurity,
		MaximumAggregation:  service.policy.MaximumAggregation,
		MinimumStability:    service.policy.MinimumStability,
		MinimumCrystalScore: service.policy.MinimumCrystalScore,
	})
	return science.GateAction(result), nil
}

func (service *SampleService) List() []domain.ProteinSample {
	service.state.mu.RLock()
	defer service.state.mu.RUnlock()
	items := make([]domain.ProteinSample, 0, len(service.state.Samples))
	for _, sample := range service.state.Samples {
		items = append(items, sample)
	}
	sortSamples(items)
	return items
}

func (service *SampleService) Find(id domain.ID) (domain.ProteinSample, *domain.AppError) {
	service.state.mu.RLock()
	defer service.state.mu.RUnlock()
	sample, ok := service.state.Samples[id]
	if !ok {
		return domain.ProteinSample{}, domain.Explain(domain.ErrNotFound, "样品 "+id.String())
	}
	return sample, nil
}

func (service *SampleService) EligibleCount() int {
	service.state.mu.RLock()
	defer service.state.mu.RUnlock()
	count := 0
	for _, sample := range service.state.Samples {
		if sample.Status == domain.SampleEligible {
			count++
		}
	}
	return count
}

func sortSamples(items []domain.ProteinSample) {
	for i := 0; i < len(items); i++ {
		for j := i + 1; j < len(items); j++ {
			if items[j].CreatedAt > items[i].CreatedAt {
				items[i], items[j] = items[j], items[i]
			}
		}
	}
}
