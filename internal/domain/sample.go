package domain

import "strings"

type SampleStatus string

const (
	SamplePending  SampleStatus = "pending"
	SampleEligible SampleStatus = "eligible"
	SampleBlocked  SampleStatus = "blocked"
	SampleReview   SampleStatus = "review"
)

type ProteinSample struct {
	ID             ID           `json:"id"`
	ConstructID    ID           `json:"construct_id"`
	Name           string       `json:"name"`
	Buffer         string       `json:"buffer"`
	Purity         float64      `json:"purity"`
	Aggregation    float64      `json:"aggregation"`
	Concentration  float64      `json:"concentration"`
	StabilityScore float64      `json:"stability_score"`
	Status         SampleStatus `json:"status"`
	GateReason     string       `json:"gate_reason,omitempty"`
	CreatedAt      string       `json:"created_at"`
	UpdatedAt      string       `json:"updated_at"`
}

func (sample ProteinSample) Validate() *AppError {
	if strings.TrimSpace(sample.Name) == "" {
		return NewError(InvalidInput, "sample_name_required", "样品名称不能为空")
	}
	if sample.Purity < 0 || sample.Purity > 100 {
		return NewError(InvalidInput, "purity_out_of_range", "纯度必须在 0 到 100 之间")
	}
	if sample.Aggregation < 0 || sample.Aggregation > 100 {
		return NewError(InvalidInput, "aggregation_out_of_range", "聚集风险必须在 0 到 100 之间")
	}
	if sample.Concentration <= 0 {
		return NewError(InvalidInput, "concentration_required", "样品浓度必须大于零")
	}
	return nil
}

func (sample *ProteinSample) ApplyGate(eligible bool, reason string) {
	if eligible {
		sample.Status = SampleEligible
		sample.GateReason = "纯度、聚集风险和稳定性满足筛选入口条件"
	} else {
		sample.Status = SampleBlocked
		sample.GateReason = reason
	}
}

func (sample ProteinSample) CanStartBatch() bool {
	return sample.Status == SampleEligible
}

func (sample ProteinSample) GateStatus() SampleStatus {
	switch sample.Status {
	case SampleEligible:
		return SampleEligible
	case SampleBlocked:
		return SampleBlocked
	case SampleReview:
		return SampleReview
	default:
		return SamplePending
	}
}
