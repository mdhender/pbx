package games

import (
	"context"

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

const slugPattern = `^[a-z0-9]+(?:-[a-z0-9]+)*$`

type StoreGame struct {
	Name string `json:"name"`
	Slug string `json:"slug" transform:"lowercase"`
}

func (StoreGame) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.AccessAdmin())
}

func (f *StoreGame) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Slug, rule.Required, rule.Max(64), rule.Regex(slugPattern), model.Unique[models.Game]()),
	)
}

type UpdateGame struct {
	Name   string `json:"name"`
	Slug   string `json:"slug" transform:"lowercase"`
	Status string `json:"status"`
}

func (UpdateGame) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.AccessAdmin())
}

func (f *UpdateGame) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Slug, rule.Required, rule.Max(64), rule.Regex(slugPattern)),
		rule.Field(&f.Status, rule.Required, rule.In(models.GameStatusActive, models.GameStatusArchived)),
	)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.AccessAdmin()); err != nil {
		return web.Fail(err)
	}

	games, err := model.Query[models.Game]().
		With("instances").
		OrderBy("status").
		OrderBy("name").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/games/Index", inertia.Props{
		"games": games,
	})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.AccessAdmin()); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/games/Create", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreGame]()
	if err != nil {
		return web.Fail(err)
	}

	actor := models.CurrentUser(r)
	game := models.Game{
		Name:   form.Name,
		Slug:   form.Slug,
		Status: models.GameStatusActive,
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &game); err != nil {
			return err
		}
		return models.RecordAudit(ctx, &actor.ID, &game.ID, "game.create", "game", &game.ID, nil)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "The game has been created.")

	return web.RedirectRoute("admin.games.index")
}

func Edit(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.AccessAdmin()); err != nil {
		return web.Fail(err)
	}

	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/games/Edit", inertia.Props{
		"game": game,
	})
}

func Update(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateGame]()
	if err != nil {
		return web.Fail(err)
	}

	if form.Slug != game.Slug {
		exists, err := model.Query[models.Game]().
			WhereEq("slug", form.Slug).
			WhereNe("id", game.ID).
			Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if exists {
			return web.Invalid("slug", "A game with that slug already exists.")
		}
	}

	wasArchived := !game.Active()
	wantArchived := form.Status == models.GameStatusArchived
	actor := models.CurrentUser(r)

	err = db.Transaction(r, func(ctx context.Context) error {
		now := date.Now(ctx)
		game.Name = form.Name
		game.Slug = form.Slug
		game.Status = form.Status
		if wantArchived && !wasArchived {
			game.ArchivedAt = &now
		} else if !wantArchived && wasArchived {
			game.ArchivedAt = nil
		}

		if err := model.Save(ctx, &game); err != nil {
			return err
		}

		action := "game.update"
		if wantArchived && !wasArchived {
			action = "game.archive"
		} else if !wantArchived && wasArchived {
			action = "game.reactivate"
		}
		return models.RecordAudit(ctx, &actor.ID, &game.ID, action, "game", &game.ID, nil)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Game changes have been saved.")

	return web.RedirectRoute("admin.games.edit", &game)
}
