package service

import (
	"strings"

	"protein-crystal-screening-yq/internal/domain"
	"protein-crystal-screening-yq/internal/science"
)

type ProtectantInput struct {
	ConditionID   string  `json:"condition_id"`
	Name          string  `json:"name"`
	Concentration float64 `json:"concentration"`
}

type RecommendationService struct {
	state  *State
	policy Policy
}

type ProtectantPlan struct {
	Item     domain.Cryoprotectant   `json:"item"`
	Minimum  float64                 `json:"minimum"`
	Maximum  float64                 `json:"maximum"`
	Gradient []science.GradientPoint `json:"gradient"`
	Label    string                  `json:"label"`
}

func (service *RecommendationService) List() []domain.RescreenRecommendation {
	service.state.mu.RLock()
	defer service.state.mu.RUnlock()
	items := make([]domain.RescreenRecommendation, 0, len(service.state.Recommendations))
	for _, item := range service.state.Recommendations {
		items = append(items, item)
	}
	sortRecommendations(items)
	return items
}

func (service *RecommendationService) Protectant(input ProtectantInput) (domain.Cryoprotectant, *domain.AppError) {
	conditionID := domain.ID(strings.TrimSpace(input.ConditionID))
	service.state.mu.RLock()
	condition, ok := service.state.ConditionByID[conditionID]
	service.state.mu.RUnlock()
	if !ok {
		return domain.Cryoprotectant{}, domain.Explain(domain.ErrNotFound, "条件 "+conditionID.String())
	}
	if strings.TrimSpace(input.Name) == "" {
		return domain.Cryoprotectant{}, domain.NewError(domain.InvalidInput, "protectant_name_required", "冷冻保护剂名称不能为空")
	}
	minimum, maximum := science.CompatibleWindow(condition)
	item := science.AssessCryoprotectant(input.Name, input.Concentration, science.CryoprotectionPolicy{
		MinimumConcentration: minimum,
		MaximumConcentration: maximum,
	})
	if science.ProtectantNeedsReview(item) {
		service.state.mu.Lock()
		recommendation := domain.NewRecommendation(condition.ID, item.Alternative)
		service.state.Recommendations[recommendation.ID] = recommendation
		service.state.Events = append(service.state.Events, domain.NewEvent(domain.EventReviewRequested, recommendation.ID, "冷冻保护剂兼容性需要复核", "system"))
		service.state.mu.Unlock()
	}
	return item, nil
}

func (service *RecommendationService) ProtectantPlan(input ProtectantInput) (ProtectantPlan, *domain.AppError) {
	conditionID := domain.ID(strings.TrimSpace(input.ConditionID))
	service.state.mu.RLock()
	condition, ok := service.state.ConditionByID[conditionID]
	service.state.mu.RUnlock()
	if !ok {
		return ProtectantPlan{}, domain.Explain(domain.ErrNotFound, "条件 "+conditionID.String())
	}
	minimum, maximum := science.CompatibleWindow(condition)
	item := science.AssessCryoprotectant(input.Name, input.Concentration, science.CryoprotectionPolicy{
		MinimumConcentration: minimum,
		MaximumConcentration: maximum,
	})
	compatible, review := science.CompareProtectants([]domain.Cryoprotectant{item})
	label := science.CompatibilityLabel(item)
	if len(review) > 0 {
		label = "需要替代方案"
	} else if len(compatible) > 0 {
		label = "窗口内可执行"
	}
	return ProtectantPlan{
		Item: item, Minimum: minimum, Maximum: maximum,
		Gradient: science.BuildGradient(minimum, maximum, 4),
		Label:    label,
	}, nil
}

func sortRecommendations(items []domain.RescreenRecommendation) {
	for i := 0; i < len(items); i++ {
		for j := i + 1; j < len(items); j++ {
			if items[j].ID.String() > items[i].ID.String() {
				items[i], items[j] = items[j], items[i]
			}
		}
	}
}
