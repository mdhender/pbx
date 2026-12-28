package sessions

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type sessionRow struct {
	ID           string  `db:"id"`
	IPAddress    *string `db:"ip_address"`
	UserAgent    *string `db:"user_agent"`
	LastActivity int64   `db:"last_activity"`
}

type SessionItem struct {
	ID           string    `json:"id"`
	IPAddress    *string   `json:"ip_address"`
	UserAgent    *string   `json:"user_agent"`
	LastActivity time.Time `json:"last_activity"`
	Current      bool      `json:"current"`
}

type LogoutOtherDevices struct {
	Password string `json:"password"`
}

func (LogoutOtherDevices) Authorize(r *web.Request) error {
	return auth.Authenticated(r)
}

func (f *LogoutOtherDevices) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Password, rule.Required),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	currentID := r.Session().ID()

	rows, err := db.Table("sessions").
		Select("id", "ip_address", "user_agent", "last_activity").
		WhereEq("user_id", user.ID).
		OrderByDesc("last_activity").
		Get[sessionRow](r)
	if err != nil {
		return web.Fail(err)
	}

	items := make([]SessionItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, SessionItem{
			ID:           row.ID,
			IPAddress:    row.IPAddress,
			UserAgent:    row.UserAgent,
			LastActivity: time.Unix(row.LastActivity, 0).UTC(),
			Current:      row.ID == currentID,
		})
	}

	return inertia.Render("account/Sessions", inertia.Props{
		"sessions": items,
	})
}

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	sessionID := r.PathValue("session")
	if sessionID == "" || sessionID == r.Session().ID() {
		return web.Back()
	}

	_, err := db.Table("sessions").
		WhereEq("id", sessionID).
		WhereEq("user_id", user.ID).
		Delete(r)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "That session has been signed out.")

	return web.Back()
}

func DestroyOthers(r *web.Request) *web.Response {
	form, err := r.Validate[LogoutOtherDevices]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.LogoutOtherDevices(r, form.Password); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Your other sessions have been signed out.")

	return web.Back()
}
