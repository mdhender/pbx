package models

import (
	"context"
	"encoding/json"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
)

type AuditEvent struct {
	model.Model

	ID          int64     `json:"id"`
	OccurredAt  time.Time `json:"occurred_at"`
	ActorUserID *int64    `json:"actor_user_id"`
	GameID      *int64    `json:"game_id"`
	Action      string    `json:"action"`
	SubjectType *string   `json:"subject_type"`
	SubjectID   *int64    `json:"subject_id"`
	Detail      *string   `json:"detail"`
}

func (AuditEvent) Timestamps() bool { return false }

func RecordAudit(ctx context.Context, actorID, gameID *int64, action, subjectType string, subjectID *int64, detail any) error {
	var detailJSON *string
	if detail != nil {
		raw, err := json.Marshal(detail)
		if err != nil {
			return err
		}
		s := string(raw)
		detailJSON = &s
	}

	var subjType *string
	if subjectType != "" {
		subjType = &subjectType
	}

	ev := AuditEvent{
		OccurredAt:  date.Now(ctx),
		ActorUserID: actorID,
		GameID:      gameID,
		Action:      action,
		SubjectType: subjType,
		SubjectID:   subjectID,
		Detail:      detailJSON,
	}

	return model.Create(ctx, &ev)
}
