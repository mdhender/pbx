package commands

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/date"
	lmail "go.laravel.com/mail"
	"go.laravel.com/model"

	"app/mails"
	"app/models"
)

// Invite creates a site invitation and prints its one-time acceptance link.
type Invite struct {
	email string
	admin bool
	days  int
	send  bool
}

func (*Invite) Name() string { return "pbx:invite" }
func (*Invite) Description() string {
	return "Create a site invitation and print its one-time acceptance URL"
}

func (cmd *Invite) Flags(flags *flag.FlagSet) {
	flags.StringVar(&cmd.email, "email", "", "Email address to invite (required)")
	flags.BoolVar(&cmd.admin, "admin", false, "Grant the site administrator role on acceptance")
	flags.IntVar(&cmd.days, "days", 0, "Days until the invitation expires (defaults to site setting)")
	flags.BoolVar(&cmd.send, "send", false, "Also email the invitation link")
}

func (cmd *Invite) Run(ctx context.Context, c *console.Console) error {
	rawEmail := strings.TrimSpace(cmd.email)
	addr, err := mail.ParseAddress(rawEmail)
	if err != nil || addr.Address != rawEmail || len(rawEmail) > 254 {
		return errors.New("a valid --email address is required")
	}
	email := strings.ToLower(rawEmail)

	settings, _ := models.CurrentSiteSettings(ctx)
	days := cmd.days
	if days == 0 {
		days = settings.InvitationLifetimeDays
	}
	if days < 1 || days > 30 {
		return errors.New("--days must be between 1 and 30")
	}

	rawToken, tokenHash := models.GenerateInvitationToken()
	now := date.Now(ctx)
	expiresAt := now.Add(time.Duration(days) * 24 * time.Hour)

	inv := models.Invitation{
		TokenHash: tokenHash,
		Email:     email,
		ExpiresAt: expiresAt,
	}
	if cmd.admin {
		role := models.RoleAdministrator
		inv.SiteRole = &role
	}

	if err := model.Create(ctx, &inv); err != nil {
		return err
	}

	if err := models.RecordAudit(ctx, nil, nil, "invitation.create", "invitation", &inv.ID, nil); err != nil {
		return err
	}

	baseURL := strings.TrimRight(config.From(ctx).App.URL, "/")
	acceptURL := fmt.Sprintf("%s/invitations/accept?token=%s", baseURL, rawToken)

	if cmd.send {
		mailable := mails.InvitationMail{
			SiteName:  settings.SiteName,
			Scope:     inv.Scope(),
			AcceptURL: acceptURL,
			ExpiresAt: expiresAt,
		}
		if err := lmail.To(lmail.Addr(email)).Send(ctx, mailable); err != nil {
			c.Line(acceptURL)
			return fmt.Errorf("invitation created, but sending email failed: %w", err)
		}
	}

	c.Line(acceptURL)
	return nil
}
