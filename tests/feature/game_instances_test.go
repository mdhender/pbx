package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGameInstancesSupportIndependentPlayersAndTurns(t *testing.T) {
	client := tests.New(t)
	gmUser := client.Create(factories.User)
	otherGM := client.Create(factories.User)
	timmy := client.Create(factories.User, func(u *models.User) { u.Name = "Timmy" })
	lassie := client.Create(factories.User, func(u *models.User) { u.Name = "Lassie" })

	olympia := client.Create(factories.Game, func(g *models.Game) {
		g.Name = "Olympia"
		g.Slug = "olympia"
	})
	atlantis := client.Create(factories.Game, func(g *models.Game) {
		g.Name = "Atlantis"
		g.Slug = "atlantis"
	})

	client.Create(factories.Membership.State(factories.Gamemaster), func(m *models.Membership) {
		m.GameID = olympia.ID
		m.UserID = gmUser.ID
	})
	client.Create(factories.Membership.State(factories.Gamemaster), func(m *models.Membership) {
		m.GameID = atlantis.ID
		m.UserID = otherGM.ID
	})

	// Non-GM for Olympia cannot create instances under Olympia.
	client.ActingAs(&otherGM).
		Post(fmt.Sprintf("/gm/games/%d/instances", olympia.ID), url.Values{
			"name": {"G1"},
			"slug": {"g1"},
		}).
		AssertForbidden()

	// GM creates g1, g2, g3 under Olympia.
	for _, spec := range []struct{ name, slug string }{
		{"G1", "g1"},
		{"G2", "g2"},
		{"G3", "g3"},
	} {
		client.ActingAs(&gmUser).
			Post(fmt.Sprintf("/gm/games/%d/instances", olympia.ID), url.Values{
				"name": {spec.name},
				"slug": {spec.slug},
			}).
			AssertOK().
			AssertInertia("gm/Dashboard")
	}

	// Duplicate slug under Olympia is rejected, but allowed under Atlantis.
	client.ActingAs(&gmUser).
		From(fmt.Sprintf("/gm/games/%d/instances/create", olympia.ID)).
		Post(fmt.Sprintf("/gm/games/%d/instances", olympia.ID), url.Values{
			"name": {"G1 Duplicate"},
			"slug": {"g1"},
		}).
		AssertInvalid("slug")

	client.ActingAs(&otherGM).
		Post(fmt.Sprintf("/gm/games/%d/instances", atlantis.ID), url.Values{
			"name": {"G1"},
			"slug": {"g1"},
		}).
		AssertOK().
		AssertInertia("gm/Dashboard")

	g1, err := model.Query[models.GameInstance]().WhereEq("game_id", olympia.ID).WhereEq("slug", "g1").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	g2, err := model.Query[models.GameInstance]().WhereEq("game_id", olympia.ID).WhereEq("slug", "g2").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	g3, err := model.Query[models.GameInstance]().WhereEq("game_id", olympia.ID).WhereEq("slug", "g3").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Timmy plays in g1 and g3; Lassie plays in g2 and g3.
	for _, pair := range []struct {
		user *models.User
		inst *models.GameInstance
	}{
		{&timmy, &g1},
		{&timmy, &g3},
		{&lassie, &g2},
		{&lassie, &g3},
	} {
		instID := pair.inst.ID
		client.Create(factories.Membership, func(m *models.Membership) {
			m.GameID = olympia.ID
			m.GameInstanceID = &instID
			m.UserID = pair.user.ID
		})
	}

	// Timmy can access g1 and g3, but not g2.
	client.ActingAs(&timmy).Get(fmt.Sprintf("/games/%d", g1.ID)).AssertOK()
	client.ActingAs(&timmy).Get(fmt.Sprintf("/games/%d", g3.ID)).AssertOK()
	client.ActingAs(&timmy).Get(fmt.Sprintf("/games/%d", g2.ID)).AssertForbidden()

	// Lassie can access g2 and g3, but not g1.
	client.ActingAs(&lassie).Get(fmt.Sprintf("/games/%d", g2.ID)).AssertOK()
	client.ActingAs(&lassie).Get(fmt.Sprintf("/games/%d", g3.ID)).AssertOK()
	client.ActingAs(&lassie).Get(fmt.Sprintf("/games/%d", g1.ID)).AssertForbidden()

	// Independent turns: g1 is open on turn 12 while g3 is open on turn 2 simultaneously.
	client.Create(factories.Turn.State(factories.OpenTurn), func(tu *models.Turn) {
		tu.GameInstanceID = g1.ID
		tu.Sequence = 12
		tu.Label = "12"
	})
	client.Create(factories.Turn.State(factories.OpenTurn), func(tu *models.Turn) {
		tu.GameInstanceID = g3.ID
		tu.Sequence = 2
		tu.Label = "2"
	})

	client.ActingAs(&timmy).
		Get(fmt.Sprintf("/games/%d", g1.ID)).
		AssertOK().
		AssertInertia("games/Show").
		AssertProp("current_turn.label", "12")

	client.ActingAs(&timmy).
		Get(fmt.Sprintf("/games/%d", g3.ID)).
		AssertOK().
		AssertInertia("games/Show").
		AssertProp("current_turn.label", "2")
}
