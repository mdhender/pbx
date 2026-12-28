package feature_test

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUsersCanLoginAndLogout(t *testing.T) {
	client := tests.New(t)
	hashed, err := hash.Make(client.Context(), "secret-password")
	if err != nil {
		t.Fatal(err)
	}

	user := client.Create(factories.User, func(u *models.User) {
		u.Email = "player@example.com"
		u.Password = hashed
	})

	client.Post("/login", url.Values{
		"email":    {"player@example.com"},
		"password": {"secret-password"},
	}).AssertRedirect("/dashboard")

	client.ActingAs(&user).Get("/dashboard").AssertOK().AssertInertia("Dashboard")

	client.ActingAs(&user).Post("/logout", nil).AssertRedirect("/login")
}

func TestSuspendedUsersCannotLogin(t *testing.T) {
	client := tests.New(t)
	hashed, err := hash.Make(client.Context(), "secret-password")
	if err != nil {
		t.Fatal(err)
	}

	client.Create(factories.User.State(factories.Suspended), func(u *models.User) {
		u.Email = "suspended@example.com"
		u.Password = hashed
	})

	client.From("/login").Post("/login", url.Values{
		"email":    {"suspended@example.com"},
		"password": {"secret-password"},
	}).AssertRedirect("/login").AssertInvalid("email")
}

func TestNewUserCanAcceptAdminInvitation(t *testing.T) {
	client := tests.New(t)
	rawToken, tokenHash := models.GenerateInvitationToken()
	role := models.RoleAdministrator

	inv := models.Invitation{
		TokenHash: tokenHash,
		Email:     "newadmin@example.com",
		SiteRole:  &role,
		ExpiresAt: date.Now(client.Context()).Add(7 * 24 * time.Hour),
	}
	if err := model.Create(client.Context(), &inv); err != nil {
		t.Fatal(err)
	}

	client.Get("/invitations/accept?token=" + rawToken).
		AssertOK().
		AssertInertia("auth/AcceptInvitation").
		AssertProp("email", "newadmin@example.com").
		AssertProp("account_exists", false)

	client.Post("/invitations/accept", url.Values{
		"token":                 {rawToken},
		"name":                  {"Site Admin"},
		"password":              {"strong-pass-123"},
		"password_confirmation": {"strong-pass-123"},
	}).AssertRedirect("/dashboard")

	created, err := model.Query[models.User]().WhereEq("email", "newadmin@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !created.IsAdmin {
		t.Fatal("expected accepted admin invitation to grant is_admin")
	}

	client.AssertDatabaseHas("audit_events", db.Values{
		"action":        "invitation.accept",
		"actor_user_id": created.ID,
	})

	// Second use of the same token is rejected as gone.
	client.Get("/invitations/accept?token=" + rawToken).
		AssertStatus(http.StatusGone).
		AssertInertia("auth/InvalidLink")
}

func TestInvalidInvitationLinkReturnsGone(t *testing.T) {
	client := tests.New(t)

	client.Get("/invitations/accept?token=does-not-exist").
		AssertStatus(http.StatusGone).
		AssertInertia("auth/InvalidLink")
}
