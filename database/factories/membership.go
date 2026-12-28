package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Membership = factory.New(func(_ *factory.Faker) models.Membership {
	return models.Membership{
		Role:   models.MembershipRolePlayer,
		Status: models.MembershipStatusActive,
	}
})

func Gamemaster(_ *factory.Faker, m *models.Membership) {
	m.Role = models.MembershipRoleGamemaster
}

func RetiredMembership(fake *factory.Faker, m *models.Membership) {
	m.Status = models.MembershipStatusRetired
	m.RetiredAt = new(fake.Now())
}
