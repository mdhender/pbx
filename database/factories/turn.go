package factories

import (
	"fmt"
	"sync/atomic"

	"go.laravel.com/factory"

	"app/models"
)

var turnSeq atomic.Int64

var Turn = factory.New(func(_ *factory.Faker) models.Turn {
	n := int(turnSeq.Add(1))
	return models.Turn{
		Sequence: n,
		Label:    fmt.Sprintf("Turn %d", n),
		State:    models.TurnStateDraft,
	}
})

func OpenTurn(fake *factory.Faker, t *models.Turn) {
	t.State = models.TurnStateOpen
	t.OpenedAt = new(fake.Now())
}

func LockedTurn(fake *factory.Faker, t *models.Turn) {
	now := fake.Now()
	t.State = models.TurnStateLocked
	t.OpenedAt = &now
	t.LockedAt = &now
}

func PublishedTurn(fake *factory.Faker, t *models.Turn) {
	now := fake.Now()
	t.State = models.TurnStatePublished
	t.OpenedAt = &now
	t.LockedAt = &now
	t.PublishedAt = &now
}
