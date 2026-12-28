package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminCanImpersonateAndStopImpersonating(t *testing.T) {
	client := tests.New(t)
	hashed, err := hash.Make(client.Context(), "admin-password")
	if err != nil {
		t.Fatal(err)
	}

	admin := client.Create(factories.User.State(factories.Admin), func(u *models.User) {
		u.Email = "admin@example.com"
		u.Password = hashed
	})
	member := client.Create(factories.User, func(u *models.User) {
		u.Name = "Regular Player"
		u.Email = "player@example.com"
	})
	otherMember := client.Create(factories.User)

	// Sign in as admin with a real session cookie.
	client.Post("/login", url.Values{
		"email":    {"admin@example.com"},
		"password": {"admin-password"},
	}).AssertRedirect("/dashboard")

	// Start impersonating the non-admin member.
	client.Post(fmt.Sprintf("/admin/accounts/%d/impersonate", member.ID), nil).
		AssertRedirect("/dashboard")

	client.AssertDatabaseHas("audit_events", db.Values{
		"action":        "account.impersonate.start",
		"actor_user_id": admin.ID,
		"subject_type":  "user",
		"subject_id":    member.ID,
	})

	// Subsequent requests run as the impersonated member with impersonator shared.
	client.Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard").
		AssertProp("auth.user.email", "player@example.com").
		AssertProp("auth.impersonator.email", "admin@example.com").
		AssertProp("auth.can.admin", false)

	// While impersonating a non-admin, admin routes and nested impersonation are forbidden.
	client.Get("/admin/accounts").AssertForbidden()
	client.Post(fmt.Sprintf("/admin/accounts/%d/impersonate", otherMember.ID), nil).AssertForbidden()

	// Stop impersonating restores the admin session.
	client.Delete("/impersonation").AssertRedirect("/admin/accounts")

	client.AssertDatabaseHas("audit_events", db.Values{
		"action":        "account.impersonate.stop",
		"actor_user_id": admin.ID,
		"subject_type":  "user",
		"subject_id":    member.ID,
	})

	client.Get("/admin/accounts").
		AssertOK().
		AssertInertia("admin/accounts/Index").
		AssertProp("auth.user.email", "admin@example.com").
		AssertProp("auth.impersonator", nil).
		AssertProp("auth.can.admin", true)
}

func TestLogoutWhileImpersonatingStopsImpersonationWithoutLoggingOutAdmin(t *testing.T) {
	client := tests.New(t)
	hashed, err := hash.Make(client.Context(), "admin-password")
	if err != nil {
		t.Fatal(err)
	}

	admin := client.Create(factories.User.State(factories.Admin), func(u *models.User) {
		u.Email = "admin@example.com"
		u.Password = hashed
	})
	member := client.Create(factories.User, func(u *models.User) {
		u.Email = "player@example.com"
	})

	client.Post("/login", url.Values{
		"email":    {"admin@example.com"},
		"password": {"admin-password"},
	}).AssertRedirect("/dashboard")

	client.Post(fmt.Sprintf("/admin/accounts/%d/impersonate", member.ID), nil).
		AssertRedirect("/dashboard")

	// Logging out while impersonating should stop impersonation rather than sign out the admin.
	client.Post("/logout", nil).AssertRedirect("/admin/accounts")

	client.AssertDatabaseHas("audit_events", db.Values{
		"action":        "account.impersonate.stop",
		"actor_user_id": admin.ID,
		"subject_type":  "user",
		"subject_id":    member.ID,
	})

	client.Get("/admin/accounts").
		AssertOK().
		AssertInertia("admin/accounts/Index").
		AssertProp("auth.user.email", "admin@example.com").
		AssertProp("auth.impersonator", nil).
		AssertProp("auth.can.admin", true)

	// A second logout (no longer impersonating) signs the admin out normally.
	client.Post("/logout", nil).AssertRedirect("/login")
	client.Get("/admin/accounts").AssertRedirect("/login")
}

func TestImpersonationAuthorizationRules(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	otherAdmin := client.Create(factories.User.State(factories.Admin))
	suspended := client.Create(factories.User.State(factories.Suspended))
	member := client.Create(factories.User)
	otherMember := client.Create(factories.User)

	// Admin cannot impersonate another admin.
	client.ActingAs(&admin).
		Post(fmt.Sprintf("/admin/accounts/%d/impersonate", otherAdmin.ID), nil).
		AssertForbidden()

	// Admin cannot impersonate self.
	client.ActingAs(&admin).
		Post(fmt.Sprintf("/admin/accounts/%d/impersonate", admin.ID), nil).
		AssertForbidden()

	// Admin cannot impersonate a suspended account.
	client.ActingAs(&admin).
		Post(fmt.Sprintf("/admin/accounts/%d/impersonate", suspended.ID), nil).
		AssertForbidden()

	// Non-admin cannot impersonate anyone.
	client.ActingAs(&member).
		Post(fmt.Sprintf("/admin/accounts/%d/impersonate", otherMember.ID), nil).
		AssertForbidden()
}
