package publish

import (
	"context"
	"fmt"
	"net/http"
	"strings"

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
	if turn.State != models.TurnStateLocked {
		return web.Invalid("turn", "Only locked turns can be published.")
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
			if err := models.RecordAudit(ctx, &actor.ID, &instance.GameID, "turn.create", "turn", &created.ID, nil); err != nil {
				return err
			}
			if err := models.RecordAudit(ctx, &actor.ID, &instance.GameID, "turn.open", "turn", &created.ID, nil); err != nil {
				return err
			}
			nextTurn = &created
		}
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	if nextTurn != nil {
		inertia.Flash(r, "status", "Turn results have been published and the next turn is now open.")
		return web.RedirectRoute("gm.turns.show", &instance, nextTurn)
	}

	inertia.Flash(r, "status", "Turn results have been published.")
	return web.RedirectRoute("gm.turns.show", &instance, &turn)
}
