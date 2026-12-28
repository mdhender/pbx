package assignments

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

type AssignPosition struct {
	MembershipID int64 `json:"membership_id"`
}

func (f *AssignPosition) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MembershipID, rule.Min(0)),
	)
}

func Update(r *web.Request) *web.Response {
	instance, err := models.InstanceFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageInstance(&instance)); err != nil {
		return web.Fail(err)
	}
	if !instance.Active() {
		return web.Invalid("membership_id", "This game instance is archived and cannot be changed.")
	}

	pos, err := model.FromRoute[models.Position](r)
	if err != nil {
		return web.Fail(err)
	}
	if pos.GameInstanceID != instance.ID {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[AssignPosition]()
	if err != nil {
		return web.Fail(err)
	}

	if form.MembershipID > 0 {
		if !pos.Active() {
			return web.Invalid("membership_id", "Cannot assign a retired position.")
		}

		var notFound *db.NotFoundError
		member, err := model.Query[models.Membership]().
			WhereEq("id", form.MembershipID).
			WhereEq("game_instance_id", instance.ID).
			WhereEq("role", models.MembershipRolePlayer).
			With("user").
			First(r)
		if errors.As(err, &notFound) {
			return web.Invalid("membership_id", "Select a valid player in this game.")
		}
		if err != nil {
			return web.Fail(err)
		}
		if !member.Active() {
			return web.Invalid("membership_id", "Cannot assign a position to a retired player.")
		}
		if member.User != nil && member.User.Suspended() {
			return web.Invalid("membership_id", "Cannot assign a position to a suspended account.")
		}
	}

	actor := models.CurrentUser(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		now := date.Now(ctx)

		var notFound *db.NotFoundError
		current, err := model.Query[models.PositionAssignment]().
			WhereEq("position_id", pos.ID).
			WhereNull("ended_at").
			First(ctx)
		if err != nil && !errors.As(err, &notFound) {
			return err
		}

		if err == nil {
			if current.MembershipID == form.MembershipID {
				return nil
			}
			current.EndedAt = &now
			if err := model.Save(ctx, &current); err != nil {
				return err
			}
		}

		if form.MembershipID == 0 {
			return models.RecordAudit(ctx, &actor.ID, &instance.GameID, "position.unassign", "position", &pos.ID, nil)
		}

		assignment := models.PositionAssignment{
			GameInstanceID: instance.ID,
			PositionID:     pos.ID,
			MembershipID:   form.MembershipID,
			AssignedBy:     &actor.ID,
			AssignedAt:     now,
		}
		if err := model.Create(ctx, &assignment); err != nil {
			return err
		}
		return models.RecordAudit(ctx, &actor.ID, &instance.GameID, "position.assign", "position", &pos.ID, map[string]int64{
			"membership_id": form.MembershipID,
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	if form.MembershipID == 0 {
		inertia.Flash(r, "status", "The position is now unassigned.")
	} else {
		inertia.Flash(r, "status", "Position control has been updated.")
	}

	return web.RedirectRoute("gm.players.index", &instance)
}
