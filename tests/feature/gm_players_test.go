package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestSiteAdminWithoutGMMembershipCannotManageGame(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	game := client.Create(factories.Game)
	instance := client.Create(factories.GameInstance, func(gi *models.GameInstance) {
		gi.GameID = game.ID
	})

	client.ActingAs(&admin).
		Get(fmt.Sprintf("/gm/%d/players", instance.ID)).
		AssertForbidden()
}

func TestGMCanCreateTransferAndRetirePositions(t *testing.T) {
	client := tests.New(t)
	gmUser := client.Create(factories.User)
	p1User := client.Create(factories.User)
	p2User := client.Create(factories.User)
	game := client.Create(factories.Game)
	instance := client.Create(factories.GameInstance, func(gi *models.GameInstance) {
		gi.GameID = game.ID
	})

	client.Create(factories.Membership.State(factories.Gamemaster), func(m *models.Membership) {
		m.GameID = game.ID
		m.UserID = gmUser.ID
	})
	p1 := client.Create(factories.Membership, func(m *models.Membership) {
		m.GameID = game.ID
		m.GameInstanceID = &instance.ID
		m.UserID = p1User.ID
	})
	p2 := client.Create(factories.Membership, func(m *models.Membership) {
		m.GameID = game.ID
		m.GameInstanceID = &instance.ID
		m.UserID = p2User.ID
	})

	// Create position.
	client.ActingAs(&gmUser).
		Post(fmt.Sprintf("/gm/%d/positions", instance.ID), url.Values{
			"identifier":   {"104"},
			"display_name": {"Free Lords"},
		}).
		AssertRedirect(fmt.Sprintf("/gm/%d/players", instance.ID))

	pos, err := model.Query[models.Position]().
		WhereEq("game_instance_id", instance.ID).
		WhereEq("identifier", "104").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Assign to p1, then transfer to p2.
	client.ActingAs(&gmUser).
		Put(fmt.Sprintf("/gm/%d/positions/%d/assignment", instance.ID, pos.ID), url.Values{
			"membership_id": {strconv.FormatInt(p1.ID, 10)},
		}).
		AssertRedirect(fmt.Sprintf("/gm/%d/players", instance.ID))

	client.ActingAs(&gmUser).
		Put(fmt.Sprintf("/gm/%d/positions/%d/assignment", instance.ID, pos.ID), url.Values{
			"membership_id": {strconv.FormatInt(p2.ID, 10)},
		}).
		AssertRedirect(fmt.Sprintf("/gm/%d/players", instance.ID))

	history, err := model.Query[models.PositionAssignment]().
		WhereEq("position_id", pos.ID).
		OrderBy("id").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 2 {
		t.Fatalf("expected 2 assignment history rows, got %d", len(history))
	}
	if history[0].MembershipID != p1.ID || history[0].EndedAt == nil {
		t.Fatalf("expected first assignment to p1 to be ended, got %+v", history[0])
	}
	if history[1].MembershipID != p2.ID || history[1].EndedAt != nil {
		t.Fatalf("expected second assignment to p2 to be current, got %+v", history[1])
	}

	// Retire position ends current assignment.
	client.ActingAs(&gmUser).
		Patch(fmt.Sprintf("/gm/%d/positions/%d", instance.ID, pos.ID), url.Values{
			"display_name": {"Free Lords"},
			"status":       {"retired"},
		}).
		AssertRedirect(fmt.Sprintf("/gm/%d/players", instance.ID))

	client.Refresh(&pos)
	if pos.Active() || pos.RetiredAt == nil {
		t.Fatalf("expected position to be retired, got %+v", pos)
	}

	currentCount, err := model.Query[models.PositionAssignment]().
		WhereEq("position_id", pos.ID).
		WhereNull("ended_at").
		Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if currentCount != 0 {
		t.Fatalf("expected 0 current assignments after position retirement, got %d", currentCount)
	}
}

func TestGMPlayerInvitationGrantsMembershipAndPositionOnAccept(t *testing.T) {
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

	// GM invites a new player with a brand-new position.
	client.ActingAs(&gmUser).
		Post(fmt.Sprintf("/gm/%d/players/invite", instance.ID), url.Values{
			"email":            {"newplayer@example.com"},
			"position_id":      {"0"},
			"new_identifier":   {"colony-27"},
			"new_display_name": {"Colony 27"},
			"days":             {"7"},
		}).
		AssertRedirect(fmt.Sprintf("/gm/%d/players", instance.ID))

	pos, err := model.Query[models.Position]().
		WhereEq("game_instance_id", instance.ID).
		WhereEq("identifier", "colony-27").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Create a known raw token on a fresh invitation for that position to test acceptance flow.
	rawToken, tokenHash := models.GenerateInvitationToken()
	role := models.MembershipRolePlayer
	inv := models.Invitation{
		TokenHash:      tokenHash,
		Email:          "acceptee@example.com",
		GameID:         &game.ID,
		GameInstanceID: &instance.ID,
		Role:           &role,
		PositionID:     &pos.ID,
		ExpiresAt:      date.Now(client.Context()).Add(7 * 24 * time.Hour),
	}
	if err := model.Create(client.Context(), &inv); err != nil {
		t.Fatal(err)
	}

	client.Post("/invitations/accept", url.Values{
		"token":                 {rawToken},
		"name":                  {"Colony Commander"},
		"password":              {"strong-pass-123"},
		"password_confirmation": {"strong-pass-123"},
	}).AssertRedirect("/dashboard")

	acceptedUser, err := model.Query[models.User]().WhereEq("email", "acceptee@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	m, err := model.Query[models.Membership]().
		WhereEq("game_instance_id", instance.ID).
		WhereEq("user_id", acceptedUser.ID).
		WhereEq("role", models.MembershipRolePlayer).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	pa, err := model.Query[models.PositionAssignment]().
		WhereEq("position_id", pos.ID).
		WhereEq("membership_id", m.ID).
		WhereNull("ended_at").
		First(client.Context())
	if err != nil {
		t.Fatalf("expected active position assignment on accept, got %v", err)
	}
	if pa.MembershipID != m.ID {
		t.Fatalf("unexpected membership_id %d", pa.MembershipID)
	}

	// Retire player ends their assignment; reactivate restores membership.
	client.ActingAs(&gmUser).
		Post(fmt.Sprintf("/gm/%d/players/%d/retire", instance.ID, m.ID), nil).
		AssertRedirect(fmt.Sprintf("/gm/%d/players", instance.ID))

	client.Refresh(&pa)
	if pa.EndedAt == nil {
		t.Fatal("expected position assignment to end when player is retired")
	}

	client.ActingAs(&gmUser).
		Delete(fmt.Sprintf("/gm/%d/players/%d/retire", instance.ID, m.ID)).
		AssertRedirect(fmt.Sprintf("/gm/%d/players", instance.ID))

	client.Refresh(&m)
	if !m.Active() {
		t.Fatal("expected player membership to be reactivated")
	}
}
