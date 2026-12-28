package reissue

import (
	"context"
	"fmt"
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
	if err := auth.Authorize(r, policies.AccessAdmin()); err != nil {
		return web.Fail(err)
	}

	orig, err := model.FromRoute[models.Invitation](r)
	if err != nil {
		return web.Fail(err)
	}
	if orig.AcceptedAt != nil {
		return web.Invalid("invitation", "An accepted invitation cannot be reissued.")
	}

	if orig.GameID != nil {
		game, err := model.Find[models.Game](r, *orig.GameID)
		if err != nil {
			return web.Fail(err)
		}
		if !game.Active() {
			return web.Invalid("invitation", "The game in this invitation has been archived.")
		}
	}

	settings, _ := models.CurrentSiteSettings(r)
	rawToken, tokenHash := models.GenerateInvitationToken()
	now := date.Now(r)
	expiresAt := now.Add(time.Duration(settings.InvitationLifetimeDays) * 24 * time.Hour)
	actor := models.CurrentUser(r)

	fresh := models.Invitation{
		TokenHash:  tokenHash,
		Email:      orig.Email,
		SiteRole:   orig.SiteRole,
		GameID:     orig.GameID,
		Role:       orig.Role,
		PositionID: orig.PositionID,
		InvitedBy:  &actor.ID,
		ExpiresAt:  expiresAt,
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
		return models.RecordAudit(ctx, &actor.ID, fresh.GameID, "invitation.reissue", "invitation", &fresh.ID, nil)
	})
	if err != nil {
		return web.Fail(err)
	}

	baseURL := strings.TrimRight(config.From(r).App.URL, "/")
	acceptURL := fmt.Sprintf("%s/invitations/accept?token=%s", baseURL, rawToken)

	inertia.Flash(r, "accept_url", acceptURL)
	inertia.Flash(r, "status", "Invitation reissued. Copy the new one-time link below.")

	return web.RedirectRoute("admin.invitations.index")
}
