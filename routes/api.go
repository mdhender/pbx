package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	apigames "app/handlers/api/games"
	apiimports "app/handlers/api/imports"
	apiturns "app/handlers/api/turns"
	apiuser "app/handlers/api/user"
	gmexports "app/handlers/gm/exports"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Prefix("/v1").Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/user", apiuser.Show)
		route.Get("/games", apigames.Index)

		route.Get("/games/{game_instance}/turns", apiturns.Index)
		route.Post("/games/{game_instance}/turns", apiturns.Store)
		route.Get("/games/{game_instance}/turns/{turn}", apiturns.Show)
		route.Post("/games/{game_instance}/turns/{turn}/open", apiturns.Open)
		route.Post("/games/{game_instance}/turns/{turn}/lock", apiturns.Lock)
		route.Post("/games/{game_instance}/turns/{turn}/reopen", apiturns.Reopen)
		route.Post("/games/{game_instance}/turns/{turn}/publish", apiturns.Publish)
		route.Post("/games/{game_instance}/turns/{turn}/archive", apiturns.Archive)

		route.Get("/games/{game_instance}/turns/{turn}/orders.zip", gmexports.Download)
		route.Post("/games/{game_instance}/turns/{turn}/reports/import", apiimports.Store).
			Limits(web.Limits{Uploads: 100 << 20})
	})
}
