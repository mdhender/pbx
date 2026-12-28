package policies

import (
	"context"
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/model"

	"app/models"
)

// ManageGame grants access only to active gamemasters of the game (never
// implicitly to site administrators). When authenticated by an API token, the
// token must also carry either "game:*" or "game:<id>".
func ManageGame(game *models.Game) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		scopeOK := auth.TokenCanFor(ctx, user, "game:*") ||
			auth.TokenCanFor(ctx, user, fmt.Sprintf("game:%d", game.ID))
		if !scopeOK {
			return auth.Deny("This API token is not scoped for this game.")
		}

		isGM, err := model.Query[models.Membership]().
			WhereEq("game_id", game.ID).
			WhereEq("user_id", user.ID).
			WhereEq("role", models.MembershipRoleGamemaster).
			WhereEq("status", models.MembershipStatusActive).
			Exists(ctx)
		if err != nil {
			return err
		}

		return auth.Allow(isGM)
	}
}

// PlayGame grants access to active or retired players of the game.
func PlayGame(game *models.Game) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		isPlayer, err := model.Query[models.Membership]().
			WhereEq("game_id", game.ID).
			WhereEq("user_id", user.ID).
			WhereEq("role", models.MembershipRolePlayer).
			Exists(ctx)
		if err != nil {
			return err
		}

		return auth.Allow(isPlayer)
	}
}

// SubmitOrders grants order submission access to active players in active games.
func SubmitOrders(game *models.Game) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if !game.Active() {
			return auth.Deny("This game is archived and cannot be changed.")
		}

		isActivePlayer, err := model.Query[models.Membership]().
			WhereEq("game_id", game.ID).
			WhereEq("user_id", user.ID).
			WhereEq("role", models.MembershipRolePlayer).
			WhereEq("status", models.MembershipStatusActive).
			Exists(ctx)
		if err != nil {
			return err
		}

		return auth.Allow(isActivePlayer)
	}
}
