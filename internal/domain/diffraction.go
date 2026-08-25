package domain

import "time"

type DiffractionStatus string

const (
	DiffractionReview    DiffractionStatus = "review"
	DiffractionCandidate DiffractionStatus = "candidate"
	DiffractionRejected  DiffractionStatus = "rejected"
)

type DiffractionRun struct {
	ID            ID                `json:"id"`
	ObservationID ID                `json:"observation_id"`
	Beamline      string            `json:"beamline"`
	Resolution    float64           `json:"resolution"`
	Completeness  float64           `json:"completeness"`
	Signal        float64           `json:"signal"`
	Redundancy    float64           `json:"redundancy"`
	Temperature   float64           `json:"temperature"`
	Status        DiffractionStatus `json:"status"`
	Score         float64           `json:"score"`
	QualityNote   string            `json:"quality_note"`
	RecordedAt    string            `json:"recorded_at"`
}

func (run DiffractionRun) Validate() *AppError {
	if run.Resolution <= 0 || run.Resolution > 20 {
		return NewError(InvalidInput, "resolution_invalid", "分辨率必须在 0 到 20 埃之间")
	}
	if run.Completeness < 0 || run.Completeness > 100 {
		return NewError(InvalidInput, "completeness_invalid", "完整度必须在 0 到 100 之间")
	}
	if run.Signal < 0 || run.Signal > 100 {
		return NewError(InvalidInput, "signal_invalid", "I/σ(I) 必须在 0 到 100 之间")
	}
	return nil
}

func (run *DiffractionRun) Stamp() {
	if run.RecordedAt == "" {
		run.RecordedAt = time.Now().UTC().Format(time.RFC3339)
	}
}

func (run DiffractionRun) IsMeasured() bool {
	return run.Beamline != "" && run.RecordedAt != ""
}
