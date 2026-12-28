package accept

import (
	"context"
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

var (
	errGameArchived    = errors.New("the game in this invitation has been archived")
	errPositionRetired = errors.New("the position in this invitation has been retired")
	errPositionTaken   = errors.New("the position in this invitation is already controlled by another player")
)

func isInvitationDomainErr(err error) bool {
	return errors.Is(err, errGameArchived) || errors.Is(err, errPositionRetired) || errors.Is(err, errPositionTaken)
}

type AcceptForm struct {
	Token    string  `json:"token"`
	Name     *string `json:"name"`
	Password *string `json:"password"`
}

func (f *AcceptForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
	)
}

type NewAccountFields struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

func (f *NewAccountFields) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(80)),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

type ExistingAccountFields struct {
	Password string `json:"password"`
}

func (f *ExistingAccountFields) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Password, rule.Required),
	)
}

func Show(r *web.Request) *web.Response {
	token := r.URL.Query().Get("token")
	inv, ok, err := findPendingInvitation(r, token)
	if err != nil {
		if isInvitationDomainErr(err) {
			return web.Invalid("token", err.Error())
		}
		return web.Fail(err)
	}
	if !ok {
		return inertia.Render("auth/InvalidLink", inertia.Props{}).WithStatus(http.StatusGone)
	}

	accountExists, err := model.Query[models.User]().WhereEq("email", inv.Email).Exists(r)
	if err != nil {
		if isInvitationDomainErr(err) {
			return web.Invalid("token", err.Error())
		}
		return web.Fail(err)
	}

	return inertia.Render("auth/AcceptInvitation", inertia.Props{
		"token":          token,
		"email":          inv.Email,
		"scope":          inv.Scope(),
		"expires_at":     inv.ExpiresAt,
		"account_exists": accountExists,
	})
}

func Store(r *web.Request) *web.Response {
	base, err := r.Validate[AcceptForm]()
	if err != nil {
		if isInvitationDomainErr(err) {
			return web.Invalid("token", err.Error())
		}
		return web.Fail(err)
	}

	inv, ok, err := findPendingInvitation(r, base.Token)
	if err != nil {
		if isInvitationDomainErr(err) {
			return web.Invalid("token", err.Error())
		}
		return web.Fail(err)
	}
	if !ok {
		return inertia.Render("auth/InvalidLink", inertia.Props{}).WithStatus(http.StatusGone)
	}

	if current := models.CurrentUser(r); current != nil {
		if err := applyInvitation(r, &inv, current); err != nil {
			if isInvitationDomainErr(err) {
				return web.Invalid("token", err.Error())
			}
			return web.Fail(err)
		}
		inertia.Flash(r, "status", "Invitation accepted.")
		return web.RedirectRoute("dashboard")
	}

	var notFound *db.NotFoundError
	existingUser, err := model.Query[models.User]().WhereEq("email", inv.Email).First(r)
	if err != nil && !errors.As(err, &notFound) {
		return web.Fail(err)
	}
	if err == nil {
		form, err := r.Validate[ExistingAccountFields]()
		if err != nil {
			return web.Fail(err)
		}

		user, err := auth.Validate[models.User](r, inv.Email, form.Password)
		if err != nil {
			return web.Fail(err)
		}
		if user == nil {
			return web.Invalid("password", "The password is incorrect.")
		}

		if err := applyInvitation(r, &inv, user); err != nil {
			if isInvitationDomainErr(err) {
				return web.Invalid("token", err.Error())
			}
			return web.Fail(err)
		}
		if err := auth.Login(r, user, false); err != nil {
			return web.Fail(err)
		}

		inertia.Flash(r, "status", "Invitation accepted.")
		return web.RedirectRoute("dashboard")
	}

	_ = existingUser
	form, err := r.Validate[NewAccountFields]()
	if err != nil {
		if isInvitationDomainErr(err) {
			return web.Invalid("token", err.Error())
		}
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		if isInvitationDomainErr(err) {
			return web.Invalid("token", err.Error())
		}
		return web.Fail(err)
	}

	var user models.User
	err = db.Transaction(r, func(ctx context.Context) error {
		now := date.Now(ctx)
		user = models.User{
			Name:            form.Name,
			Email:           inv.Email,
			EmailVerifiedAt: &now,
			Password:        hashed,
		}
		if err := model.Create(ctx, &user); err != nil {
			return err
		}
		if err := models.RecordAudit(ctx, &user.ID, nil, "account.create", "user", &user.ID, nil); err != nil {
			return err
		}
		return applyInvitationInTx(ctx, &inv, &user)
	})
	if err != nil {
		if isInvitationDomainErr(err) {
			return web.Invalid("token", err.Error())
		}
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Welcome! Your account has been created.")
	return web.RedirectRoute("dashboard")
}

func findPendingInvitation(ctx context.Context, rawToken string) (models.Invitation, bool, error) {
	if rawToken == "" {
		return models.Invitation{}, false, nil
	}

	var notFound *db.NotFoundError
	inv, err := model.Query[models.Invitation]().
		WhereEq("token_hash", models.HashInvitationToken(rawToken)).
		First(ctx)
	if errors.As(err, &notFound) {
		return models.Invitation{}, false, nil
	}
	if err != nil {
		return models.Invitation{}, false, err
	}
	if !inv.Pending(date.Now(ctx)) {
		return models.Invitation{}, false, nil
	}

	return inv, true, nil
}

func applyInvitation(ctx context.Context, inv *models.Invitation, user *models.User) error {
	return db.Transaction(ctx, func(txCtx context.Context) error {
		return applyInvitationInTx(txCtx, inv, user)
	})
}

func applyInvitationInTx(ctx context.Context, inv *models.Invitation, user *models.User) error {
	now := date.Now(ctx)
	inv.AcceptedAt = &now
	inv.AcceptedBy = &user.ID
	if err := model.Save(ctx, inv); err != nil {
		return err
	}

	if inv.SiteRole != nil && *inv.SiteRole == models.RoleAdministrator && !user.IsAdmin {
		user.IsAdmin = true
		if err := model.Save(ctx, user); err != nil {
			return err
		}
	}

	if inv.GameInstanceID != nil && inv.Role != nil && *inv.Role == models.MembershipRolePlayer {
		instance, err := model.Find[models.GameInstance](ctx, *inv.GameInstanceID)
		if err != nil {
			return err
		}
		if !instance.Active() {
			return errGameArchived
		}

		var notFound *db.NotFoundError
		existing, err := model.Query[models.Membership]().
			WhereEq("game_instance_id", instance.ID).
			WhereEq("user_id", user.ID).
			WhereEq("role", models.MembershipRolePlayer).
			First(ctx)
		if err != nil && !errors.As(err, &notFound) {
			return err
		}
		var membership models.Membership
		if err == nil {
			existing.Status = models.MembershipStatusActive
			existing.RetiredAt = nil
			if err := model.Save(ctx, &existing); err != nil {
				return err
			}
			membership = existing
		} else {
			instID := instance.ID
			membership = models.Membership{
				GameID:         instance.GameID,
				GameInstanceID: &instID,
				UserID:         user.ID,
				Role:           models.MembershipRolePlayer,
				Status:         models.MembershipStatusActive,
			}
			if err := model.Create(ctx, &membership); err != nil {
				return err
			}
		}

		if inv.PositionID != nil {
			pos, err := model.Find[models.Position](ctx, *inv.PositionID)
			if err != nil {
				return err
			}
			if !pos.Active() {
				return errPositionRetired
			}

			current, err := model.Query[models.PositionAssignment]().
				WhereEq("position_id", pos.ID).
				WhereNull("ended_at").
				First(ctx)
			if err != nil && !errors.As(err, &notFound) {
				return err
			}
			if err == nil {
				if current.MembershipID != membership.ID {
					return errPositionTaken
				}
			} else {
				pa := models.PositionAssignment{
					GameInstanceID: instance.ID,
					PositionID:     pos.ID,
					MembershipID:   membership.ID,
					AssignedAt:     now,
				}
				if err := model.Create(ctx, &pa); err != nil {
					return err
				}
			}
		}
	} else if inv.GameID != nil && inv.Role != nil && *inv.Role == models.MembershipRoleGamemaster {
		game, err := model.Find[models.Game](ctx, *inv.GameID)
		if err != nil {
			return err
		}
		if !game.Active() {
			return errGameArchived
		}

		var notFound *db.NotFoundError
		existing, err := model.Query[models.Membership]().
			WhereEq("game_id", game.ID).
			WhereEq("user_id", user.ID).
			WhereEq("role", models.MembershipRoleGamemaster).
			First(ctx)
		if err != nil && !errors.As(err, &notFound) {
			return err
		}
		if err == nil {
			existing.Status = models.MembershipStatusActive
			existing.RetiredAt = nil
			if err := model.Save(ctx, &existing); err != nil {
				return err
			}
		} else {
			membership := models.Membership{
				GameID: game.ID,
				UserID: user.ID,
				Role:   models.MembershipRoleGamemaster,
				Status: models.MembershipStatusActive,
			}
			if err := model.Create(ctx, &membership); err != nil {
				return err
			}
		}
	}

	return models.RecordAudit(ctx, &user.ID, inv.GameID, "invitation.accept", "invitation", &inv.ID, nil)
}
