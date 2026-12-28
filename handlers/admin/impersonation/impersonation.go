package impersonation

import (
	"fmt"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

const sessionKey = "impersonator_id"

// Active reports whether the current session is impersonating another user.
func Active(r *web.Request) bool {
	_, ok := impersonatorID(r)
	return ok
}

// Impersonator returns the original administrator for an active impersonation
// session, or nil if the session is not impersonating.
func Impersonator(r *web.Request) *models.User {
	id, ok := impersonatorID(r)
	if !ok {
		return nil
	}

	admin, err := model.Query[models.User]().
		WhereEq("is_admin", true).
		WhereNull("suspended_at").
		Find(r, id)
	if err != nil {
		return nil
	}

	return &admin
}

func impersonatorID(r *web.Request) (int64, bool) {
	raw, ok := r.Session().Get(sessionKey).(string)
	if !ok || raw == "" {
		return 0, false
	}

	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}

	return id, true
}

func Store(r *web.Request) *web.Response {
	target, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ImpersonateUser(&target)); err != nil {
		return web.Fail(err)
	}

	admin := models.CurrentUser(r)

	if err := auth.Login(r, &target, false); err != nil {
		return web.Fail(err)
	}

	r.Session().Put(sessionKey, strconv.FormatInt(admin.ID, 10))
	_ = models.RecordAudit(r, &admin.ID, nil, "account.impersonate.start", "user", &target.ID, nil)

	inertia.ClearHistory(r)
	inertia.Flash(r, "status", fmt.Sprintf("You are now impersonating %s.", target.Name))

	return web.RedirectRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	adminID, ok := impersonatorID(r)
	if !ok {
		return web.RedirectRoute("dashboard")
	}

	impersonated := models.CurrentUser(r)
	r.Session().Forget(sessionKey)

	admin, err := model.Query[models.User]().
		WhereEq("is_admin", true).
		WhereNull("suspended_at").
		Find(r, adminID)
	if err != nil {
		// Original admin was suspended or demoted while impersonating.
		if logoutErr := auth.LogoutCurrentDevice(r); logoutErr != nil {
			return web.Fail(logoutErr)
		}
		inertia.ClearHistory(r)
		inertia.Flash(r, "status", "Your session has ended.")
		return web.RedirectRoute("login")
	}

	if err := auth.Login(r, &admin, false); err != nil {
		return web.Fail(err)
	}

	var targetID *int64
	if impersonated != nil {
		id := impersonated.ID
		targetID = &id
	}
	_ = models.RecordAudit(r, &admin.ID, nil, "account.impersonate.stop", "user", targetID, nil)

	inertia.ClearHistory(r)
	inertia.Flash(r, "status", fmt.Sprintf("Stopped impersonating. You are signed in as %s.", admin.Name))

	return web.RedirectRoute("admin.accounts.index")
}
