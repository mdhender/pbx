package lock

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
		return web.Invalid("turn", "This game instance is archived and cannot be changed.")
	}

	turn, err := model.FromRoute[models.Turn](r)
	if err != nil {
		return web.Fail(err)
	}
	if turn.GameInstanceID != instance.ID {
		return web.Abort(http.StatusNotFound)
	}
	if turn.State != models.TurnStateOpen {
		return web.Invalid("turn", "Only open turns can be locked.")
	}

	actor := models.CurrentUser(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		now := date.Now(ctx)
		turn.State = models.TurnStateLocked
		turn.LockedAt = &now
		if err := model.Save(ctx, &turn); err != nil {
			return err
		}
		if _, err := db.Table("game_files").
			WhereEq("turn_id", turn.ID).
			WhereEq("category", models.FileCategoryOrder).
			WhereNull("deleted_at").
			Update(ctx, db.Values{"present_at_lock": true, "updated_at": now}); err != nil {
			return err
		}
		return models.RecordAudit(ctx, &actor.ID, &instance.GameID, "turn.lock", "turn", &turn.ID, nil)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "The turn has been locked. Player orders are now frozen.")

	return web.RedirectRoute("gm.turns.show", &instance, &turn)
}
