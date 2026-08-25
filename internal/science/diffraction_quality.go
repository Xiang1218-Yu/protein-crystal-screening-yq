package science

import (
	"fmt"

	"protein-crystal-screening-yq/internal/domain"
)

type DiffractionPolicy struct {
	MaximumResolution   float64
	MinimumCompleteness float64
	MinimumSignal       float64
}

type DiffractionScore struct {
	Score          float64
	ResolutionOK   bool
	CompletenessOK bool
	SignalOK       bool
	Note           string
}

type InstrumentSummary struct {
	ScoreBand      string   `json:"score_band"`
	RecommendedUse string   `json:"recommended_use"`
	Thresholds     []string `json:"thresholds"`
}

func ScoreDiffraction(run domain.DiffractionRun, policy DiffractionPolicy) DiffractionScore {
	resolutionScore := clamp((policy.MaximumResolution+0.5-run.Resolution)/policy.MaximumResolution, 0, 1)
	completenessScore := clamp(run.Completeness/100, 0, 1)
	signalScore := clamp(run.Signal/10, 0, 1)
	score := resolutionScore*0.4 + completenessScore*0.35 + signalScore*0.25
	result := DiffractionScore{
		Score:          score,
		ResolutionOK:   run.Resolution <= policy.MaximumResolution,
		CompletenessOK: run.Completeness >= policy.MinimumCompleteness,
		SignalOK:       run.Signal >= policy.MinimumSignal,
	}
	failures := []string{}
	if !result.ResolutionOK {
		failures = append(failures, fmt.Sprintf("分辨率 %.2f 埃超过 %.2f 埃", run.Resolution, policy.MaximumResolution))
	}
	if !result.CompletenessOK {
		failures = append(failures, fmt.Sprintf("完整度 %.1f%% 低于 %.1f%%", run.Completeness, policy.MinimumCompleteness))
	}
	if !result.SignalOK {
		failures = append(failures, fmt.Sprintf("I/σ(I) %.2f 低于 %.2f", run.Signal, policy.MinimumSignal))
	}
	if len(failures) == 0 {
		result.Note = "三项衍射质量门槛同时通过"
	} else {
		result.Note = join(failures, "；")
	}
	return result
}

func ClassifyDiffraction(run domain.DiffractionRun, scored DiffractionScore) domain.DiffractionStatus {
	if !run.IsMeasured() {
		return domain.DiffractionRejected
	}
	switch {
	case scored.ResolutionOK && scored.CompletenessOK && scored.SignalOK:
		return domain.DiffractionCandidate
	case scored.CompletenessOK && scored.SignalOK:
		return domain.DiffractionReview
	default:
		return domain.DiffractionRejected
	}
}

func SummarizeInstrument(run domain.DiffractionRun, scored DiffractionScore) InstrumentSummary {
	band := "低"
	use := "回到晶体条件优化"
	if scored.Score >= 0.8 {
		band = "高"
		use = "适合优先进行数据处理"
	} else if scored.Score >= 0.6 {
		band = "中"
		use = "可补充统计后再决定"
	}
	thresholds := []string{
		fmt.Sprintf("分辨率 %.2f 埃", run.Resolution),
		fmt.Sprintf("完整度 %.1f%%", run.Completeness),
		fmt.Sprintf("I/σ(I) %.2f", run.Signal),
	}
	return InstrumentSummary{ScoreBand: band, RecommendedUse: use, Thresholds: thresholds}
}

func QualityAction(status domain.DiffractionStatus) string {
	switch status {
	case domain.DiffractionCandidate:
		return "优先安排数据处理和结构求解"
	case domain.DiffractionReview:
		return "补充高角区统计或提交复核"
	default:
		return "回到复筛条件，不建议继续消耗束线时间"
	}
}

func BuildAssessment(run domain.DiffractionRun, scored DiffractionScore) domain.QualityAssessment {
	assessment := domain.QualityAssessment{
		ID:            domain.NewID("assessment"),
		DiffractionID: run.ID,
		Score:         scored.Score,
		PassedRules:   []string{},
		FailedRules:   []string{},
	}
	if scored.ResolutionOK {
		assessment.AddPass("分辨率达到模拟上机阈值")
	} else {
		assessment.AddFailure("分辨率未达到模拟上机阈值")
	}
	if scored.CompletenessOK {
		assessment.AddPass("完整度达到模拟上机阈值")
	} else {
		assessment.AddFailure("完整度未达到模拟上机阈值")
	}
	if scored.SignalOK {
		assessment.AddPass("I/σ(I) 达到模拟上机阈值")
	} else {
		assessment.AddFailure("I/σ(I) 未达到模拟上机阈值")
	}
	assessment.Finalize()
	return assessment
}

func join(values []string, separator string) string {
	if len(values) == 0 {
		return ""
	}
	result := values[0]
	for _, value := range values[1:] {
		result += separator + value
	}
	return result
}
