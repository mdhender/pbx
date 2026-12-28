package settings

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

type UpdateGameSettings struct {
	AcceptLateOrders bool `json:"accept_late_orders"`
}

func Edit(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("gm/Settings", inertia.Props{
		"game": game,
	})
}

func Update(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}
	if !game.Active() {
		return web.Invalid("accept_late_orders", "This game is archived and cannot be changed.")
	}

	form, err := r.Bind[UpdateGameSettings]()
	if err != nil {
		return web.Fail(err)
	}

	actor := models.CurrentUser(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		game.AcceptLateOrders = form.AcceptLateOrders
		if err := model.Save(ctx, &game); err != nil {
			return err
		}
		return models.RecordAudit(ctx, &actor.ID, &game.ID, "game.settings.update", "game", &game.ID, map[string]bool{
			"accept_late_orders": form.AcceptLateOrders,
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Game settings have been saved.")

	return web.RedirectRoute("gm.settings.edit", &game)
}
