package positions

import (
	"context"
	"net/http"
	"time"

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

const identifierPattern = `^[A-Za-z0-9][A-Za-z0-9_-]*$`

type StorePosition struct {
	Identifier  string  `json:"identifier"`
	DisplayName *string `json:"display_name"`
}

func (f *StorePosition) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Identifier, rule.Required, rule.Max(64), rule.Regex(identifierPattern)),
		rule.Field(&f.DisplayName, rule.Max(100)),
	)
}

type UpdatePosition struct {
	DisplayName *string `json:"display_name"`
	Status      string  `json:"status"`
}

func (f *UpdatePosition) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DisplayName, rule.Max(100)),
		rule.Field(&f.Status, rule.Required, rule.In(models.PositionStatusActive, models.PositionStatusRetired)),
	)
}

type AssignmentHistoryRow struct {
	ID          int64      `json:"id"`
	PlayerName  string     `json:"player_name"`
	PlayerEmail string     `json:"player_email"`
	AssignedAt  time.Time  `json:"assigned_at"`
	EndedAt     *time.Time `json:"ended_at"`
}

func Create(r *web.Request) *web.Response {
	instance, err := models.InstanceFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageInstance(&instance)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("gm/PositionCreate", inertia.Props{
		"game": instance,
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
		return web.Invalid("identifier", "This game instance is archived and cannot be changed.")
	}

	form, err := r.Validate[StorePosition]()
	if err != nil {
		return web.Fail(err)
	}

	exists, err := model.Query[models.Position]().
		WhereEq("game_instance_id", instance.ID).
		WhereEq("identifier", form.Identifier).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.Invalid("identifier", "A position with that identifier already exists in this instance.")
	}

	actor := models.CurrentUser(r)
	pos := models.Position{
		GameInstanceID: instance.ID,
		Identifier:     form.Identifier,
		DisplayName:    form.DisplayName,
		Status:         models.PositionStatusActive,
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &pos); err != nil {
			return err
		}
		return models.RecordAudit(ctx, &actor.ID, &instance.GameID, "position.create", "position", &pos.ID, nil)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "The position has been created.")

	return web.RedirectRoute("gm.players.index", &instance)
}

func Edit(r *web.Request) *web.Response {
	instance, err := models.InstanceFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageInstance(&instance)); err != nil {
		return web.Fail(err)
	}

	pos, err := model.FromRoute[models.Position](r)
	if err != nil {
		return web.Fail(err)
	}
	if pos.GameInstanceID != instance.ID {
		return web.Abort(http.StatusNotFound)
	}

	assignments, err := model.Query[models.PositionAssignment]().
		WhereEq("position_id", pos.ID).
		With("membership.user").
		OrderByDesc("assigned_at").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	history := make([]AssignmentHistoryRow, 0, len(assignments))
	for _, a := range assignments {
		row := AssignmentHistoryRow{
			ID:         a.ID,
			AssignedAt: a.AssignedAt,
			EndedAt:    a.EndedAt,
		}
		if a.Membership != nil && a.Membership.User != nil {
			row.PlayerName = a.Membership.User.Name
			row.PlayerEmail = a.Membership.User.Email
		}
		history = append(history, row)
	}

	return inertia.Render("gm/PositionEdit", inertia.Props{
		"game":     instance,
		"position": pos,
		"history":  history,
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
		return web.Invalid("status", "This game instance is archived and cannot be changed.")
	}

	pos, err := model.FromRoute[models.Position](r)
	if err != nil {
		return web.Fail(err)
	}
	if pos.GameInstanceID != instance.ID {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[UpdatePosition]()
	if err != nil {
		return web.Fail(err)
	}

	wasRetired := !pos.Active()
	wantRetired := form.Status == models.PositionStatusRetired
	actor := models.CurrentUser(r)

	err = db.Transaction(r, func(ctx context.Context) error {
		now := date.Now(ctx)
		pos.DisplayName = form.DisplayName
		pos.Status = form.Status
		if wantRetired && !wasRetired {
			pos.RetiredAt = &now
		} else if !wantRetired && wasRetired {
			pos.RetiredAt = nil
		}

		if err := model.Save(ctx, &pos); err != nil {
			return err
		}

		if wantRetired && !wasRetired {
			if _, err := db.Table("position_assignments").
				WhereEq("position_id", pos.ID).
				WhereNull("ended_at").
				Update(ctx, db.Values{"ended_at": now, "updated_at": now}); err != nil {
				return err
			}
			if _, err := db.Table("invitations").
				WhereEq("position_id", pos.ID).
				WhereNull("accepted_at").
				WhereNull("revoked_at").
				Update(ctx, db.Values{"revoked_at": now, "updated_at": now}); err != nil {
				return err
			}
			return models.RecordAudit(ctx, &actor.ID, &instance.GameID, "position.retire", "position", &pos.ID, nil)
		}
		if !wantRetired && wasRetired {
			return models.RecordAudit(ctx, &actor.ID, &instance.GameID, "position.reactivate", "position", &pos.ID, nil)
		}
		return models.RecordAudit(ctx, &actor.ID, &instance.GameID, "position.update", "position", &pos.ID, nil)
	})
	if err != nil {
		return web.Fail(err)
	}

	if wantRetired && !wasRetired {
		inertia.Flash(r, "status", "The position has been retired, its current assignment ended, and any pending invitation revoked.")
	} else {
		inertia.Flash(r, "status", "Position changes have been saved.")
	}

	return web.RedirectRoute("gm.players.index", &instance)
}
