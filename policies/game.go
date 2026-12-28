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

// ManageInstance grants access to active gamemasters of the instance's parent
// game. API tokens may be scoped to "game:*", "game:<game_id>", or
// "instance:<instance_id>".
func ManageInstance(instance *models.GameInstance) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		scopeOK := auth.TokenCanFor(ctx, user, "game:*") ||
			auth.TokenCanFor(ctx, user, fmt.Sprintf("game:%d", instance.GameID)) ||
			auth.TokenCanFor(ctx, user, fmt.Sprintf("instance:%d", instance.ID))
		if !scopeOK {
			return auth.Deny("This API token is not scoped for this game instance.")
		}

		isGM, err := model.Query[models.Membership]().
			WhereEq("game_id", instance.GameID).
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

// PlayInstance grants access to active or retired players of the instance.
func PlayInstance(instance *models.GameInstance) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		isPlayer, err := model.Query[models.Membership]().
			WhereEq("game_instance_id", instance.ID).
			WhereEq("user_id", user.ID).
			WhereEq("role", models.MembershipRolePlayer).
			Exists(ctx)
		if err != nil {
			return err
		}

		return auth.Allow(isPlayer)
	}
}

// SubmitOrders grants order submission access to active players in active instances.
func SubmitOrders(instance *models.GameInstance) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if !instance.Active() {
			return auth.Deny("This game instance is archived and cannot be changed.")
		}

		isActivePlayer, err := model.Query[models.Membership]().
			WhereEq("game_instance_id", instance.ID).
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
