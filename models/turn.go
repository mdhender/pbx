package models

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

const (
	TurnStateDraft     = "draft"
	TurnStateOpen      = "open"
	TurnStateLocked    = "locked"
	TurnStatePublished = "published"
	TurnStateArchived  = "archived"
)

type Turn struct {
	model.Model

	ID          int64      `json:"id"`
	GameID      int64      `json:"game_id"`
	Sequence    int        `json:"sequence"`
	Label       string     `json:"label"`
	State       string     `json:"state" db:",default"`
	DeadlineAt  *time.Time `json:"deadline_at"`
	OpenedAt    *time.Time `json:"opened_at"`
	LockedAt    *time.Time `json:"locked_at"`
	PublishedAt *time.Time `json:"published_at"`
	ArchivedAt  *time.Time `json:"archived_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Game *Game `json:"game,omitzero" model:"belongs_to"`
}

func (t Turn) Editable() bool {
	return t.State == TurnStateDraft || t.State == TurnStateOpen
}

func (t Turn) AcceptingOrders(now time.Time, acceptLate bool) bool {
	if t.State != TurnStateOpen {
		return false
	}
	return t.DeadlineAt == nil || !now.After(*t.DeadlineAt) || acceptLate
}

func NextTurnSequence(ctx context.Context, gameID int64) (int, error) {
	var notFound *db.NotFoundError
	latest, err := model.Query[Turn]().
		WhereEq("game_id", gameID).
		OrderByDesc("sequence").
		First(ctx)
	if errors.As(err, &notFound) {
		return 1, nil
	}
	if err != nil {
		return 0, err
	}
	return latest.Sequence + 1, nil
}

// ParseDeadlineInput parses an HTML datetime-local ("2006-01-02T15:04") or
// RFC3339 timestamp string into UTC, returning nil for empty input.
func ParseDeadlineInput(raw *string) (*time.Time, error) {
	if raw == nil {
		return nil, nil
	}
	s := strings.TrimSpace(*raw)
	if s == "" {
		return nil, nil
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02T15:04"} {
		if t, err := time.Parse(layout, s); err == nil {
			u := t.UTC()
			return &u, nil
		}
	}
	return nil, errors.New("enter a valid UTC date and time")
}
