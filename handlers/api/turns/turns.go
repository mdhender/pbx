package turns

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

type CreateTurn struct {
	Label      string  `json:"label"`
	DeadlineAt *string `json:"deadline_at"`
}

func (f *CreateTurn) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Label, rule.Required, rule.Max(64)),
	)
}

type ReopenTurn struct {
	Reason string `json:"reason"`
}

func (f *ReopenTurn) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rule.Required, rule.Max(500)),
	)
}

type PublishTurn struct {
	OpenNext       bool    `json:"open_next"`
	NextLabel      *string `json:"next_label"`
	NextDeadlineAt *string `json:"next_deadline_at"`
}

func (f *PublishTurn) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.NextLabel, rule.Max(64)),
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

	return web.JSON(map[string]any{"data": turns})
}

func Show(r *web.Request) *web.Response {
	_, turn, resp := loadInstanceAndTurn(r)
	if resp != nil {
		return resp
	}
	return web.JSON(map[string]any{"data": turn})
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
		return web.Invalid("game", "This game instance is archived and cannot be changed.")
	}

	form, err := r.Validate[CreateTurn]()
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

	return web.JSON(map[string]any{"data": turn}).WithStatus(http.StatusCreated)
}

func Open(r *web.Request) *web.Response {
	instance, turn, resp := loadInstanceAndTurn(r)
	if resp != nil {
		return resp
	}
	if !instance.Active() {
		return web.Invalid("game", "This game instance is archived and cannot be changed.")
	}
	if turn.State != models.TurnStateDraft {
		return web.Invalid("state", "Only draft turns can be opened.")
	}

	alreadyOpen, err := model.Query[models.Turn]().
		WhereEq("game_instance_id", instance.ID).
		WhereEq("state", models.TurnStateOpen).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if alreadyOpen {
		return web.Invalid("state", "Another turn is already open for this instance.")
	}

	actor := models.CurrentUser(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		now := date.Now(ctx)
		turn.State = models.TurnStateOpen
		turn.OpenedAt = &now
		if err := model.Save(ctx, &turn); err != nil {
			return err
		}
		return models.RecordAudit(ctx, &actor.ID, &instance.GameID, "turn.open", "turn", &turn.ID, nil)
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": turn})
}

func Lock(r *web.Request) *web.Response {
	instance, turn, resp := loadInstanceAndTurn(r)
	if resp != nil {
		return resp
	}
	if !instance.Active() {
		return web.Invalid("game", "This game instance is archived and cannot be changed.")
	}
	if turn.State != models.TurnStateOpen {
		return web.Invalid("state", "Only open turns can be locked.")
	}

	actor := models.CurrentUser(r)
	err := db.Transaction(r, func(ctx context.Context) error {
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

	return web.JSON(map[string]any{"data": turn})
}

func Reopen(r *web.Request) *web.Response {
	instance, turn, resp := loadInstanceAndTurn(r)
	if resp != nil {
		return resp
	}
	if !instance.Active() {
		return web.Invalid("game", "This game instance is archived and cannot be changed.")
	}
	if turn.State != models.TurnStateLocked {
		return web.Invalid("state", "Only locked turns can be reopened.")
	}

	form, err := r.Validate[ReopenTurn]()
	if err != nil {
		return web.Fail(err)
	}

	alreadyOpen, err := model.Query[models.Turn]().
		WhereEq("game_instance_id", instance.ID).
		WhereEq("state", models.TurnStateOpen).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if alreadyOpen {
		return web.Invalid("state", "Another turn is already open for this instance.")
	}

	actor := models.CurrentUser(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		turn.State = models.TurnStateOpen
		turn.LockedAt = nil
		if err := model.Save(ctx, &turn); err != nil {
			return err
		}
		return models.RecordAudit(ctx, &actor.ID, &instance.GameID, "turn.reopen", "turn", &turn.ID, map[string]string{
			"reason": form.Reason,
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": turn})
}

func Publish(r *web.Request) *web.Response {
	instance, turn, resp := loadInstanceAndTurn(r)
	if resp != nil {
		return resp
	}
	if !instance.Active() {
		return web.Invalid("game", "This game instance is archived and cannot be changed.")
	}
	if turn.State != models.TurnStateLocked {
		return web.Invalid("state", "Only locked turns can be published.")
	}

	form, err := r.Validate[PublishTurn]()
	if err != nil {
		return web.Fail(err)
	}
	nextDeadline, err := models.ParseDeadlineInput(form.NextDeadlineAt)
	if err != nil {
		return web.Invalid("next_deadline_at", err.Error())
	}

	if form.OpenNext {
		alreadyOpen, err := model.Query[models.Turn]().
			WhereEq("game_instance_id", instance.ID).
			WhereEq("state", models.TurnStateOpen).
			Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if alreadyOpen {
			return web.Invalid("open_next", "Another turn is already open for this instance.")
		}
	}

	actor := models.CurrentUser(r)
	var nextTurn *models.Turn
	err = db.Transaction(r, func(ctx context.Context) error {
		now := date.Now(ctx)
		turn.State = models.TurnStatePublished
		turn.PublishedAt = &now
		if err := model.Save(ctx, &turn); err != nil {
			return err
		}
		if _, err := db.Table("game_files").
			WhereEq("turn_id", turn.ID).
			WhereIn("category", []string{models.FileCategoryPrivateReport, models.FileCategorySharedReport}).
			WhereNull("deleted_at").
			WhereNull("published_at").
			Update(ctx, db.Values{"published_at": now, "updated_at": now}); err != nil {
			return err
		}
		if err := models.RecordAudit(ctx, &actor.ID, &instance.GameID, "turn.publish", "turn", &turn.ID, nil); err != nil {
			return err
		}

		if form.OpenNext {
			seq, err := models.NextTurnSequence(ctx, instance.ID)
			if err != nil {
				return err
			}
			label := fmt.Sprintf("%d", seq)
			if form.NextLabel != nil && strings.TrimSpace(*form.NextLabel) != "" {
				label = strings.TrimSpace(*form.NextLabel)
			}
			created := models.Turn{
				GameInstanceID: instance.ID,
				Sequence:       seq,
				Label:          label,
				State:          models.TurnStateOpen,
				DeadlineAt:     nextDeadline,
				OpenedAt:       &now,
			}
			if err := model.Create(ctx, &created); err != nil {
				return err
			}
			nextTurn = &created
		}
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	payload := map[string]any{"data": turn}
	if nextTurn != nil {
		payload["next_turn"] = nextTurn
	}
	return web.JSON(payload)
}

func Archive(r *web.Request) *web.Response {
	instance, turn, resp := loadInstanceAndTurn(r)
	if resp != nil {
		return resp
	}
	if !instance.Active() {
		return web.Invalid("game", "This game instance is archived and cannot be changed.")
	}
	if turn.State != models.TurnStatePublished {
		return web.Invalid("state", "Only published turns can be archived.")
	}

	actor := models.CurrentUser(r)
	err := db.Transaction(r, func(ctx context.Context) error {
		now := date.Now(ctx)
		turn.State = models.TurnStateArchived
		turn.ArchivedAt = &now
		if err := model.Save(ctx, &turn); err != nil {
			return err
		}
		return models.RecordAudit(ctx, &actor.ID, &instance.GameID, "turn.archive", "turn", &turn.ID, nil)
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": turn})
}

func loadInstanceAndTurn(r *web.Request) (models.GameInstance, models.Turn, *web.Response) {
	instance, err := models.InstanceFromRoute(r)
	if err != nil {
		return models.GameInstance{}, models.Turn{}, web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageInstance(&instance)); err != nil {
		return models.GameInstance{}, models.Turn{}, web.Fail(err)
	}
	turn, err := model.FromRoute[models.Turn](r)
	if err != nil {
		return models.GameInstance{}, models.Turn{}, web.Fail(err)
	}
	if turn.GameInstanceID != instance.ID {
		return models.GameInstance{}, models.Turn{}, web.Abort(http.StatusNotFound)
	}
	return instance, turn, nil
}
