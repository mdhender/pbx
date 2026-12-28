package gamemasters

import (
	"context"
	"errors"
	"net/http"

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

type AssignGM struct {
	GameID int64  `json:"game_id"`
	Email  string `json:"email" transform:"lowercase"`
}

func (AssignGM) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.AccessAdmin())
}

func (f *AssignGM) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.GameID, rule.Required, rule.Min(1)),
		rule.Field(&f.Email, rule.Required, rule.Email),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[AssignGM]()
	if err != nil {
		return web.Fail(err)
	}

	var notFound *db.NotFoundError
	game, err := model.Find[models.Game](r, form.GameID)
	if errors.As(err, &notFound) {
		return web.Invalid("game_id", "The selected game does not exist.")
	}
	if err != nil {
		return web.Fail(err)
	}
	if !game.Active() {
		return web.Invalid("game_id", "Cannot assign a gamemaster to an archived game.")
	}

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

	existing, err := model.Query[models.Membership]().
		WhereEq("game_id", game.ID).
		WhereEq("user_id", target.ID).
		WhereEq("role", models.MembershipRoleGamemaster).
		First(r)
	if err != nil && !errors.As(err, &notFound) {
		return web.Fail(err)
	}
	if err == nil && existing.Active() {
		return web.Invalid("email", "That account is already a gamemaster for this game.")
	}

	actor := models.CurrentUser(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		if existing.ID != 0 {
			existing.Status = models.MembershipStatusActive
			existing.RetiredAt = nil
			if err := model.Save(ctx, &existing); err != nil {
				return err
			}
		} else {
			m := models.Membership{
				GameID: game.ID,
				UserID: target.ID,
				Role:   models.MembershipRoleGamemaster,
				Status: models.MembershipStatusActive,
			}
			if err := model.Create(ctx, &m); err != nil {
				return err
			}
		}
		return models.RecordAudit(ctx, &actor.ID, &game.ID, "role.gm.assign", "user", &target.ID, nil)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Gamemaster assigned.")

	return web.RedirectRoute("admin.roles.index")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.AccessAdmin()); err != nil {
		return web.Fail(err)
	}

	membership, err := model.FromRoute[models.Membership](r)
	if err != nil {
		return web.Fail(err)
	}
	if membership.Role != models.MembershipRoleGamemaster || !membership.Active() {
		return web.Abort(http.StatusNotFound)
	}

	actor := models.CurrentUser(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		now := date.Now(ctx)
		membership.Status = models.MembershipStatusRetired
		membership.RetiredAt = &now
		if err := model.Save(ctx, &membership); err != nil {
			return err
		}
		return models.RecordAudit(ctx, &actor.ID, &membership.GameID, "role.gm.revoke", "user", &membership.UserID, nil)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Gamemaster role revoked.")

	return web.RedirectRoute("admin.roles.index")
}
