package science

import (
	"fmt"

	"protein-crystal-screening-yq/internal/domain"
)

type SampleQualityPolicy struct {
	MinimumPurity       float64
	MaximumAggregation  float64
	MinimumStability    float64
	MinimumCrystalScore float64
}

type SampleQualityResult struct {
	Eligible bool
	Score    float64
	Reasons  []string
}

type SampleEvidence struct {
	PurityContribution      float64 `json:"purity_contribution"`
	AggregationContribution float64 `json:"aggregation_contribution"`
	StabilityContribution   float64 `json:"stability_contribution"`
	ConfidenceBand          string  `json:"confidence_band"`
}

func AssessSample(sample domain.ProteinSample, policy SampleQualityPolicy) SampleQualityResult {
	result := SampleQualityResult{Eligible: true, Score: 1}
	if sample.Purity < policy.MinimumPurity {
		result.Eligible = false
		result.Score -= 0.35
		result.Reasons = append(result.Reasons, fmt.Sprintf("纯度 %.1f%% 低于 %.1f%%", sample.Purity, policy.MinimumPurity))
	}
	if sample.Aggregation > policy.MaximumAggregation {
		result.Eligible = false
		result.Score -= 0.35
		result.Reasons = append(result.Reasons, fmt.Sprintf("聚集风险 %.1f%% 高于 %.1f%%", sample.Aggregation, policy.MaximumAggregation))
	}
	if sample.StabilityScore < policy.MinimumStability {
		result.Eligible = false
		result.Score -= 0.2
		result.Reasons = append(result.Reasons, fmt.Sprintf("稳定性评分 %.2f 低于 %.2f", sample.StabilityScore, policy.MinimumStability))
	}
	if result.Score < 0 {
		result.Score = 0
	}
	// Composite score gate: even when every dimension clears, a low overall
	// confidence score must still block the sample. This keeps the eligibility
	// verdict aligned with the dashboard quality band, which is derived from the
	// same score.
	if policy.MinimumCrystalScore > 0 && result.Score < policy.MinimumCrystalScore {
		if result.Eligible {
			result.Eligible = false
			result.Reasons = append(result.Reasons, fmt.Sprintf("综合质量评分 %.2f 低于 %.2f", result.Score, policy.MinimumCrystalScore))
		}
	}
	if result.Eligible {
		result.Reasons = []string{"纯度、聚集风险和稳定性均通过门禁"}
	}
	return result
}

func BuildEvidence(sample domain.ProteinSample, policy SampleQualityPolicy) SampleEvidence {
	purity := clamp(sample.Purity/policy.MinimumPurity, 0, 1)
	aggregation := clamp(1-sample.Aggregation/policy.MaximumAggregation, 0, 1)
	stability := clamp(sample.StabilityScore, 0, 1)
	total := purity*0.4 + aggregation*0.35 + stability*0.25
	band := "低"
	if total >= 0.8 {
		band = "高"
	} else if total >= 0.6 {
		band = "中"
	}
	return SampleEvidence{
		PurityContribution:      purity,
		AggregationContribution: aggregation,
		StabilityContribution:   stability,
		ConfidenceBand:          band,
	}
}

// QualityBand maps an assessment result to the dashboard confidence band. A
// blocked sample is never placed in the "高" band even when its residual score
// clears the high threshold — otherwise the dashboard would count a blocked
// sample as high quality, contradicting the sample register's blocked badge.
func QualityBand(result SampleQualityResult) string {
	if !result.Eligible {
		if result.Score >= 0.6 {
			return "中"
		}
		return "低"
	}
	if result.Score >= 0.8 {
		return "高"
	}
	if result.Score >= 0.6 {
		return "中"
	}
	return "低"
}

func GateAction(result SampleQualityResult) string {
	if result.Eligible && result.Score >= 0.85 {
		return "可直接进入首轮结晶筛选"
	}
	if result.Eligible {
		return "可进入筛选，但建议先做稳定性复测"
	}
	return "先补充纯化或聚集风险证据"
}

func CompareSamples(samples []domain.ProteinSample, policy SampleQualityPolicy) []SampleQualityResult {
	results := make([]SampleQualityResult, 0, len(samples))
	for _, sample := range samples {
		results = append(results, AssessSample(sample, policy))
	}
	for index := 0; index < len(results); index++ {
		for next := index + 1; next < len(results); next++ {
			if results[next].Score > results[index].Score {
				results[index], results[next] = results[next], results[index]
			}
		}
	}
	return results
}

func SampleGateReason(result SampleQualityResult) string {
	if result.Eligible {
		return "样品质量门禁通过，可启动结晶筛选"
	}
	return "样品质量门禁未通过：" + joinReasons(result.Reasons)
}

func joinReasons(reasons []string) string {
	if len(reasons) == 0 {
		return "需要补充质量证据"
	}
	result := reasons[0]
	for _, reason := range reasons[1:] {
		result += "；" + reason
	}
	return result
}
