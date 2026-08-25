package domain

import (
	"fmt"
	"strings"
)

type CrystallizationCondition struct {
	ID                 ID      `json:"id"`
	ConstructID        ID      `json:"construct_id"`
	Version            Version `json:"version"`
	Label              string  `json:"label"`
	PH                 float64 `json:"ph"`
	Precipitant        string  `json:"precipitant"`
	PrecipitantPercent float64 `json:"precipitant_percent"`
	Salt               string  `json:"salt"`
	SaltMolar          float64 `json:"salt_molar"`
	Additive           string  `json:"additive"`
	Temperature        float64 `json:"temperature"`
}

type ConditionMatrix struct {
	Conditions []CrystallizationCondition `json:"conditions"`
	Version    Version                    `json:"version"`
}

func (matrix ConditionMatrix) ConditionsView() []CrystallizationCondition {
	return matrix.Conditions
}

func (matrix ConditionMatrix) Copy() ConditionMatrix {
	return ConditionMatrix{Conditions: matrix.ConditionsView(), Version: matrix.Version}
}

func (condition CrystallizationCondition) Validate() *AppError {
	if strings.TrimSpace(condition.Label) == "" || strings.TrimSpace(condition.Precipitant) == "" {
		return NewError(InvalidInput, "condition_incomplete", "结晶条件必须包含标签和沉淀剂")
	}
	if condition.PH < 2 || condition.PH > 12 {
		return NewError(InvalidInput, "ph_out_of_range", "pH 必须在 2 到 12 之间")
	}
	if condition.PrecipitantPercent < 0 || condition.PrecipitantPercent > 100 {
		return NewError(InvalidInput, "precipitant_out_of_range", "沉淀剂比例必须在 0 到 100 之间")
	}
	if condition.SaltMolar < 0 || condition.SaltMolar > 5 {
		return NewError(InvalidInput, "salt_out_of_range", "盐浓度必须在 0 到 5 M 之间")
	}
	return nil
}

func (matrix ConditionMatrix) ValidCount() int {
	count := 0
	for _, condition := range matrix.Conditions {
		if condition.Validate() == nil {
			count++
		}
	}
	return count
}

func (condition CrystallizationCondition) Summary() string {
	return fmt.Sprintf("%s · pH %.2f · %s %.1f%% · %s %.2fM", condition.Label, condition.PH, condition.Precipitant, condition.PrecipitantPercent, condition.Salt, condition.SaltMolar)
}
