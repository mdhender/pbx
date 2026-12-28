package retirements

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

func Store(r *web.Request) *web.Response {
	instance, err := models.InstanceFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageInstance(&instance)); err != nil {
		return web.Fail(err)
	}
	if !instance.Active() {
		return web.Invalid("membership", "This game instance is archived and cannot be changed.")
	}

	membership, err := model.FromRoute[models.Membership](r)
	if err != nil {
		return web.Fail(err)
	}
	if membership.GameInstanceID == nil || *membership.GameInstanceID != instance.ID || membership.Role != models.MembershipRolePlayer {
		return web.Abort(http.StatusNotFound)
	}

	if !membership.Active() {
		return web.RedirectRoute("gm.players.index", &instance)
	}

	actor := models.CurrentUser(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		now := date.Now(ctx)
		membership.Status = models.MembershipStatusRetired
		membership.RetiredAt = &now
		if err := model.Save(ctx, &membership); err != nil {
			return err
		}
		if _, err := db.Table("position_assignments").
			WhereEq("membership_id", membership.ID).
			WhereNull("ended_at").
			Update(ctx, db.Values{"ended_at": now, "updated_at": now}); err != nil {
			return err
		}
		return models.RecordAudit(ctx, &actor.ID, &instance.GameID, "membership.retire", "membership", &membership.ID, nil)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "The player has been retired. Their current position assignments were ended, and their history remains read-only.")

	return web.RedirectRoute("gm.players.index", &instance)
}

func Destroy(r *web.Request) *web.Response {
	instance, err := models.InstanceFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageInstance(&instance)); err != nil {
		return web.Fail(err)
	}
	if !instance.Active() {
		return web.Invalid("membership", "This game instance is archived and cannot be changed.")
	}

	membership, err := model.FromRoute[models.Membership](r)
	if err != nil {
		return web.Fail(err)
	}
	if membership.GameInstanceID == nil || *membership.GameInstanceID != instance.ID || membership.Role != models.MembershipRolePlayer {
		return web.Abort(http.StatusNotFound)
	}

	user, err := model.Find[models.User](r, membership.UserID)
	if err != nil {
		return web.Fail(err)
	}
	if user.Suspended() {
		return web.Invalid("membership", "Cannot reactivate a player whose account is suspended.")
	}

	if membership.Active() {
		return web.RedirectRoute("gm.players.index", &instance)
	}

	actor := models.CurrentUser(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		membership.Status = models.MembershipStatusActive
		membership.RetiredAt = nil
		if err := model.Save(ctx, &membership); err != nil {
			return err
		}
		return models.RecordAudit(ctx, &actor.ID, &instance.GameID, "membership.reactivate", "membership", &membership.ID, nil)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "The player membership has been reactivated.")

	return web.RedirectRoute("gm.players.index", &instance)
}
