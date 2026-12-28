package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	adminimpersonation "app/handlers/admin/impersonation"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/policies"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Users: []laravel.UserProvider{
			laravel.Users[models.User](models.Users{}),
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.TrustedProxies = []string{"127.0.0.1", "::1"}
			m.Web.Append(auth.Session[models.User]{})
			m.Tokens = true
			m.TokenPrefix = "pbx_"

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	siteName := config.From(r).App.Name
	if settings, err := models.CurrentSiteSettings(r); err == nil && settings.SiteName != "" {
		siteName = settings.SiteName
	}

	return inertia.Props{
		"name":              siteName,
		"status":            r.Session().Get("status"),
		"auth.user":         models.CurrentUser(r),
		"auth.impersonator": adminimpersonation.Impersonator(r),
		"auth.can.admin":    policies.AccessAdmin().Allowed,
	}, nil
}
