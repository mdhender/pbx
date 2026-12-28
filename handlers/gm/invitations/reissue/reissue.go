package reissue

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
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
		return web.Invalid("invitation", "This game instance is archived and cannot be changed.")
	}

	orig, err := model.FromRoute[models.Invitation](r)
	if err != nil {
		return web.Fail(err)
	}
	if orig.GameInstanceID == nil || *orig.GameInstanceID != instance.ID {
		return web.Abort(http.StatusNotFound)
	}
	if orig.AcceptedAt != nil {
		return web.Invalid("invitation", "An accepted invitation cannot be reissued.")
	}

	if orig.PositionID != nil {
		pos, err := model.Find[models.Position](r, *orig.PositionID)
		if err != nil {
			return web.Fail(err)
		}
		if !pos.Active() {
			return web.Invalid("invitation", "The position in this invitation has been retired.")
		}
		taken, err := model.Query[models.PositionAssignment]().
			WhereEq("position_id", pos.ID).
			WhereNull("ended_at").
			Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if taken {
			return web.Invalid("invitation", "The position in this invitation is already controlled by a player.")
		}
	}

	settings, _ := models.CurrentSiteSettings(r)
	rawToken, tokenHash := models.GenerateInvitationToken()
	now := date.Now(r)
	expiresAt := now.Add(time.Duration(settings.InvitationLifetimeDays) * 24 * time.Hour)
	actor := models.CurrentUser(r)

	fresh := models.Invitation{
		TokenHash:      tokenHash,
		Email:          orig.Email,
		GameID:         orig.GameID,
		GameInstanceID: orig.GameInstanceID,
		Role:           orig.Role,
		PositionID:     orig.PositionID,
		InvitedBy:      &actor.ID,
		ExpiresAt:      expiresAt,
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if orig.RevokedAt == nil {
			orig.RevokedAt = &now
			if err := model.Save(ctx, &orig); err != nil {
				return err
			}
		}
		if err := model.Create(ctx, &fresh); err != nil {
			return err
		}
		return models.RecordAudit(ctx, &actor.ID, &instance.GameID, "invitation.reissue", "invitation", &fresh.ID, nil)
	})
	if err != nil {
		return web.Fail(err)
	}

	baseURL := strings.TrimRight(config.From(r).App.URL, "/")
	acceptURL := fmt.Sprintf("%s/invitations/accept?token=%s", baseURL, rawToken)

	inertia.Flash(r, "accept_url", acceptURL)
	inertia.Flash(r, "status", "Invitation reissued. Copy the new one-time link below.")

	return web.RedirectRoute("gm.players.index", &instance)
}
