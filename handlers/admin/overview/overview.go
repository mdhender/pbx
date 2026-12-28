package overview

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.AccessAdmin()); err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)

	activeAccounts, err := model.Query[models.User]().WhereNull("suspended_at").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	suspendedAccounts, err := model.Query[models.User]().WhereNotNull("suspended_at").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	activeGames, err := model.Query[models.Game]().WhereEq("status", models.GameStatusActive).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	archivedGames, err := model.Query[models.Game]().WhereEq("status", models.GameStatusArchived).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	pendingInvitations, err := model.Query[models.Invitation]().
		WhereNull("accepted_at").
		WhereNull("revoked_at").
		WhereGt("expires_at", now).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}
	recentEvents, err := model.Query[models.AuditEvent]().
		OrderByDesc("occurred_at").
		OrderByDesc("id").
		Limit(10).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/Overview", inertia.Props{
		"stats": map[string]int{
			"active_accounts":     activeAccounts,
			"suspended_accounts":  suspendedAccounts,
			"active_games":        activeGames,
			"archived_games":      archivedGames,
			"pending_invitations": pendingInvitations,
		},
		"recent_events": recentEvents,
	})
}
