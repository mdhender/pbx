package tokens

import (
	"fmt"
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type CreateToken struct {
	Name          string `json:"name"`
	GameID        int64  `json:"game_id"`
	ExpiresInDays int    `json:"expires_in_days"`
}

func (CreateToken) Authorize(r *web.Request) error {
	return auth.Authenticated(r)
}

func (f *CreateToken) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(80)),
		rule.Field(&f.GameID, rule.Min(0)),
		rule.Field(&f.ExpiresInDays, rule.Min(0), rule.Max(365)),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	tokens, err := auth.Tokens(r, user)
	if err != nil {
		return web.Fail(err)
	}

	gmMemberships, err := model.Query[models.Membership]().
		WhereEq("user_id", user.ID).
		WhereEq("role", models.MembershipRoleGamemaster).
		WhereEq("status", models.MembershipStatusActive).
		With("game").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	managedGames := make([]models.Game, 0, len(gmMemberships))
	for _, m := range gmMemberships {
		if m.Game != nil && m.Game.Active() {
			managedGames = append(managedGames, *m.Game)
		}
	}

	return inertia.Render("account/Tokens", inertia.Props{
		"tokens":        tokens,
		"managed_games": managedGames,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[CreateToken]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	scope := "game:*"
	var gameID *int64

	if form.GameID > 0 {
		isGM, err := model.Query[models.Membership]().
			WhereEq("user_id", user.ID).
			WhereEq("game_id", form.GameID).
			WhereEq("role", models.MembershipRoleGamemaster).
			WhereEq("status", models.MembershipStatusActive).
			Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if !isGM {
			return web.Invalid("game_id", "You can only scope an API token to a game you gamemaster.")
		}
		scope = fmt.Sprintf("game:%d", form.GameID)
		id := form.GameID
		gameID = &id
	}

	opts := []auth.TokenOption{auth.WithScopes(scope)}
	if form.ExpiresInDays > 0 {
		opts = append(opts, auth.ExpiresIn(time.Duration(form.ExpiresInDays)*24*time.Hour))
	}

	created, err := auth.CreateToken(r, user, form.Name, opts...)
	if err != nil {
		return web.Fail(err)
	}

	_ = models.RecordAudit(r, &user.ID, gameID, "api_token.create", "personal_access_token", &created.Token.ID, nil)

	inertia.Flash(r, "plain_text_token", created.PlainText())
	inertia.Flash(r, "status", "API token created. Copy it now—it will not be shown again.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("token")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	token, err := auth.FindToken(r, user, id)
	if err != nil {
		return web.Fail(err)
	}
	if token == nil {
		return web.Abort(http.StatusNotFound)
	}

	if err := token.Revoke(r); err != nil {
		return web.Fail(err)
	}

	_ = models.RecordAudit(r, &user.ID, nil, "api_token.revoke", "personal_access_token", &token.ID, nil)

	inertia.Flash(r, "status", "The API token has been revoked.")

	return web.Back()
}
