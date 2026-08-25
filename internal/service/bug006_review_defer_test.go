package service

import (
	"testing"

	"protein-crystal-screening-yq/internal/domain"
)

func TestBug006ReviewDeferApprovedRemainsApproved(t *testing.T) {
	runtime := NewRuntime(Policy{})
	recommendation := domain.NewRecommendation("observation-1", "低置信度观察需要复核")
	runtime.State.Recommendations[recommendation.ID] = recommendation
	updated, err := runtime.Reviews.Decide(ReviewInput{
		RecommendationID: recommendation.ID.String(),
		Reviewer:         "reviewer-a",
		Decision:         "approve",
	}, "test")
	if err != nil {
		t.Fatalf("approve review: %v", err)
	}
	if updated.Decision != domain.ReviewApproved {
		t.Fatalf("returned decision = %s, want approved", updated.Decision)
	}
	items := runtime.Reviews.List()
	if len(items) != 1 || items[0].Decision != domain.ReviewApproved {
		t.Fatalf("stored decision = %+v, want approved", items)
	}
}

func TestBug006ReviewDeferInvalidDecision(t *testing.T) {
	runtime := NewRuntime(Policy{})
	recommendation := domain.NewRecommendation("observation-2", "需要复核")
	runtime.State.Recommendations[recommendation.ID] = recommendation
	_, err := runtime.Reviews.Decide(ReviewInput{
		RecommendationID: recommendation.ID.String(),
		Decision:         "hold",
	}, "test")
	if err == nil || err.Code != "review_decision_invalid" {
		t.Fatalf("error = %v, want review_decision_invalid", err)
	}
}
