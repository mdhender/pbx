package factories

import (
	"fmt"
	"sync/atomic"

	"go.laravel.com/factory"

	"app/models"
)

var instanceSeq atomic.Int64

var GameInstance = factory.New(func(_ *factory.Faker) models.GameInstance {
	n := instanceSeq.Add(1)
	return models.GameInstance{
		Slug:   fmt.Sprintf("g%d", n),
		Name:   fmt.Sprintf("G%d", n),
		Status: models.GameStatusActive,
	}
})

func ArchivedGameInstance(fake *factory.Faker, inst *models.GameInstance) {
	inst.Status = models.GameStatusArchived
	inst.ArchivedAt = new(fake.Now())
}
