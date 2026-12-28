package passwordresets

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.AccessAdmin()); err != nil {
		return web.Fail(err)
	}

	target, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	if target.Suspended() {
		return web.Invalid("status", "A suspended account cannot reset its password.")
	}

	if err := auth.SendResetLink[models.User](r, target.Email); err != nil {
		return web.Fail(err)
	}

	actor := models.CurrentUser(r)
	_ = models.RecordAudit(r, &actor.ID, nil, "password.reset.request", "user", &target.ID, nil)

	inertia.Flash(r, "status", "A password reset link has been emailed to the account.")

	return web.RedirectRoute("admin.accounts.edit", &target)
}
