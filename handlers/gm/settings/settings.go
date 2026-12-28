package settings

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

type UpdateInstanceSettings struct {
	AcceptLateOrders bool   `json:"accept_late_orders"`
	Status           string `json:"status"`
}

func Edit(r *web.Request) *web.Response {
	instance, err := models.InstanceFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageInstance(&instance)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("gm/Settings", inertia.Props{
		"game": instance,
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

	form, err := r.Bind[UpdateInstanceSettings]()
	if err != nil {
		return web.Fail(err)
	}

	wantStatus := instance.Status
	if form.Status == models.GameStatusActive || form.Status == models.GameStatusArchived {
		wantStatus = form.Status
	}

	if !instance.Active() && wantStatus != models.GameStatusActive {
		return web.Invalid("accept_late_orders", "This game instance is archived and cannot be changed.")
	}

	wasArchived := !instance.Active()
	wantArchived := wantStatus == models.GameStatusArchived
	actor := models.CurrentUser(r)

	err = db.Transaction(r, func(ctx context.Context) error {
		now := date.Now(ctx)
		instance.AcceptLateOrders = form.AcceptLateOrders
		instance.Status = wantStatus
		if wantArchived && !wasArchived {
			instance.ArchivedAt = &now
		} else if !wantArchived && wasArchived {
			instance.ArchivedAt = nil
		}
		if err := model.Save(ctx, &instance); err != nil {
			return err
		}
		return models.RecordAudit(ctx, &actor.ID, &instance.GameID, "instance.settings.update", "game_instance", &instance.ID, map[string]any{
			"accept_late_orders": form.AcceptLateOrders,
			"status":             wantStatus,
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Instance settings have been saved.")

	return web.RedirectRoute("gm.settings.edit", &instance)
}
