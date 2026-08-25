package science

import (
	"fmt"

	"protein-crystal-screening-yq/internal/domain"
)

type MorphologyPolicy struct {
	MinimumSize          float64
	MinimumIntegrity     float64
	MinimumBirefringence float64
	MinimumConfidence    float64
}

type MorphologyResult struct {
	Status domain.ObservationStatus
	Score  float64
	Reason string
}

type MorphologyEvidence struct {
	SizeScore          float64 `json:"size_score"`
	IntegrityScore     float64 `json:"integrity_score"`
	BirefringenceScore float64 `json:"birefringence_score"`
	ConfidenceScore    float64 `json:"confidence_score"`
	Action             string  `json:"action"`
}

func AssessMorphology(observation domain.CrystalObservation, policy MorphologyPolicy) MorphologyResult {
	sizeScore := clamp(observation.SizeMicron/80, 0, 1)
	score := sizeScore*0.25 + observation.Integrity*0.35 + observation.Birefringence*0.2 + observation.Confidence*0.2
	// 低置信度观察必须先进入独立复核，无论形态是否达标，否则会绕过第二位实验员的复核流程。
	if observation.Confidence < policy.MinimumConfidence {
		return MorphologyResult{
			Status: domain.ObservationReview,
			Score:  score,
			Reason: fmt.Sprintf("观察置信度 %.2f 低于 %.2f，需要第二位实验员复核", observation.Confidence, policy.MinimumConfidence),
		}
	}
	if observation.SizeMicron >= policy.MinimumSize && observation.Integrity >= policy.MinimumIntegrity && observation.Birefringence >= policy.MinimumBirefringence {
		return MorphologyResult{Status: domain.ObservationCandidate, Score: score, Reason: "尺寸、形态完整度、双折射与置信度满足衍射候选入口"}
	}
	if observation.CrystalCount > 0 {
		return MorphologyResult{Status: domain.ObservationRescreen, Score: score, Reason: "观察到晶体，但尺寸或形态证据不足，建议复筛"}
	}
	return MorphologyResult{Status: domain.ObservationNegative, Score: score, Reason: "当前条件未观察到可用晶体"}
}

func EvidenceForObservation(observation domain.CrystalObservation) MorphologyEvidence {
	size := clamp(observation.SizeMicron/80, 0, 1)
	action := "记录为阴性条件"
	switch observation.Status {
	case domain.ObservationCandidate:
		action = "转入衍射质量评估"
	case domain.ObservationRescreen:
		action = "生成邻近条件复筛建议"
	case domain.ObservationReview:
		action = "等待第二位实验员复核"
	}
	return MorphologyEvidence{
		SizeScore:          size,
		IntegrityScore:     observation.Integrity,
		BirefringenceScore: observation.Birefringence,
		ConfidenceScore:    observation.Confidence,
		Action:             action,
	}
}

func ObservationAction(status domain.ObservationStatus) string {
	switch status {
	case domain.ObservationCandidate:
		return "可安排衍射上机"
	case domain.ObservationRescreen:
		return "优先围绕当前条件做局部梯度"
	case domain.ObservationReview:
		return "锁定结果并提交独立复核"
	default:
		return "保留条件作为阴性对照"
	}
}

func clamp(value, lower, upper float64) float64 {
	if value < lower {
		return lower
	}
	if value > upper {
		return upper
	}
	return value
}
