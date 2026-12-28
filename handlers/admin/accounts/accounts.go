package accounts

import (
	"context"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

type FilterQuery struct {
	Search string `query:"q"`
	Status string `query:"status"`
}

type UpdateAccount struct {
	Name   string `json:"name"`
	Email  string `json:"email" transform:"lowercase"`
	Status string `json:"status"`
}

func (UpdateAccount) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.AccessAdmin())
}

func (f *UpdateAccount) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(80)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(254)),
		rule.Field(&f.Status, rule.Required, rule.In("active", "suspended")),
	)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.AccessAdmin()); err != nil {
		return web.Fail(err)
	}

	filters, err := r.Query[FilterQuery]()
	if err != nil {
		return web.Fail(err)
	}

	q := model.Query[models.User]()
	if s := strings.TrimSpace(filters.Search); s != "" {
		like := "%" + s + "%"
		q = q.WhereGroup(func(g *model.Builder[models.User]) *model.Builder[models.User] {
			return g.Where("name", "LIKE", like).OrWhere("email", "LIKE", like)
		})
	}
	switch filters.Status {
	case "active":
		q = q.WhereNull("suspended_at")
	case "suspended":
		q = q.WhereNotNull("suspended_at")
	}

	users, err := q.OrderBy("email").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/accounts/Index", inertia.Props{
		"users":   users,
		"filters": filters,
	})
}

func Edit(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.AccessAdmin()); err != nil {
		return web.Fail(err)
	}

	target, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/accounts/Edit", inertia.Props{
		"account":         target,
		"can.suspend":     policies.SuspendUser(&target).Allowed,
		"can.impersonate": policies.ImpersonateUser(&target).Allowed,
	})
}

func Update(r *web.Request) *web.Response {
	target, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateAccount]()
	if err != nil {
		return web.Fail(err)
	}

	if form.Email != target.Email {
		exists, err := model.Query[models.User]().
			WhereEq("email", form.Email).
			WhereNe("id", target.ID).
			Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if exists {
			return web.Invalid("email", "An account with that email address already exists.")
		}
	}

	wantSuspended := form.Status == "suspended"
	wasSuspended := target.Suspended()

	if wantSuspended && !wasSuspended {
		if err := auth.Authorize(r, policies.SuspendUser(&target)); err != nil {
			return web.Fail(err)
		}
	}

	actor := models.CurrentUser(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		now := date.Now(ctx)
		target.Name = form.Name
		target.Email = form.Email
		if wantSuspended && !wasSuspended {
			target.SuspendedAt = &now
		} else if !wantSuspended && wasSuspended {
			target.SuspendedAt = nil
		}

		if err := model.Save(ctx, &target); err != nil {
			return err
		}

		if wantSuspended && !wasSuspended {
			if _, err := db.Table("sessions").WhereEq("user_id", target.ID).Delete(ctx); err != nil {
				return err
			}
			return models.RecordAudit(ctx, &actor.ID, nil, "account.suspend", "user", &target.ID, nil)
		}
		if !wantSuspended && wasSuspended {
			return models.RecordAudit(ctx, &actor.ID, nil, "account.reactivate", "user", &target.ID, nil)
		}
		return models.RecordAudit(ctx, &actor.ID, nil, "account.update", "user", &target.ID, nil)
	})
	if err != nil {
		return web.Fail(err)
	}

	if wantSuspended && !wasSuspended {
		inertia.Flash(r, "status", "The account has been suspended and its active sessions have been signed out.")
	} else {
		inertia.Flash(r, "status", "Account changes have been saved.")
	}

	return web.RedirectRoute("admin.accounts.edit", &target)
}
