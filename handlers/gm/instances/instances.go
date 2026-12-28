package instances

import (
	"context"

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

const slugPattern = `^[a-z0-9]+(?:-[a-z0-9]+)*$`

type StoreInstance struct {
	Name string `json:"name"`
	Slug string `json:"slug" transform:"lowercase"`
}

func (f *StoreInstance) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Slug, rule.Required, rule.Max(64), rule.Regex(slugPattern)),
	)
}

func Create(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("gm/instances/Create", inertia.Props{
		"game": game,
	})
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
		return web.Invalid("name", "Cannot create instances for an archived game.")
	}

	form, err := r.Validate[StoreInstance]()
	if err != nil {
		return web.Fail(err)
	}

	exists, err := model.Query[models.GameInstance]().
		WhereEq("game_id", game.ID).
		WhereEq("slug", form.Slug).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.Invalid("slug", "An instance with that slug already exists for this game.")
	}

	actor := models.CurrentUser(r)
	instance := models.GameInstance{
		GameID: game.ID,
		Name:   form.Name,
		Slug:   form.Slug,
		Status: models.GameStatusActive,
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &instance); err != nil {
			return err
		}
		return models.RecordAudit(ctx, &actor.ID, &game.ID, "instance.create", "game_instance", &instance.ID, nil)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Game instance created.")

	return web.RedirectRoute("gm.dashboard", &instance)
}
