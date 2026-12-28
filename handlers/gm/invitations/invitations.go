package invitations

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	lmail "go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/mails"
	"app/models"
	"app/policies"
)

const identifierPattern = `^[A-Za-z0-9][A-Za-z0-9_-]*$`

type StorePlayerInvitation struct {
	Email          string  `json:"email" transform:"lowercase"`
	PositionID     int64   `json:"position_id"`
	NewIdentifier  *string `json:"new_identifier"`
	NewDisplayName *string `json:"new_display_name"`
	Days           int     `json:"days"`
	SendEmail      bool    `json:"send_email"`
}

func (f *StorePlayerInvitation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(254)),
		rule.Field(&f.PositionID, rule.Min(0)),
		rule.Field(&f.NewIdentifier, rule.Max(64), rule.Regex(identifierPattern)),
		rule.Field(&f.NewDisplayName, rule.Max(100)),
		rule.Field(&f.Days, rule.Min(0), rule.Max(30)),
	)
}

func Create(r *web.Request) *web.Response {
	instance, err := models.InstanceFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageInstance(&instance)); err != nil {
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

	assigned, err := model.Query[models.PositionAssignment]().
		WhereEq("game_instance_id", instance.ID).
		WhereNull("ended_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	assignedSet := make(map[int64]bool, len(assigned))
	for _, a := range assigned {
		assignedSet[a.PositionID] = true
	}

	unassigned := make([]models.Position, 0, len(positions))
	for _, p := range positions {
		if !assignedSet[p.ID] {
			unassigned = append(unassigned, p)
		}
	}

	settings, _ := models.CurrentSiteSettings(r)

	return inertia.Render("gm/Invite", inertia.Props{
		"game":                 instance,
		"unassigned_positions": unassigned,
		"default_days":         settings.InvitationLifetimeDays,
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
		return web.Invalid("email", "This game instance is archived and cannot be changed.")
	}

	form, err := r.Validate[StorePlayerInvitation]()
	if err != nil {
		return web.Fail(err)
	}

	newIdent := ""
	if form.NewIdentifier != nil {
		newIdent = strings.TrimSpace(*form.NewIdentifier)
	}
	if form.PositionID == 0 && newIdent == "" {
		return web.Invalid("position_id", "Choose an unassigned position or enter a new position identifier.")
	}
	if form.PositionID > 0 && newIdent != "" {
		return web.Invalid("position_id", "Choose an existing position or create a new one, not both.")
	}

	settings, _ := models.CurrentSiteSettings(r)
	days := form.Days
	if days == 0 {
		days = settings.InvitationLifetimeDays
	}

	now := date.Now(r)
	var pos models.Position
	if form.PositionID > 0 {
		var notFound *db.NotFoundError
		pos, err = model.Query[models.Position]().
			WhereEq("id", form.PositionID).
			WhereEq("game_instance_id", instance.ID).
			First(r)
		if errors.As(err, &notFound) {
			return web.Invalid("position_id", "Select a valid position in this game.")
		}
		if err != nil {
			return web.Fail(err)
		}
		if !pos.Active() {
			return web.Invalid("position_id", "That position is retired.")
		}
		taken, err := model.Query[models.PositionAssignment]().
			WhereEq("position_id", pos.ID).
			WhereNull("ended_at").
			Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if taken {
			return web.Invalid("position_id", "That position is already controlled by a player.")
		}
		pendingInv, err := model.Query[models.Invitation]().
			WhereEq("position_id", pos.ID).
			WhereNull("accepted_at").
			WhereNull("revoked_at").
			WhereGt("expires_at", now).
			Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if pendingInv {
			return web.Invalid("position_id", "There is already a pending invitation for that position.")
		}
	} else {
		exists, err := model.Query[models.Position]().
			WhereEq("game_instance_id", instance.ID).
			WhereEq("identifier", newIdent).
			Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if exists {
			return web.Invalid("new_identifier", "A position with that identifier already exists in this instance.")
		}
	}

	rawToken, tokenHash := models.GenerateInvitationToken()
	expiresAt := now.Add(time.Duration(days) * 24 * time.Hour)
	actor := models.CurrentUser(r)
	role := models.MembershipRolePlayer

	var inv models.Invitation
	err = db.Transaction(r, func(ctx context.Context) error {
		if form.PositionID == 0 {
			pos = models.Position{
				GameInstanceID: instance.ID,
				Identifier:     newIdent,
				DisplayName:    form.NewDisplayName,
				Status:         models.PositionStatusActive,
			}
			if err := model.Create(ctx, &pos); err != nil {
				return err
			}
			if err := models.RecordAudit(ctx, &actor.ID, &instance.GameID, "position.create", "position", &pos.ID, nil); err != nil {
				return err
			}
		}

		inv = models.Invitation{
			TokenHash:      tokenHash,
			Email:          form.Email,
			GameID:         &instance.GameID,
			GameInstanceID: &instance.ID,
			Role:           &role,
			PositionID:     &pos.ID,
			InvitedBy:      &actor.ID,
			ExpiresAt:      expiresAt,
		}
		if err := model.Create(ctx, &inv); err != nil {
			return err
		}
		return models.RecordAudit(ctx, &actor.ID, &instance.GameID, "invitation.create", "invitation", &inv.ID, nil)
	})
	if err != nil {
		return web.Fail(err)
	}

	baseURL := strings.TrimRight(config.From(r).App.URL, "/")
	acceptURL := fmt.Sprintf("%s/invitations/accept?token=%s", baseURL, rawToken)

	if form.SendEmail {
		scopeName := instance.Name
		if instance.Game != nil {
			scopeName = instance.Game.Name + " · " + instance.Name
		}
		mailable := mails.InvitationMail{
			SiteName:  settings.SiteName,
			Scope:     fmt.Sprintf("%s · Player (%s)", scopeName, pos.Label()),
			AcceptURL: acceptURL,
			ExpiresAt: expiresAt,
		}
		if err := lmail.To(lmail.Addr(form.Email)).Queue(r, mailable); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "accept_url", acceptURL)
	inertia.Flash(r, "status", "Player invitation created. Copy the one-time link below—it will not be shown again.")

	return web.RedirectRoute("gm.players.index", &instance)
}

func Destroy(r *web.Request) *web.Response {
	instance, err := models.InstanceFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageInstance(&instance)); err != nil {
		return web.Fail(err)
	}

	inv, err := model.FromRoute[models.Invitation](r)
	if err != nil {
		return web.Fail(err)
	}
	if inv.GameInstanceID == nil || *inv.GameInstanceID != instance.ID {
		return web.Abort(http.StatusNotFound)
	}

	now := date.Now(r)
	if !inv.Pending(now) {
		return web.RedirectRoute("gm.players.index", &instance)
	}

	actor := models.CurrentUser(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		inv.RevokedAt = &now
		if err := model.Save(ctx, &inv); err != nil {
			return err
		}
		return models.RecordAudit(ctx, &actor.ID, &instance.GameID, "invitation.revoke", "invitation", &inv.ID, nil)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "The invitation has been revoked.")

	return web.RedirectRoute("gm.players.index", &instance)
}
