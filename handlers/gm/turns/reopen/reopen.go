package reopen

import (
	"context"
	"net/http"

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

type ReopenTurn struct {
	Reason string `json:"reason"`
}

func (f *ReopenTurn) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rule.Required, rule.Max(500)),
	)
}

func Store(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}
	if !game.Active() {
		return web.Invalid("reason", "This game is archived and cannot be changed.")
	}

	turn, err := model.FromRoute[models.Turn](r)
	if err != nil {
		return web.Fail(err)
	}
	if turn.GameID != game.ID {
		return web.Abort(http.StatusNotFound)
	}
	if turn.State != models.TurnStateLocked {
		return web.Invalid("reason", "Only locked turns can be reopened.")
	}

	form, err := r.Validate[ReopenTurn]()
	if err != nil {
		return web.Fail(err)
	}

	alreadyOpen, err := model.Query[models.Turn]().
		WhereEq("game_id", game.ID).
		WhereEq("state", models.TurnStateOpen).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if alreadyOpen {
		return web.Invalid("reason", "Another turn is already open for this game.")
	}

	actor := models.CurrentUser(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		turn.State = models.TurnStateOpen
		turn.LockedAt = nil
		if err := model.Save(ctx, &turn); err != nil {
			return err
		}
		return models.RecordAudit(ctx, &actor.ID, &game.ID, "turn.reopen", "turn", &turn.ID, map[string]string{
			"reason": form.Reason,
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "The turn has been reopened. This action was recorded in the audit log.")

	return web.RedirectRoute("gm.turns.show", &game, &turn)
}
