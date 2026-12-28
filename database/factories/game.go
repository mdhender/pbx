package factories

import (
	"fmt"
	"sync/atomic"

	"go.laravel.com/factory"

	"app/models"
)

var gameSeq atomic.Int64

var Game = factory.New(func(_ *factory.Faker) models.Game {
	n := gameSeq.Add(1)
	return models.Game{
		Slug:   fmt.Sprintf("game-%d", n),
		Name:   fmt.Sprintf("Game %d", n),
		Status: models.GameStatusActive,
	}
})

func ArchivedGame(fake *factory.Faker, game *models.Game) {
	game.Status = models.GameStatusArchived
	game.ArchivedAt = new(fake.Now())
}
