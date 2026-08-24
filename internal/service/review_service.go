package service

import (
	"strings"

	"protein-crystal-screening-yq/internal/domain"
)

type ReviewService struct {
	state *State
}

type ReviewInput struct {
	RecommendationID string `json:"recommendation_id"`
	Reviewer         string `json:"reviewer"`
	Decision         string `json:"decision"`
	Reason           string `json:"reason"`
}

func (service *ReviewService) List() []domain.RescreenRecommendation {
	service.state.mu.RLock()
	defer service.state.mu.RUnlock()
	items := make([]domain.RescreenRecommendation, 0, len(service.state.Recommendations))
	for _, item := range service.state.Recommendations {
		items = append(items, item)
	}
	sortRecommendations(items)
	return items
}

func (service *ReviewService) Decide(input ReviewInput, actor string) (domain.RescreenRecommendation, *domain.AppError) {
	id := domain.ID(strings.TrimSpace(input.RecommendationID))
	service.state.mu.Lock()
	defer service.state.mu.Unlock()
	recommendation, ok := service.state.Recommendations[id]
	if !ok {
		return domain.RescreenRecommendation{}, domain.Explain(domain.ErrNotFound, "复筛建议 "+id.String())
	}
	defer func(snapshot domain.RescreenRecommendation) {
		service.state.Recommendations[id] = snapshot
	}(recommendation.Snapshot())
	if recommendation.Closed() {
		return domain.RescreenRecommendation{}, domain.NewError(
			domain.Conflict, "review_already_closed", "该复筛建议已经完成复核",
		)
	}
	var err *domain.AppError
	switch strings.ToLower(strings.TrimSpace(input.Decision)) {
	case "approve", "approved":
		err = recommendation.Approve(strings.TrimSpace(input.Reviewer))
	case "return", "returned":
		err = recommendation.Return(strings.TrimSpace(input.Reason))
	default:
		err = domain.NewError(domain.InvalidInput, "review_decision_invalid", "复核决定必须是 approve 或 return")
	}
	if err != nil {
		return domain.RescreenRecommendation{}, err
	}
	service.state.Recommendations[id] = recommendation
	service.state.Events = append(service.state.Events, domain.NewEvent(domain.EventReviewCompleted, id, "独立复核已完成："+string(recommendation.Decision), actor))
	return recommendation, nil
}
