package domain

import "time"

type EventType string

const (
	EventSampleEvaluated   EventType = "sample_evaluated"
	EventBatchStarted      EventType = "batch_started"
	EventObservationAdded  EventType = "observation_added"
	EventDiffractionScored EventType = "diffraction_scored"
	EventReviewRequested   EventType = "review_requested"
)

type AuditEvent struct {
	ID        ID        `json:"id"`
	Type      EventType `json:"type"`
	EntityID  ID        `json:"entity_id"`
	Message   string    `json:"message"`
	Actor     string    `json:"actor"`
	CreatedAt string    `json:"created_at"`
}

func NewEvent(kind EventType, entity ID, message, actor string) AuditEvent {
	return AuditEvent{
		ID: NewID("event"), Type: kind, EntityID: entity, Message: message, Actor: actor,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

func (event AuditEvent) IsReviewSignal() bool {
	return event.Type == EventReviewRequested || event.Type == EventObservationAdded
}

func (event AuditEvent) SortKey() string {
	return event.CreatedAt + "|" + event.ID.String()
}

func (event AuditEvent) IsSampleEvent() bool {
	return event.Type == EventSampleEvaluated
}
