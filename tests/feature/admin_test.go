package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestNonAdminCannotAccessAdminPages(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/admin").AssertForbidden()
	client.ActingAs(&user).Get("/admin/accounts").AssertForbidden()
	client.ActingAs(&user).Get("/admin/games").AssertForbidden()
	client.ActingAs(&user).Get("/admin/roles").AssertForbidden()
	client.ActingAs(&user).Get("/admin/invitations").AssertForbidden()
	client.ActingAs(&user).Get("/admin/settings").AssertForbidden()
	client.ActingAs(&user).Get("/admin/audit").AssertForbidden()
}

func TestAdminCanManageAccountsAndSendPasswordReset(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := client.Create(factories.User.State(factories.Admin))
	member := client.Create(factories.User)

	// Cannot suspend self.
	client.ActingAs(&admin).
		Patch(fmt.Sprintf("/admin/accounts/%d", admin.ID), url.Values{
			"name":   {admin.Name},
			"email":  {admin.Email},
			"status": {"suspended"},
		}).
		AssertForbidden()

	// Can suspend another member.
	client.ActingAs(&admin).
		Patch(fmt.Sprintf("/admin/accounts/%d", member.ID), url.Values{
			"name":   {"Suspended Member"},
			"email":  {member.Email},
			"status": {"suspended"},
		}).
		AssertRedirect(fmt.Sprintf("/admin/accounts/%d/edit", member.ID))

	client.Refresh(&member)
	if !member.Suspended() || member.Name != "Suspended Member" {
		t.Fatalf("expected member to be suspended and renamed, got %+v", member)
	}

	// Cannot send password reset to suspended account.
	client.ActingAs(&admin).
		From(fmt.Sprintf("/admin/accounts/%d/edit", member.ID)).
		Post(fmt.Sprintf("/admin/accounts/%d/password-reset", member.ID), nil).
		AssertInvalid("status")

	// Reactivate member and send password reset.
	client.ActingAs(&admin).
		Patch(fmt.Sprintf("/admin/accounts/%d", member.ID), url.Values{
			"name":   {member.Name},
			"email":  {member.Email},
			"status": {"active"},
		}).
		AssertRedirect(fmt.Sprintf("/admin/accounts/%d/edit", member.ID))

	client.ActingAs(&admin).
		Post(fmt.Sprintf("/admin/accounts/%d/password-reset", member.ID), nil).
		AssertRedirect(fmt.Sprintf("/admin/accounts/%d/edit", member.ID))

	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) != 1 {
		t.Fatalf("expected 1 queued password reset email, got %d", len(sent))
	}
}

func TestAdminCanCreateAndArchiveGames(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))

	// Invalid slug is rejected.
	client.ActingAs(&admin).
		From("/admin/games/create").
		Post("/admin/games", url.Values{
			"name": {"Olympia G4"},
			"slug": {"Bad Slug!"},
		}).
		AssertInvalid("slug")

	// Valid game is created.
	client.ActingAs(&admin).
		Post("/admin/games", url.Values{
			"name": {"Olympia G4"},
			"slug": {"olympia-g4"},
		}).
		AssertRedirect("/admin/games")

	game, err := model.Query[models.Game]().WhereEq("slug", "olympia-g4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Archive the game.
	client.ActingAs(&admin).
		Patch(fmt.Sprintf("/admin/games/%d", game.ID), url.Values{
			"name":   {"Olympia G4"},
			"slug":   {"olympia-g4"},
			"status": {"archived"},
		}).
		AssertRedirect(fmt.Sprintf("/admin/games/%d/edit", game.ID))

	client.Refresh(&game)
	if game.Active() || game.ArchivedAt == nil {
		t.Fatalf("expected game to be archived, got %+v", game)
	}
}

func TestAdminCanManageRolesAndGamemasters(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	user := client.Create(factories.User)
	game := client.Create(factories.Game)
	archived := client.Create(factories.Game.State(factories.ArchivedGame))

	// Grant and revoke admin.
	client.ActingAs(&admin).
		Post("/admin/roles/administrators", url.Values{"email": {user.Email}}).
		AssertRedirect("/admin/roles")

	client.Refresh(&user)
	if !user.IsAdmin {
		t.Fatal("expected user to be granted is_admin")
	}

	client.ActingAs(&admin).
		Delete(fmt.Sprintf("/admin/roles/administrators/%d", user.ID)).
		AssertRedirect("/admin/roles")

	client.Refresh(&user)
	if user.IsAdmin {
		t.Fatal("expected user admin role to be revoked")
	}

	// Cannot assign GM to an archived game.
	client.ActingAs(&admin).
		From("/admin/roles").
		Post("/admin/roles/gamemasters", url.Values{
			"game_id": {strconv.FormatInt(archived.ID, 10)},
			"email":   {user.Email},
		}).
		AssertInvalid("game_id")

	// Assign GM to active game, then revoke.
	client.ActingAs(&admin).
		Post("/admin/roles/gamemasters", url.Values{
			"game_id": {strconv.FormatInt(game.ID, 10)},
			"email":   {user.Email},
		}).
		AssertRedirect("/admin/roles")

	m, err := model.Query[models.Membership]().
		WhereEq("game_id", game.ID).
		WhereEq("user_id", user.ID).
		WhereEq("role", models.MembershipRoleGamemaster).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !m.Active() {
		t.Fatal("expected active GM membership")
	}

	client.ActingAs(&admin).
		Delete(fmt.Sprintf("/admin/roles/gamemasters/%d", m.ID)).
		AssertRedirect("/admin/roles")

	client.Refresh(&m)
	if m.Active() || m.RetiredAt == nil {
		t.Fatalf("expected GM membership to be retired, got %+v", m)
	}
}

func TestAdminCanCreateReissueAndRevokeInvitations(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))

	client.ActingAs(&admin).
		Post("/admin/invitations", url.Values{
			"email":     {"invitee@example.com"},
			"site_role": {""},
			"days":      {"7"},
		}).
		AssertRedirect("/admin/invitations")

	orig, err := model.Query[models.Invitation]().WhereEq("email", "invitee@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Reissue revokes original and creates a new pending invitation.
	client.ActingAs(&admin).
		Post(fmt.Sprintf("/admin/invitations/%d/reissue", orig.ID), nil).
		AssertRedirect("/admin/invitations")

	client.Refresh(&orig)
	if orig.RevokedAt == nil {
		t.Fatal("expected original invitation to be revoked on reissue")
	}

	client.AssertDatabaseCount("invitations", 2)

	fresh, err := model.Query[models.Invitation]().
		WhereEq("email", "invitee@example.com").
		WhereNull("revoked_at").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).
		Delete(fmt.Sprintf("/admin/invitations/%d", fresh.ID)).
		AssertRedirect("/admin/invitations")

	client.Refresh(&fresh)
	if fresh.RevokedAt == nil {
		t.Fatal("expected fresh invitation to be revoked")
	}
}

func TestAdminCanUpdateSettingsAndExportAuditCSV(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))

	client.ActingAs(&admin).
		Patch("/admin/settings", url.Values{
			"site_name":                   {"PBX Exchange"},
			"invitation_lifetime_days":    {"14"},
			"reset_lifetime_minutes":      {"30"},
			"max_upload_mb":               {"25"},
			"default_game_quota_mb":       {"2048"},
			"deleted_file_retention_days": {"60"},
		}).
		AssertRedirect("/admin/settings")

	client.AssertDatabaseHas("site_settings", db.Values{
		"id":                       1,
		"site_name":                "PBX Exchange",
		"invitation_lifetime_days": 14,
	})

	client.ActingAs(&admin).
		Get("/admin/audit/export").
		AssertOK().
		AssertSee("site.settings.update")
}
