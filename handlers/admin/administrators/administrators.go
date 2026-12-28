package administrators

import (
	"context"
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

type GrantAdmin struct {
	Email string `json:"email" transform:"lowercase"`
}

func (GrantAdmin) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.AccessAdmin())
}

func (f *GrantAdmin) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[GrantAdmin]()
	if err != nil {
		return web.Fail(err)
	}

	var notFound *db.NotFoundError
	target, err := model.Query[models.User]().WhereEq("email", form.Email).First(r)
	if errors.As(err, &notFound) {
		return web.Invalid("email", "No account exists with that email address.")
	}
	if err != nil {
		return web.Fail(err)
	}
	if target.Suspended() {
		return web.Invalid("email", "Cannot assign a role to a suspended account.")
	}
	if target.IsAdmin {
		return web.Invalid("email", "That account is already a site administrator.")
	}

	actor := models.CurrentUser(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		target.IsAdmin = true
		if err := model.Save(ctx, &target); err != nil {
			return err
		}
		return models.RecordAudit(ctx, &actor.ID, nil, "role.admin.grant", "user", &target.ID, nil)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Site administrator role granted.")

	return web.RedirectRoute("admin.roles.index")
}

func Destroy(r *web.Request) *web.Response {
	target, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.RevokeAdmin(&target)); err != nil {
		return web.Fail(err)
	}

	actor := models.CurrentUser(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		target.IsAdmin = false
		if err := model.Save(ctx, &target); err != nil {
			return err
		}
		return models.RecordAudit(ctx, &actor.ID, nil, "role.admin.revoke", "user", &target.ID, nil)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Site administrator role revoked.")

	return web.RedirectRoute("admin.roles.index")
}
