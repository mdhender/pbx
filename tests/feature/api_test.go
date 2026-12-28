package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAPIUserRequiresAuthentication(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/user").AssertUnauthorized()
}

func TestAPIUserAuthenticatesWithPersonalAccessToken(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	created, err := auth.CreateToken(client.Context(), &user, "CLI Runner", auth.WithScopes("game:*"))
	if err != nil {
		t.Fatal(err)
	}

	client.WithToken(created.PlainText()).
		GetJSON("/api/v1/user").
		AssertOK().
		AssertJSONPath("email", user.Email)
}

func TestSuspendedUserCannotUsePersonalAccessToken(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	created, err := auth.CreateToken(client.Context(), &user, "CLI Runner", auth.WithScopes("game:*"))
	if err != nil {
		t.Fatal(err)
	}

	now := date.Now(client.Context())
	user.SuspendedAt = &now
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	client.WithToken(created.PlainText()).
		GetJSON("/api/v1/user").
		AssertUnauthorized()
}

func TestAPITokenGameScopingEnforcesPerGameAccess(t *testing.T) {
	client := tests.New(t)
	gmUser := client.Create(factories.User)
	g1 := client.Create(factories.Game)
	g2 := client.Create(factories.Game)
	inst1 := client.Create(factories.GameInstance, func(gi *models.GameInstance) { gi.GameID = g1.ID })
	inst2 := client.Create(factories.GameInstance, func(gi *models.GameInstance) { gi.GameID = g2.ID })

	for _, g := range []models.Game{g1, g2} {
		client.Create(factories.Membership.State(factories.Gamemaster), func(m *models.Membership) {
			m.GameID = g.ID
			m.UserID = gmUser.ID
		})
	}

	scopedToken, err := auth.CreateToken(client.Context(), &gmUser, "Game 1 Only",
		auth.WithScopes(fmt.Sprintf("game:%d", g1.ID)),
	)
	if err != nil {
		t.Fatal(err)
	}

	api := client.WithToken(scopedToken.PlainText())
	api.GetJSON(fmt.Sprintf("/api/v1/games/%d/turns", inst1.ID)).AssertOK()
	api.GetJSON(fmt.Sprintf("/api/v1/games/%d/turns", inst2.ID)).AssertForbidden()
}

func TestAPIAutomatedTurnCycle(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	gmUser := client.Create(factories.User)
	game := client.Create(factories.Game)
	instance := client.Create(factories.GameInstance, func(gi *models.GameInstance) {
		gi.GameID = game.ID
	})
	client.Create(factories.Membership.State(factories.Gamemaster), func(m *models.Membership) {
		m.GameID = game.ID
		m.UserID = gmUser.ID
	})
	client.Create(factories.Position, func(p *models.Position) {
		p.GameInstanceID = instance.ID
		p.Identifier = "104"
	})

	tok, err := auth.CreateToken(client.Context(), &gmUser, "Turn Engine", auth.WithScopes("game:*"))
	if err != nil {
		t.Fatal(err)
	}
	api := client.WithToken(tok.PlainText())

	// Create draft turn.
	api.PostJSON(fmt.Sprintf("/api/v1/games/%d/turns", instance.ID), map[string]any{"label": "1"}).
		AssertCreated().
		AssertJSONPath("data.state", "draft")

	turn, err := model.Query[models.Turn]().WhereEq("game_instance_id", instance.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Open -> Lock -> Export orders ZIP.
	api.PostJSON(fmt.Sprintf("/api/v1/games/%d/turns/%d/open", instance.ID, turn.ID), nil).
		AssertOK().
		AssertJSONPath("data.state", "open")

	api.PostJSON(fmt.Sprintf("/api/v1/games/%d/turns/%d/lock", instance.ID, turn.ID), nil).
		AssertOK().
		AssertJSONPath("data.state", "locked")

	api.Get(fmt.Sprintf("/api/v1/games/%d/turns/%d/orders.zip", instance.ID, turn.ID)).AssertOK()

	// Import reports ZIP.
	reportZip := buildZipBytes(t, map[string]string{
		"private/104/report.txt": "API report for 104",
		"shared/summary.txt":     "API turn summary",
	})
	api.Upload(fmt.Sprintf("/api/v1/games/%d/turns/%d/reports/import", instance.ID, turn.ID), nil,
		webtest.File{Field: "archive", Name: "reports.zip", Content: reportZip},
	).AssertCreated().AssertJSONPath("imported", 2)

	// Publish with open_next: true -> Archive.
	api.PostJSON(fmt.Sprintf("/api/v1/games/%d/turns/%d/publish", instance.ID, turn.ID), map[string]any{
		"open_next":  true,
		"next_label": "2",
	}).AssertOK().
		AssertJSONPath("data.state", "published").
		AssertJSONPath("next_turn.label", "2")

	api.PostJSON(fmt.Sprintf("/api/v1/games/%d/turns/%d/archive", instance.ID, turn.ID), nil).
		AssertOK().
		AssertJSONPath("data.state", "archived")
}
