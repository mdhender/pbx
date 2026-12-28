package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"

	"app/database/factories"
	"app/models"
	"app/policies"
	"app/tests"
)

func TestUserCanUpdateProfileAndPassword(t *testing.T) {
	client := tests.New(t)
	hashed, err := hash.Make(client.Context(), "old-password-123")
	if err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User, func(u *models.User) {
		u.Password = hashed
	})

	client.ActingAs(&user).
		From("/account").
		Patch("/account", url.Values{"name": {"Updated Name"}}).
		AssertRedirect("/account")

	client.Refresh(&user)
	if user.Name != "Updated Name" {
		t.Fatalf("expected Updated Name, got %q", user.Name)
	}

	client.ActingAs(&user).
		From("/account/password").
		Put("/account/password", url.Values{
			"current_password":      {"old-password-123"},
			"password":              {"new-password-456"},
			"password_confirmation": {"new-password-456"},
		}).
		AssertRedirect("/account/password")

	client.AssertDatabaseHas("audit_events", db.Values{
		"action":        "password.change",
		"actor_user_id": user.ID,
	})
}

func TestUserCanCreateAndRevokeAPITokens(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&user).
		From("/account/tokens").
		Post("/account/tokens", url.Values{
			"name":            {"Turn Runner"},
			"expires_in_days": {"30"},
		}).
		AssertRedirect("/account/tokens")

	tokens, err := auth.Tokens(client.Context(), &user)
	if err != nil {
		t.Fatal(err)
	}
	if len(tokens) != 1 || tokens[0].Name != "Turn Runner" {
		t.Fatalf("expected 1 token named Turn Runner, got %+v", tokens)
	}

	// Another user cannot revoke this token.
	client.ActingAs(&other).
		Delete(fmt.Sprintf("/account/tokens/%d", tokens[0].ID)).
		AssertNotFound()

	// Owner can revoke it.
	client.ActingAs(&user).
		From("/account/tokens").
		Delete(fmt.Sprintf("/account/tokens/%d", tokens[0].ID)).
		AssertRedirect("/account/tokens")

	remaining, err := auth.Tokens(client.Context(), &user)
	if err != nil {
		t.Fatal(err)
	}
	if len(remaining) != 0 {
		t.Fatalf("expected 0 tokens after revocation, got %d", len(remaining))
	}
}

func TestAdminPoliciesEnforceLastAdminAndNoSelfRevoke(t *testing.T) {
	client := tests.New(t)
	admin1 := client.Create(factories.User.State(factories.Admin))
	member := client.Create(factories.User)

	// Cannot suspend or revoke self.
	if err := policies.SuspendUser(&admin1)(client.Context(), &admin1); err == nil {
		t.Fatal("expected self-suspend to be denied")
	}
	if err := policies.RevokeAdmin(&admin1)(client.Context(), &admin1); err == nil {
		t.Fatal("expected self-revoke to be denied")
	}

	// Non-admin cannot access admin.
	if err := policies.AccessAdmin()(client.Context(), &member); err == nil {
		t.Fatal("expected non-admin AccessAdmin to be denied")
	}

	// Second admin allows revoking/suspending admin1.
	admin2 := client.Create(factories.User.State(factories.Admin))
	if err := policies.RevokeAdmin(&admin1)(client.Context(), &admin2); err != nil {
		t.Fatalf("expected admin2 to be allowed to revoke admin1, got %v", err)
	}
}
