package mails

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/mail"
)

type InvitationMail struct {
	SiteName  string
	Scope     string
	AcceptURL string
	ExpiresAt time.Time
}

func (m InvitationMail) Build(_ context.Context) mail.Message {
	siteName := m.SiteName
	if siteName == "" {
		siteName = "PBeM Exchange"
	}

	return mail.Message{
		Subject: fmt.Sprintf("You have been invited to %s", siteName),
		View:    "mails.invitation",
		Data:    m,
	}
}
