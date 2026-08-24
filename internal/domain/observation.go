package domain

import "time"

type ObservationStatus string

const (
	ObservationNegative  ObservationStatus = "negative"
	ObservationRescreen  ObservationStatus = "rescreen"
	ObservationCandidate ObservationStatus = "candidate"
	ObservationReview    ObservationStatus = "review"
)

type CrystalObservation struct {
	ID            ID                `json:"id"`
	BatchID       ID                `json:"batch_id"`
	ConditionID   ID                `json:"condition_id"`
	CrystalCount  int               `json:"crystal_count"`
	SizeMicron    float64           `json:"size_micron"`
	Integrity     float64           `json:"integrity"`
	Birefringence float64           `json:"birefringence"`
	Confidence    float64           `json:"confidence"`
	Morphology    string            `json:"morphology"`
	Status        ObservationStatus `json:"status"`
	Reason        string            `json:"reason"`
	ObservedAt    string            `json:"observed_at"`
}

func (observation CrystalObservation) Validate() *AppError {
	if observation.CrystalCount < 0 {
		return NewError(InvalidInput, "crystal_count_invalid", "晶体数量不能为负数")
	}
	if observation.SizeMicron < 0 || observation.SizeMicron > 1000 {
		return NewError(InvalidInput, "crystal_size_invalid", "晶体尺寸必须在 0 到 1000 微米之间")
	}
	if observation.Integrity < 0 || observation.Integrity > 1 || observation.Birefringence < 0 || observation.Birefringence > 1 {
		return NewError(InvalidInput, "morphology_score_invalid", "形态评分必须在 0 到 1 之间")
	}
	if observation.Confidence < 0 || observation.Confidence > 1 {
		return NewError(InvalidInput, "confidence_invalid", "观察置信度必须在 0 到 1 之间")
	}
	return nil
}

func (observation *CrystalObservation) Mark(status ObservationStatus, reason string) {
	observation.Status = status
	observation.Reason = reason
	if observation.ObservedAt == "" {
		observation.ObservedAt = time.Now().UTC().Format(time.RFC3339)
	}
}

func (observation CrystalObservation) NeedsIndependentReview() bool {
	return observation.Status == ObservationReview
}

func (observation CrystalObservation) RequiresReview() bool {
	return observation.Status == ObservationRescreen
}
