package service

import (
	"testing"

	"protein-crystal-screening-yq/internal/domain"
)

func TestBug009ProtectantReviewKeepsAlternative(t *testing.T) {
	runtime := NewRuntime(Policy{})
	condition := domain.CrystallizationCondition{
		ID: "condition-1", ConstructID: "construct-1",
		PH: 7, Precipitant: "PEG", PrecipitantPercent: 20,
		Salt: "NaCl", SaltMolar: 0.1,
	}
	runtime.State.ConditionByID[condition.ID] = condition
	item, err := runtime.Recommendations.Protectant(ProtectantInput{
		ConditionID: condition.ID.String(), Name: "glycerol", Concentration: 25,
	})
	if err != nil {
		t.Fatalf("assess protectant: %v", err)
	}
	if item.Status != "review" {
		t.Fatalf("status = %s, want review", item.Status)
	}
	if item.Alternative == "" {
		t.Fatal("incompatible protectant lost its alternative plan")
	}
	if got := len(runtime.Recommendations.List()); got != 1 {
		t.Fatalf("recommendation count = %d, want 1", got)
	}
}

func TestBug009ProtectantReviewCompatibleRegression(t *testing.T) {
	runtime := NewRuntime(Policy{})
	condition := domain.CrystallizationCondition{
		ID: "condition-2", ConstructID: "construct-1",
		PH: 7, Precipitant: "PEG", PrecipitantPercent: 20,
		Salt: "NaCl", SaltMolar: 0.1,
	}
	runtime.State.ConditionByID[condition.ID] = condition
	item, err := runtime.Recommendations.Protectant(ProtectantInput{
		ConditionID: condition.ID.String(), Name: "glycerol", Concentration: 12,
	})
	if err != nil {
		t.Fatalf("assess protectant: %v", err)
	}
	if item.Status != "compatible" || len(runtime.Recommendations.List()) != 0 {
		t.Fatalf("compatible result = %+v, recommendations = %d", item, len(runtime.Recommendations.List()))
	}
}
