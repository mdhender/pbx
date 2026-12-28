package policies

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/model"

	"app/models"
)

func AccessAdmin() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.IsAdmin)
	}
}

func SuspendUser(target *models.User) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if !user.IsAdmin {
			return auth.Deny("This action is unauthorized.")
		}
		if user.ID == target.ID {
			return auth.Deny("You cannot suspend your own account.")
		}
		if target.IsAdmin && !target.Suspended() {
			count, err := activeAdminCount(ctx)
			if err != nil {
				return err
			}
			if count <= 1 {
				return auth.Deny("Cannot suspend the last active administrator.")
			}
		}

		return nil
	}
}

func RevokeAdmin(target *models.User) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if !user.IsAdmin {
			return auth.Deny("This action is unauthorized.")
		}
		if user.ID == target.ID {
			return auth.Deny("You cannot revoke your own administrator role.")
		}
		if target.IsAdmin && !target.Suspended() {
			count, err := activeAdminCount(ctx)
			if err != nil {
				return err
			}
			if count <= 1 {
				return auth.Deny("Cannot revoke the last active administrator.")
			}
		}

		return nil
	}
}

func ImpersonateUser(target *models.User) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if !user.IsAdmin {
			return auth.Deny("This action is unauthorized.")
		}
		if target.IsAdmin {
			return auth.Deny("Administrator accounts cannot be impersonated.")
		}
		if target.Suspended() {
			return auth.Deny("Suspended accounts cannot be impersonated.")
		}

		return nil
	}
}

func activeAdminCount(ctx context.Context) (int, error) {
	return model.Query[models.User]().
		WhereEq("is_admin", true).
		WhereNull("suspended_at").
		Count(ctx)
}
