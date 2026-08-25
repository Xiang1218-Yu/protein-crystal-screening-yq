package service

import (
	"strings"
	"time"

	"protein-crystal-screening-yq/internal/domain"
	"protein-crystal-screening-yq/internal/science"
)

type BatchInput struct {
	SampleID          string    `json:"sample_id"`
	BaseLabel         string    `json:"base_label"`
	PHValues          []float64 `json:"ph_values"`
	Precipitant       string    `json:"precipitant"`
	PrecipitantValues []float64 `json:"precipitant_values"`
	Salt              string    `json:"salt"`
	SaltMolar         float64   `json:"salt_molar"`
	Additive          string    `json:"additive"`
	Temperature       float64   `json:"temperature"`
	Notes             string    `json:"notes"`
}

type BatchService struct {
	state  *State
	policy Policy
}

type BatchInsight struct {
	BatchID              domain.ID                         `json:"batch_id"`
	Status               domain.BatchStatus                `json:"status"`
	ObservedCount        int                               `json:"observed_count"`
	ExpectedObservations int                               `json:"expected_observations"`
	Stats                science.MatrixStats               `json:"stats"`
	Coverage             float64                           `json:"coverage"`
	Nearest              []domain.CrystallizationCondition `json:"nearest"`
	Summaries            []string                          `json:"summaries"`
}

func (service *BatchService) Create(input BatchInput, actor string) (domain.ScreenBatch, *domain.AppError) {
	sampleID := domain.ID(strings.TrimSpace(input.SampleID))
	service.state.mu.RLock()
	sample, ok := service.state.Samples[sampleID]
	version := nextConditionVersion(service.state, sample.ConstructID)
	service.state.mu.RUnlock()
	if !ok {
		return domain.ScreenBatch{}, domain.Explain(domain.ErrNotFound, "样品 "+sampleID.String())
	}
	if !sample.CanStartBatch() {
		return domain.ScreenBatch{}, domain.Explain(domain.ErrBatchBlocked, sample.GateReason)
	}
	if len(input.PHValues) == 0 || len(input.PrecipitantValues) == 0 {
		return domain.ScreenBatch{}, domain.NewError(domain.InvalidInput, "matrix_empty", "pH 和沉淀剂梯度至少各提供一个值")
	}
	phValues := science.NormalizeGradient(input.PHValues, 2, 12)
	precipitantValues := science.NormalizeGradient(input.PrecipitantValues, 0, 100)
	matrix := science.ExpandConditionMatrix(science.MatrixRequest{
		ConstructID:       sample.ConstructID,
		BaseLabel:         input.BaseLabel,
		PHValues:          phValues,
		Precipitant:       input.Precipitant,
		PrecipitantValues: precipitantValues,
		Salt:              input.Salt,
		SaltMolar:         input.SaltMolar,
		Additive:          input.Additive,
		Temperature:       input.Temperature,
	}, version)
	if matrix.ValidCount() == 0 {
		return domain.ScreenBatch{}, domain.NewError(domain.InvalidInput, "matrix_invalid", "条件矩阵没有可执行条件")
	}
	batch := domain.NewBatch(sample, matrix, time.Now())
	batch.Notes = strings.TrimSpace(input.Notes)
	service.state.mu.Lock()
	service.state.Batches[batch.ID] = batch
	for _, condition := range matrix.Conditions {
		service.state.ConditionByID[condition.ID] = condition
	}
	service.state.Events = append(service.state.Events, domain.NewEvent(domain.EventBatchStarted, batch.ID, "条件矩阵版本 "+itoa(int(version))+" 已启动", actor))
	service.state.mu.Unlock()
	return batch, nil
}

func (service *BatchService) Insight(id domain.ID) (BatchInsight, *domain.AppError) {
	batch, err := service.Find(id)
	if err != nil {
		return BatchInsight{}, err
	}
	nearest := []domain.CrystallizationCondition{}
	summaries := make([]string, 0, len(batch.ConditionSet.Conditions))
	for _, condition := range batch.ConditionSet.Conditions {
		summaries = append(summaries, condition.Summary())
	}
	if len(batch.ConditionSet.Conditions) > 0 {
		nearest = science.NearestConditions(batch.ConditionSet.Conditions[0], batch.ConditionSet, 3)
	}
	observed, expected := batch.ObservationProgress()
	return BatchInsight{
		BatchID:              batch.ID,
		Status:               batch.Status,
		ObservedCount:        observed,
		ExpectedObservations: expected,
		Stats:                science.SummarizeMatrix(batch.ConditionSet),
		Coverage:             science.MatrixCoverage(batch.ConditionSet),
		Nearest:              nearest,
		Summaries:            summaries,
	}, nil
}

func (service *BatchService) List() []domain.ScreenBatch {
	service.state.mu.RLock()
	defer service.state.mu.RUnlock()
	items := make([]domain.ScreenBatch, 0, len(service.state.Batches))
	for _, batch := range service.state.Batches {
		items = append(items, batch)
	}
	sortBatches(items)
	return items
}

func (service *BatchService) Find(id domain.ID) (domain.ScreenBatch, *domain.AppError) {
	service.state.mu.RLock()
	defer service.state.mu.RUnlock()
	batch, ok := service.state.Batches[id]
	if !ok {
		return domain.ScreenBatch{}, domain.Explain(domain.ErrNotFound, "批次 "+id.String())
	}
	return batch, nil
}

func (service *BatchService) Conditions(id domain.ID) []domain.CrystallizationCondition {
	service.state.mu.RLock()
	defer service.state.mu.RUnlock()
	batch, ok := service.state.Batches[id]
	if !ok {
		return nil
	}
	return append([]domain.CrystallizationCondition(nil), batch.ConditionSet.Conditions...)
}

func nextConditionVersion(state *State, constructID domain.ID) domain.Version {
	var version domain.Version
	for _, batch := range state.Batches {
		if batch.ConstructID == constructID && batch.ConditionSet.Version > version {
			version = batch.ConditionSet.Version
		}
	}
	return version.Next()
}

func sortBatches(items []domain.ScreenBatch) {
	for i := 0; i < len(items); i++ {
		for j := i + 1; j < len(items); j++ {
			if items[j].StartedAt > items[i].StartedAt {
				items[i], items[j] = items[j], items[i]
			}
		}
	}
}

func itoa(value int) string {
	if value == 0 {
		return "0"
	}
	result := ""
	for value > 0 {
		result = string(rune('0'+value%10)) + result
		value /= 10
	}
	return result
}
