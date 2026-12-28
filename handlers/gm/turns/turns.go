package turns

import (
	"context"
	"fmt"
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

type StoreTurn struct {
	Label      string  `json:"label"`
	DeadlineAt *string `json:"deadline_at"`
}

func (f *StoreTurn) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Label, rule.Required, rule.Max(64)),
	)
}

type UpdateTurn struct {
	Label      string  `json:"label"`
	DeadlineAt *string `json:"deadline_at"`
}

func (f *UpdateTurn) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Label, rule.Required, rule.Max(64)),
	)
}

func Index(r *web.Request) *web.Response {
	instance, err := models.InstanceFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageInstance(&instance)); err != nil {
		return web.Fail(err)
	}

	turns, err := model.Query[models.Turn]().
		WhereEq("game_instance_id", instance.ID).
		OrderByDesc("sequence").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	hasOpenTurn := false
	for _, t := range turns {
		if t.State == models.TurnStateOpen {
			hasOpenTurn = true
			break
		}
	}

	return inertia.Render("gm/turns/Index", inertia.Props{
		"game":          instance,
		"turns":         turns,
		"has_open_turn": hasOpenTurn,
	})
}

func Create(r *web.Request) *web.Response {
	instance, err := models.InstanceFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageInstance(&instance)); err != nil {
		return web.Fail(err)
	}

	nextSeq, err := models.NextTurnSequence(r, instance.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("gm/turns/Create", inertia.Props{
		"game":            instance,
		"suggested_label": fmt.Sprintf("%d", nextSeq),
	})
}

func Store(r *web.Request) *web.Response {
	instance, err := models.InstanceFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageInstance(&instance)); err != nil {
		return web.Fail(err)
	}
	if !instance.Active() {
		return web.Invalid("label", "This game instance is archived and cannot be changed.")
	}

	form, err := r.Validate[StoreTurn]()
	if err != nil {
		return web.Fail(err)
	}

	deadline, err := models.ParseDeadlineInput(form.DeadlineAt)
	if err != nil {
		return web.Invalid("deadline_at", err.Error())
	}

	actor := models.CurrentUser(r)
	var turn models.Turn
	err = db.Transaction(r, func(ctx context.Context) error {
		seq, err := models.NextTurnSequence(ctx, instance.ID)
		if err != nil {
			return err
		}
		turn = models.Turn{
			GameInstanceID: instance.ID,
			Sequence:       seq,
			Label:          form.Label,
			State:          models.TurnStateDraft,
			DeadlineAt:     deadline,
		}
		if err := model.Create(ctx, &turn); err != nil {
			return err
		}
		return models.RecordAudit(ctx, &actor.ID, &instance.GameID, "turn.create", "turn", &turn.ID, nil)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "The turn has been created as a draft.")

	return web.RedirectRoute("gm.turns.show", &instance, &turn)
}

func Show(r *web.Request) *web.Response {
	instance, err := models.InstanceFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageInstance(&instance)); err != nil {
		return web.Fail(err)
	}

	turn, err := model.FromRoute[models.Turn](r)
	if err != nil {
		return web.Fail(err)
	}
	if turn.GameInstanceID != instance.ID {
		return web.Abort(http.StatusNotFound)
	}

	hasOtherOpenTurn, err := model.Query[models.Turn]().
		WhereEq("game_instance_id", instance.ID).
		WhereEq("state", models.TurnStateOpen).
		WhereNe("id", turn.ID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}

	nextSeq, err := models.NextTurnSequence(r, instance.ID)
	if err != nil {
		return web.Fail(err)
	}

	orders, err := model.Query[models.GameFile]().
		WhereEq("game_instance_id", instance.ID).
		WhereEq("turn_id", turn.ID).
		WhereEq("category", models.FileCategoryOrder).
		WhereNull("deleted_at").
		With("position").
		OrderBy("position_id").
		OrderBy("original_name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	reports, err := model.Query[models.GameFile]().
		WhereEq("game_instance_id", instance.ID).
		WhereEq("turn_id", turn.ID).
		WhereIn("category", []string{models.FileCategoryPrivateReport, models.FileCategorySharedReport}).
		WhereNull("deleted_at").
		With("position").
		OrderBy("category").
		OrderBy("original_name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	positions, err := model.Query[models.Position]().
		WhereEq("game_instance_id", instance.ID).
		WhereEq("status", models.PositionStatusActive).
		OrderBy("identifier").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("gm/turns/Show", inertia.Props{
		"game":                instance,
		"turn":                turn,
		"has_other_open_turn": hasOtherOpenTurn,
		"next_label":          fmt.Sprintf("%d", nextSeq),
		"orders":              orders,
		"reports":             reports,
		"positions":           positions,
	})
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
		return web.Invalid("label", "This game instance is archived and cannot be changed.")
	}

	turn, err := model.FromRoute[models.Turn](r)
	if err != nil {
		return web.Fail(err)
	}
	if turn.GameInstanceID != instance.ID {
		return web.Abort(http.StatusNotFound)
	}
	if !turn.Editable() {
		return web.Invalid("label", "Only draft and open turns can be edited.")
	}

	form, err := r.Validate[UpdateTurn]()
	if err != nil {
		return web.Fail(err)
	}

	deadline, err := models.ParseDeadlineInput(form.DeadlineAt)
	if err != nil {
		return web.Invalid("deadline_at", err.Error())
	}

	actor := models.CurrentUser(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		turn.Label = form.Label
		turn.DeadlineAt = deadline
		if err := model.Save(ctx, &turn); err != nil {
			return err
		}
		return models.RecordAudit(ctx, &actor.ID, &instance.GameID, "turn.update", "turn", &turn.ID, nil)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Turn changes have been saved.")

	return web.RedirectRoute("gm.turns.show", &instance, &turn)
}
