package factories

import (
	"time"

	"go.laravel.com/factory"

	"app/models"
)

var Invitation = factory.New(func(fake *factory.Faker) models.Invitation {
	_, hash := models.GenerateInvitationToken()
	return models.Invitation{
		TokenHash: hash,
		Email:     fake.Unique().Email(),
		ExpiresAt: fake.Now().Add(7 * 24 * time.Hour),
	}
})

func AdminInvitation(_ *factory.Faker, inv *models.Invitation) {
	role := models.RoleAdministrator
	inv.SiteRole = &role
}
