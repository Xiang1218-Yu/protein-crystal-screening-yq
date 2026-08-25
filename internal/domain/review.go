package domain

import "time"

type ReviewDecision string

const (
	ReviewPending  ReviewDecision = "pending"
	ReviewApproved ReviewDecision = "approved"
	ReviewReturned ReviewDecision = "returned"
)

type RescreenRecommendation struct {
	ID               ID             `json:"id"`
	SourceID         ID             `json:"source_id"`
	Reason           string         `json:"reason"`
	PHShift          float64        `json:"ph_shift"`
	PrecipitantShift float64        `json:"precipitant_shift"`
	TemperatureShift float64        `json:"temperature_shift"`
	ProtectantPlan   string         `json:"protectant_plan"`
	Decision         ReviewDecision `json:"decision"`
	Reviewer         string         `json:"reviewer,omitempty"`
	ReviewedAt       string         `json:"reviewed_at,omitempty"`
}

func (recommendation RescreenRecommendation) Snapshot() RescreenRecommendation {
	return recommendation
}

func (recommendation RescreenRecommendation) Closed() bool {
	return recommendation.Decision != ReviewPending
}

func NewRecommendation(source ID, reason string) RescreenRecommendation {
	return RescreenRecommendation{
		ID: NewID("recommendation"), SourceID: source, Reason: reason, Decision: ReviewPending,
		ProtectantPlan: "先做 10%、15%、20% 保护剂梯度并记录晶体外观",
	}
}

func (recommendation *RescreenRecommendation) Approve(reviewer string) *AppError {
	if recommendation.Decision != ReviewPending {
		return NewError(Conflict, "review_already_closed", "该复筛建议已经完成复核")
	}
	if reviewer == "" {
		return NewError(InvalidInput, "reviewer_required", "独立复核人不能为空")
	}
	recommendation.Decision = ReviewApproved
	recommendation.Reviewer = reviewer
	recommendation.ReviewedAt = time.Now().UTC().Format(time.RFC3339)
	return nil
}

func (recommendation *RescreenRecommendation) Return(reason string) *AppError {
	if recommendation.Decision != ReviewPending {
		return NewError(Conflict, "review_already_closed", "该复筛建议已经完成复核")
	}
	recommendation.Decision = ReviewReturned
	recommendation.Reason = reason
	recommendation.ReviewedAt = time.Now().UTC().Format(time.RFC3339)
	return nil
}
