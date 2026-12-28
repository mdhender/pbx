package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTurnFullLifecycleAndAtomicPublishOpenNext(t *testing.T) {
	client := tests.New(t)
	gmUser := client.Create(factories.User)
	game := client.Create(factories.Game)
	instance := client.Create(factories.GameInstance, func(gi *models.GameInstance) {
		gi.GameID = game.ID
	})
	client.Create(factories.Membership.State(factories.Gamemaster), func(m *models.Membership) {
		m.GameID = game.ID
		m.UserID = gmUser.ID
	})

	// Create draft turn.
	client.ActingAs(&gmUser).
		Post(fmt.Sprintf("/gm/%d/turns", instance.ID), url.Values{
			"label":       {"1"},
			"deadline_at": {"2027-01-15T18:00"},
		}).
		AssertOK().
		AssertInertia("gm/turns/Show")

	turn1, err := model.Query[models.Turn]().WhereEq("game_instance_id", instance.ID).WhereEq("sequence", 1).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if turn1.State != models.TurnStateDraft {
		t.Fatalf("expected draft state, got %q", turn1.State)
	}

	// Open Turn 1.
	client.ActingAs(&gmUser).
		Post(fmt.Sprintf("/gm/%d/turns/%d/open", instance.ID, turn1.ID), nil).
		AssertRedirect(fmt.Sprintf("/gm/%d/turns/%d", instance.ID, turn1.ID))

	client.Refresh(&turn1)
	if turn1.State != models.TurnStateOpen || turn1.OpenedAt == nil {
		t.Fatalf("expected open turn, got %+v", turn1)
	}

	// Second draft turn cannot be opened while Turn 1 is open.
	draft2 := client.Create(factories.Turn, func(tu *models.Turn) {
		tu.GameInstanceID = instance.ID
		tu.Sequence = 2
		tu.Label = "2"
	})
	client.ActingAs(&gmUser).
		From(fmt.Sprintf("/gm/%d/turns/%d", instance.ID, draft2.ID)).
		Post(fmt.Sprintf("/gm/%d/turns/%d/open", instance.ID, draft2.ID), nil).
		AssertInvalid("turn")

	// Lock Turn 1.
	client.ActingAs(&gmUser).
		Post(fmt.Sprintf("/gm/%d/turns/%d/lock", instance.ID, turn1.ID), nil).
		AssertRedirect(fmt.Sprintf("/gm/%d/turns/%d", instance.ID, turn1.ID))

	client.Refresh(&turn1)
	if turn1.State != models.TurnStateLocked || turn1.LockedAt == nil {
		t.Fatalf("expected locked turn, got %+v", turn1)
	}

	// Locked turn cannot be edited.
	client.ActingAs(&gmUser).
		From(fmt.Sprintf("/gm/%d/turns/%d", instance.ID, turn1.ID)).
		Patch(fmt.Sprintf("/gm/%d/turns/%d", instance.ID, turn1.ID), url.Values{"label": {"1-edited"}}).
		AssertInvalid("label")

	// Reopen requires a reason.
	client.ActingAs(&gmUser).
		From(fmt.Sprintf("/gm/%d/turns/%d", instance.ID, turn1.ID)).
		Post(fmt.Sprintf("/gm/%d/turns/%d/reopen", instance.ID, turn1.ID), url.Values{"reason": {""}}).
		AssertInvalid("reason")

	// Reopen with reason records audit detail and returns to open.
	client.ActingAs(&gmUser).
		Post(fmt.Sprintf("/gm/%d/turns/%d/reopen", instance.ID, turn1.ID), url.Values{"reason": {"Late player fix"}}).
		AssertRedirect(fmt.Sprintf("/gm/%d/turns/%d", instance.ID, turn1.ID))

	client.Refresh(&turn1)
	if turn1.State != models.TurnStateOpen {
		t.Fatalf("expected reopened turn to be open, got %q", turn1.State)
	}
	ev, err := model.Query[models.AuditEvent]().WhereEq("action", "turn.reopen").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if ev.Detail == nil || !strings.Contains(*ev.Detail, "Late player fix") {
		t.Fatalf("expected reopen reason in audit detail, got %v", ev.Detail)
	}

	// Lock again, then publish and atomically open next turn.
	client.ActingAs(&gmUser).
		Post(fmt.Sprintf("/gm/%d/turns/%d/lock", instance.ID, turn1.ID), nil).
		AssertRedirect(fmt.Sprintf("/gm/%d/turns/%d", instance.ID, turn1.ID))

	client.ActingAs(&gmUser).
		Post(fmt.Sprintf("/gm/%d/turns/%d/publish", instance.ID, turn1.ID), url.Values{
			"open_next":  {"true"},
			"next_label": {"Turn 3"},
		}).
		AssertOK().
		AssertInertia("gm/turns/Show")

	client.Refresh(&turn1)
	if turn1.State != models.TurnStatePublished || turn1.PublishedAt == nil {
		t.Fatalf("expected published turn, got %+v", turn1)
	}

	openNext, err := model.Query[models.Turn]().
		WhereEq("game_instance_id", instance.ID).
		WhereEq("state", models.TurnStateOpen).
		First(client.Context())
	if err != nil {
		t.Fatalf("expected next turn to be open, got %v", err)
	}
	if openNext.Label != "Turn 3" {
		t.Fatalf("expected next turn label Turn 3, got %q", openNext.Label)
	}

	// Archive Turn 1.
	client.ActingAs(&gmUser).
		Post(fmt.Sprintf("/gm/%d/turns/%d/archive", instance.ID, turn1.ID), nil).
		AssertRedirect(fmt.Sprintf("/gm/%d/turns/%d", instance.ID, turn1.ID))

	client.Refresh(&turn1)
	if turn1.State != models.TurnStateArchived || turn1.ArchivedAt == nil {
		t.Fatalf("expected archived turn, got %+v", turn1)
	}
}

func TestPlayersNeverSeeDraftTurnsAndGMCanUpdateSettings(t *testing.T) {
	client := tests.New(t)
	gmUser := client.Create(factories.User)
	playerUser := client.Create(factories.User)
	game := client.Create(factories.Game)
	instance := client.Create(factories.GameInstance, func(gi *models.GameInstance) {
		gi.GameID = game.ID
	})

	client.Create(factories.Membership.State(factories.Gamemaster), func(m *models.Membership) {
		m.GameID = game.ID
		m.UserID = gmUser.ID
	})
	client.Create(factories.Membership, func(m *models.Membership) {
		m.GameID = game.ID
		m.GameInstanceID = &instance.ID
		m.UserID = playerUser.ID
	})

	// Create draft turn: player sees null current_turn.
	client.Create(factories.Turn, func(tu *models.Turn) {
		tu.GameInstanceID = instance.ID
		tu.Sequence = 1
		tu.Label = "Draft 1"
	})

	client.ActingAs(&playerUser).
		Get(fmt.Sprintf("/games/%d", instance.ID)).
		AssertOK().
		AssertInertia("games/Show").
		AssertProp("current_turn", nil)

	// GM updates instance settings.
	client.ActingAs(&gmUser).
		Patch(fmt.Sprintf("/gm/%d/settings", instance.ID), url.Values{"accept_late_orders": {"true"}}).
		AssertRedirect(fmt.Sprintf("/gm/%d/settings", instance.ID))

	client.AssertDatabaseHas("game_instances", db.Values{
		"id":                 instance.ID,
		"accept_late_orders": true,
	})
}
