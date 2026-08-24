package domain

type AssessmentStatus string

const (
	AssessmentCandidate AssessmentStatus = "candidate"
	AssessmentReview    AssessmentStatus = "review"
	AssessmentRejected  AssessmentStatus = "rejected"
)

type QualityAssessment struct {
	ID            ID               `json:"id"`
	DiffractionID ID               `json:"diffraction_id"`
	Score         float64          `json:"score"`
	Status        AssessmentStatus `json:"status"`
	PassedRules   []string         `json:"passed_rules"`
	FailedRules   []string         `json:"failed_rules"`
	NextAction    string           `json:"next_action"`
}

func (assessment QualityAssessment) Candidate() bool {
	return assessment.Status == AssessmentCandidate
}

func (assessment *QualityAssessment) IDValue() ID {
	return assessment.ID
}

func (assessment *QualityAssessment) AddPass(rule string) {
	assessment.PassedRules = append(assessment.PassedRules, rule)
}

func (assessment *QualityAssessment) AddFailure(rule string) {
	assessment.FailedRules = append(assessment.FailedRules, rule)
}

func (assessment *QualityAssessment) Finalize() {
	switch {
	case len(assessment.FailedRules) == 0:
		assessment.Status = AssessmentCandidate
		assessment.NextAction = "进入冷冻保护与上机排程"
	case len(assessment.PassedRules) >= 2:
		assessment.Status = AssessmentReview
		assessment.NextAction = "补充统计或提交独立复核"
	default:
		assessment.Status = AssessmentRejected
		assessment.NextAction = "回到条件矩阵重新筛选"
	}
}
