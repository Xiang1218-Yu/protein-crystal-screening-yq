package domain

import "time"

type BatchStatus string

const (
	BatchDraft     BatchStatus = "draft"
	BatchRunning   BatchStatus = "running"
	BatchObserving BatchStatus = "observing"
	BatchReview    BatchStatus = "review"
	BatchComplete  BatchStatus = "complete"
)

type ScreenBatch struct {
	ID             ID              `json:"id"`
	SampleID       ID              `json:"sample_id"`
	ConstructID    ID              `json:"construct_id"`
	ConditionSet   ConditionMatrix `json:"condition_set"`
	Status         BatchStatus     `json:"status"`
	ObservationIDs []ID            `json:"observation_ids"`
	ObservedCount  int             `json:"observed_count"`
	CandidateCount int             `json:"candidate_count"`
	StartedAt      string          `json:"started_at"`
	UpdatedAt      string          `json:"updated_at"`
	Notes          string          `json:"notes,omitempty"`
}

func NewBatch(sample ProteinSample, matrix ConditionMatrix, now time.Time) ScreenBatch {
	return ScreenBatch{
		ID:             NewID("batch"),
		SampleID:       sample.ID,
		ConstructID:    sample.ConstructID,
		ConditionSet:   matrix,
		Status:         BatchRunning,
		ObservationIDs: []ID{},
		StartedAt:      now.UTC().Format(time.RFC3339),
		UpdatedAt:      now.UTC().Format(time.RFC3339),
	}
}

func (batch *ScreenBatch) RecordObservation(observationID ID, status ObservationStatus) {
	batch.ObservationIDs = append(batch.ObservationIDs, observationID)
	if status == ObservationCandidate {
		batch.ObservedCount++
		batch.CandidateCount++
	}
	batch.Status = BatchObserving
	batch.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
}

func (batch *ScreenBatch) CloseIfReady() {
	expected := batch.ConditionSet.ValidCount()
	if batch.ObservedCount >= expected && expected > 0 {
		batch.Status = BatchReview
		batch.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	}
}

func (batch ScreenBatch) ObservationProgress() (int, int) {
	return batch.ObservedCount, batch.ConditionSet.ValidCount()
}
