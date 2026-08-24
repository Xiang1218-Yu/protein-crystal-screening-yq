package science

import (
	"fmt"

	"protein-crystal-screening-yq/internal/domain"
)

type CryoprotectionPolicy struct {
	MinimumConcentration float64
	MaximumConcentration float64
}

type GradientPoint struct {
	Concentration float64 `json:"concentration"`
	Label         string  `json:"label"`
}

func ProtectantNeedsReview(item domain.Cryoprotectant) bool {
	return item.Status == "review" && item.Alternative != ""
}

func AssessCryoprotectant(name string, concentration float64, policy CryoprotectionPolicy) domain.Cryoprotectant {
	item := domain.Cryoprotectant{
		ID:            domain.NewID("protectant"),
		Name:          name,
		Concentration: concentration,
		MinCompatible: policy.MinimumConcentration,
		MaxCompatible: policy.MaximumConcentration,
	}
	item.Assess()
	if item.Status != "compatible" {
		item.Alternative = fmt.Sprintf("建议在 %.1f%% 到 %.1f%% 窗口内设置三点梯度", policy.MinimumConcentration, policy.MaximumConcentration)
	}
	if item.Status == "review" {
		item.Alternative = ""
	}
	return item
}

func BuildGradient(minimum, maximum float64, points int) []GradientPoint {
	if points < 2 {
		points = 2
	}
	if maximum < minimum {
		minimum, maximum = maximum, minimum
	}
	step := (maximum - minimum) / float64(points-1)
	gradient := make([]GradientPoint, 0, points)
	for index := 0; index < points; index++ {
		concentration := minimum + step*float64(index)
		gradient = append(gradient, GradientPoint{
			Concentration: concentration,
			Label:         fmt.Sprintf("梯度 %d · %.1f%%", index+1, concentration),
		})
	}
	return gradient
}

func CompatibilityLabel(item domain.Cryoprotectant) string {
	switch item.Status {
	case "compatible":
		if item.Compatibility > 0.8 {
			return "窗口中心"
		}
		return "窗口边缘"
	case "review":
		return "需要替代方案"
	default:
		return "未评估"
	}
}

func CompatibleWindow(condition domain.CrystallizationCondition) (float64, float64) {
	base := 8 + condition.PrecipitantPercent/20
	spread := 8 - condition.SaltMolar
	if spread < 3 {
		spread = 3
	}
	return base, base + spread
}

func CompareProtectants(items []domain.Cryoprotectant) (compatible, review []domain.Cryoprotectant) {
	for _, item := range items {
		if item.Compatible() && item.Status == "compatible" {
			compatible = append(compatible, item)
		} else {
			review = append(review, item)
		}
	}
	return compatible, review
}
