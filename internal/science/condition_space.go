package science

import (
	"sort"

	"protein-crystal-screening-yq/internal/domain"
)

type MatrixRequest struct {
	ConstructID       domain.ID
	BaseLabel         string
	PHValues          []float64
	Precipitant       string
	PrecipitantValues []float64
	Salt              string
	SaltMolar         float64
	Additive          string
	Temperature       float64
}

type MatrixStats struct {
	ConditionCount     int      `json:"condition_count"`
	PHMinimum          float64  `json:"ph_minimum"`
	PHMaximum          float64  `json:"ph_maximum"`
	PrecipitantMinimum float64  `json:"precipitant_minimum"`
	PrecipitantMaximum float64  `json:"precipitant_maximum"`
	Temperature        float64  `json:"temperature"`
	Labels             []string `json:"labels"`
}

func ExpandConditionMatrix(request MatrixRequest, version domain.Version) domain.ConditionMatrix {
	conditions := make([]domain.CrystallizationCondition, 0, len(request.PHValues)*len(request.PrecipitantValues))
	for _, ph := range request.PHValues {
		for _, percent := range request.PrecipitantValues {
			label := request.BaseLabel
			if label == "" {
				label = "矩阵条件"
			}
			conditions = append(conditions, domain.CrystallizationCondition{
				ID:                 domain.NewID("condition"),
				ConstructID:        request.ConstructID,
				Version:            version,
				Label:              label,
				PH:                 ph,
				Precipitant:        request.Precipitant,
				PrecipitantPercent: percent,
				Salt:               request.Salt,
				SaltMolar:          request.SaltMolar,
				Additive:           request.Additive,
				Temperature:        request.Temperature,
			})
		}
	}
	sort.Slice(conditions, func(i, j int) bool {
		if conditions[i].PH == conditions[j].PH {
			return conditions[i].PrecipitantPercent < conditions[j].PrecipitantPercent
		}
		return conditions[i].PH < conditions[j].PH
	})
	return domain.ConditionMatrix{Conditions: conditions, Version: version}
}

func SummarizeMatrix(matrix domain.ConditionMatrix) MatrixStats {
	stats := MatrixStats{ConditionCount: len(matrix.Conditions), Labels: []string{}}
	if len(matrix.Conditions) == 0 {
		return stats
	}
	stats.PHMinimum = matrix.Conditions[0].PH
	stats.PHMaximum = matrix.Conditions[0].PH
	stats.PrecipitantMinimum = matrix.Conditions[0].PrecipitantPercent
	stats.PrecipitantMaximum = matrix.Conditions[0].PrecipitantPercent
	stats.Temperature = matrix.Conditions[0].Temperature
	seen := map[string]bool{}
	for _, condition := range matrix.Conditions {
		if condition.PH < stats.PHMinimum {
			stats.PHMinimum = condition.PH
		}
		if condition.PH > stats.PHMaximum {
			stats.PHMaximum = condition.PH
		}
		if condition.PrecipitantPercent < stats.PrecipitantMinimum {
			stats.PrecipitantMinimum = condition.PrecipitantPercent
		}
		if condition.PrecipitantPercent > stats.PrecipitantMaximum {
			stats.PrecipitantMaximum = condition.PrecipitantPercent
		}
		if !seen[condition.Label] {
			stats.Labels = append(stats.Labels, condition.Label)
			seen[condition.Label] = true
		}
	}
	return stats
}

func NormalizeGradient(values []float64, lower, upper float64) []float64 {
	normalized := make([]float64, 0, len(values))
	seen := map[float64]bool{}
	for _, value := range values {
		if value < lower || value > upper || seen[value] {
			continue
		}
		normalized = append(normalized, value)
		seen[value] = true
	}
	sort.Float64s(normalized)
	return normalized
}

func MatrixCoverage(matrix domain.ConditionMatrix) float64 {
	if len(matrix.Conditions) == 0 {
		return 0
	}
	phValues := map[float64]bool{}
	precipitantValues := map[float64]bool{}
	for _, condition := range matrix.Conditions {
		phValues[condition.PH] = true
		precipitantValues[condition.PrecipitantPercent] = true
	}
	expected := len(phValues) * len(precipitantValues)
	if expected == 0 {
		return 0
	}
	return clamp(float64(len(matrix.Conditions))/float64(expected), 0, 1)
}

func ConditionDistance(left, right domain.CrystallizationCondition) float64 {
	ph := left.PH - right.PH
	percent := left.PrecipitantPercent - right.PrecipitantPercent
	salt := left.SaltMolar - right.SaltMolar
	temp := left.Temperature - right.Temperature
	return sqrt(ph*ph + percent*percent/100 + salt*salt + temp*temp/25)
}

func NearestConditions(target domain.CrystallizationCondition, matrix domain.ConditionMatrix, limit int) []domain.CrystallizationCondition {
	if limit < 1 {
		return nil
	}
	copyConditions := append([]domain.CrystallizationCondition(nil), matrix.Conditions...)
	sort.Slice(copyConditions, func(i, j int) bool {
		return ConditionDistance(target, copyConditions[i]) < ConditionDistance(target, copyConditions[j])
	})
	if len(copyConditions) > limit {
		copyConditions = copyConditions[:limit]
	}
	return copyConditions
}

func sqrt(value float64) float64 {
	if value <= 0 {
		return 0
	}
	guess := value
	for i := 0; i < 12; i++ {
		guess = (guess + value/guess) / 2
	}
	return guess
}
