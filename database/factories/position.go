package factories

import (
	"fmt"
	"sync/atomic"

	"go.laravel.com/factory"

	"app/models"
)

var positionSeq atomic.Int64

var Position = factory.New(func(_ *factory.Faker) models.Position {
	n := positionSeq.Add(1)
	name := fmt.Sprintf("Faction %d", n)
	return models.Position{
		Identifier:  fmt.Sprintf("%d", 100+n),
		DisplayName: &name,
		Status:      models.PositionStatusActive,
	}
})

func RetiredPosition(fake *factory.Faker, p *models.Position) {
	p.Status = models.PositionStatusRetired
	p.RetiredAt = new(fake.Now())
}
