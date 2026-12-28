package profile

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type UpdateProfile struct {
	Name string `json:"name"`
}

func (UpdateProfile) Authorize(r *web.Request) error {
	return auth.Authenticated(r)
}

func (f *UpdateProfile) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(80)),
	)
}

func Edit(r *web.Request) *web.Response {
	return inertia.Render("account/Profile", inertia.Props{})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateProfile]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	user.Name = form.Name
	if err := model.Save(r, user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Your profile has been saved.")

	return web.Back()
}
