package invitations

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
	lmail "go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/mails"
	"app/models"
	"app/policies"
)

type InvitationRow struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	Scope     string    `json:"scope"`
	Status    string    `json:"status"`
	Pending   bool      `json:"pending"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateInvitation struct {
	Email     string `json:"email" transform:"lowercase"`
	SiteRole  string `json:"site_role"`
	Days      int    `json:"days"`
	SendEmail bool   `json:"send_email"`
}

func (CreateInvitation) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.AccessAdmin())
}

func (f *CreateInvitation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(254)),
		rule.Field(&f.SiteRole, rule.In("", models.RoleAdministrator)),
		rule.Field(&f.Days, rule.Min(0), rule.Max(30)),
	)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.AccessAdmin()); err != nil {
		return web.Fail(err)
	}

	invs, err := model.Query[models.Invitation]().
		OrderByDesc("created_at").
		OrderByDesc("id").
		Limit(200).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	rows := make([]InvitationRow, 0, len(invs))
	for _, inv := range invs {
		rows = append(rows, InvitationRow{
			ID:        inv.ID,
			Email:     inv.Email,
			Scope:     inv.Scope(),
			Status:    inv.Status(now),
			Pending:   inv.Pending(now),
			ExpiresAt: inv.ExpiresAt,
			CreatedAt: inv.CreatedAt,
		})
	}

	settings, _ := models.CurrentSiteSettings(r)

	return inertia.Render("admin/Invitations", inertia.Props{
		"invitations":  rows,
		"default_days": settings.InvitationLifetimeDays,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[CreateInvitation]()
	if err != nil {
		return web.Fail(err)
	}

	settings, _ := models.CurrentSiteSettings(r)
	days := form.Days
	if days == 0 {
		days = settings.InvitationLifetimeDays
	}

	rawToken, tokenHash := models.GenerateInvitationToken()
	now := date.Now(r)
	expiresAt := now.Add(time.Duration(days) * 24 * time.Hour)
	actor := models.CurrentUser(r)

	inv := models.Invitation{
		TokenHash: tokenHash,
		Email:     form.Email,
		InvitedBy: &actor.ID,
		ExpiresAt: expiresAt,
	}
	if form.SiteRole != "" {
		role := form.SiteRole
		inv.SiteRole = &role
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &inv); err != nil {
			return err
		}
		return models.RecordAudit(ctx, &actor.ID, nil, "invitation.create", "invitation", &inv.ID, nil)
	})
	if err != nil {
		return web.Fail(err)
	}

	baseURL := strings.TrimRight(config.From(r).App.URL, "/")
	acceptURL := fmt.Sprintf("%s/invitations/accept?token=%s", baseURL, rawToken)

	if form.SendEmail {
		mailable := mails.InvitationMail{
			SiteName:  settings.SiteName,
			Scope:     inv.Scope(),
			AcceptURL: acceptURL,
			ExpiresAt: expiresAt,
		}
		if err := lmail.To(lmail.Addr(form.Email)).Queue(r, mailable); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "accept_url", acceptURL)
	inertia.Flash(r, "status", "Invitation created. Copy the one-time link below—it will not be shown again.")

	return web.RedirectRoute("admin.invitations.index")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.AccessAdmin()); err != nil {
		return web.Fail(err)
	}

	inv, err := model.FromRoute[models.Invitation](r)
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	if !inv.Pending(now) {
		return web.RedirectRoute("admin.invitations.index")
	}

	actor := models.CurrentUser(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		inv.RevokedAt = &now
		if err := model.Save(ctx, &inv); err != nil {
			return err
		}
		return models.RecordAudit(ctx, &actor.ID, inv.GameID, "invitation.revoke", "invitation", &inv.ID, nil)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "The invitation has been revoked.")

	return web.RedirectRoute("admin.invitations.index")
}
