package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	accountpassword "app/handlers/account/password"
	accountprofile "app/handlers/account/profile"
	accountsessions "app/handlers/account/sessions"
	accounttokens "app/handlers/account/tokens"
	adminaccounts "app/handlers/admin/accounts"
	adminadmins "app/handlers/admin/administrators"
	adminaudit "app/handlers/admin/audit"
	admingamemasters "app/handlers/admin/gamemasters"
	admingames "app/handlers/admin/games"
	adminimpersonation "app/handlers/admin/impersonation"
	admininvitations "app/handlers/admin/invitations"
	admininvitationsreissue "app/handlers/admin/invitations/reissue"
	adminoverview "app/handlers/admin/overview"
	adminpasswordresets "app/handlers/admin/passwordresets"
	adminroles "app/handlers/admin/roles"
	adminsettings "app/handlers/admin/settings"
	adminstorage "app/handlers/admin/storage"
	"app/handlers/dashboard"
	playergames "app/handlers/games"
	playerhistory "app/handlers/games/history"
	playerorders "app/handlers/games/orders"
	playerreports "app/handlers/games/reports"
	playerresources "app/handlers/games/resources"
	gmassignments "app/handlers/gm/assignments"
	gmcontent "app/handlers/gm/content"
	gmcorrections "app/handlers/gm/corrections"
	gmdashboard "app/handlers/gm/dashboard"
	gmexports "app/handlers/gm/exports"
	gmfiles "app/handlers/gm/files"
	gmimports "app/handlers/gm/imports"
	gminstances "app/handlers/gm/instances"
	gminvitations "app/handlers/gm/invitations"
	gminvitationsreissue "app/handlers/gm/invitations/reissue"
	gmplayers "app/handlers/gm/players"
	gmpositions "app/handlers/gm/positions"
	gmretirements "app/handlers/gm/retirements"
	gmsettings "app/handlers/gm/settings"
	gmturns "app/handlers/gm/turns"
	gmturnsarchive "app/handlers/gm/turns/archive"
	gmturnslock "app/handlers/gm/turns/lock"
	gmturnsopen "app/handlers/gm/turns/open"
	gmturnspublish "app/handlers/gm/turns/publish"
	gmturnsreopen "app/handlers/gm/turns/reopen"
	invitationaccept "app/handlers/invitations/accept"
	"app/handlers/passwords"
	"app/handlers/sessions"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", func(r *web.Request) *web.Response {
		if auth.Check(r) {
			return web.RedirectRoute("dashboard")
		}
		return web.RedirectRoute("login")
	})

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)

		route.Get("/forgot-password", passwords.Create).Name("password.request")
		route.Post("/forgot-password", passwords.Store).Middleware(middleware.ThrottlePerMinute(5))
		route.Get("/reset-password/{token}", passwords.Edit).Name("password.reset")
		route.Post("/reset-password", passwords.Update).Middleware(middleware.ThrottlePerMinute(5))
	})

	route.Get("/invitations/accept", invitationaccept.Show).Name("invitations.accept")
	route.Post("/invitations/accept", invitationaccept.Store).Middleware(middleware.ThrottlePerMinute(10))

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Delete("/impersonation", adminimpersonation.Destroy).Name("impersonation.destroy")
		route.Get("/dashboard", dashboard.Show).Name("dashboard")

		route.Get("/account", accountprofile.Edit).Name("account.profile.edit")
		route.Patch("/account", accountprofile.Update).Name("account.profile.update")

		route.Get("/account/password", accountpassword.Edit).Name("account.password.edit")
		route.Put("/account/password", accountpassword.Update).Name("account.password.update")

		route.Get("/account/sessions", accountsessions.Index).Name("account.sessions.index")
		route.Delete("/account/sessions/{session}", accountsessions.Destroy).Name("account.sessions.destroy")
		route.Delete("/account/sessions", accountsessions.DestroyOthers).Name("account.sessions.destroy-others")

		route.Get("/account/tokens", accounttokens.Index).Name("account.tokens.index")
		route.Post("/account/tokens", accounttokens.Store).Name("account.tokens.store")
		route.Delete("/account/tokens/{token}", accounttokens.Destroy).Name("account.tokens.destroy")

		route.Prefix("/admin").Group(func(route *routing.Router) {
			route.Get("", adminoverview.Show).Name("admin.overview")

			route.Get("/accounts", adminaccounts.Index).Name("admin.accounts.index")
			route.Get("/accounts/{user}/edit", adminaccounts.Edit).Name("admin.accounts.edit")
			route.Patch("/accounts/{user}", adminaccounts.Update).Name("admin.accounts.update")
			route.Post("/accounts/{user}/password-reset", adminpasswordresets.Store).Name("admin.accounts.password-reset")
			route.Post("/accounts/{user}/impersonate", adminimpersonation.Store).Name("admin.accounts.impersonate")

			route.Get("/games", admingames.Index).Name("admin.games.index")
			route.Get("/games/create", admingames.Create).Name("admin.games.create")
			route.Post("/games", admingames.Store).Name("admin.games.store")
			route.Get("/games/{game}/edit", admingames.Edit).Name("admin.games.edit")
			route.Patch("/games/{game}", admingames.Update).Name("admin.games.update")

			route.Get("/roles", adminroles.Index).Name("admin.roles.index")
			route.Post("/roles/administrators", adminadmins.Store).Name("admin.roles.administrators.store")
			route.Delete("/roles/administrators/{user}", adminadmins.Destroy).Name("admin.roles.administrators.destroy")
			route.Post("/roles/gamemasters", admingamemasters.Store).Name("admin.roles.gamemasters.store")
			route.Delete("/roles/gamemasters/{membership}", admingamemasters.Destroy).Name("admin.roles.gamemasters.destroy")

			route.Get("/invitations", admininvitations.Index).Name("admin.invitations.index")
			route.Post("/invitations", admininvitations.Store).Name("admin.invitations.store")
			route.Delete("/invitations/{invitation}", admininvitations.Destroy).Name("admin.invitations.destroy")
			route.Post("/invitations/{invitation}/reissue", admininvitationsreissue.Store).Name("admin.invitations.reissue")

			route.Get("/storage", adminstorage.Show).Name("admin.storage.show")
			route.Patch("/storage/games/{game_instance}/quota", adminstorage.UpdateGameQuota).Name("admin.storage.quota.update")
			route.Post("/storage/purge", adminstorage.Purge).Name("admin.storage.purge")

			route.Get("/audit", adminaudit.Index).Name("admin.audit.index")
			route.Get("/audit/export", adminaudit.Export).Name("admin.audit.export")

			route.Get("/settings", adminsettings.Edit).Name("admin.settings.edit")
			route.Patch("/settings", adminsettings.Update).Name("admin.settings.update")
		})

		route.Prefix("/games/{game_instance}").Group(func(route *routing.Router) {
			route.Get("", playergames.Show).Name("games.show")
			route.Post("/orders", playerorders.Store).Name("games.orders.store")
			route.Get("/orders/{file}", playerorders.Show).Name("games.orders.show")
			route.Delete("/orders/{file}", playerorders.Destroy).Name("games.orders.destroy")
			route.Get("/reports/{file}", playerreports.Show).Name("games.reports.show")

			route.Get("/resources", playerresources.Index).Name("games.resources.index")
			route.Get("/resources/{file}", playerresources.Show).Name("games.resources.show")

			route.Get("/history", playerhistory.Index).Name("games.history.index")
			route.Get("/history/{turn}", playerhistory.Show).Name("games.history.show")
			route.Get("/history/{turn}/archive", playerhistory.Archive).Name("games.history.archive")
			route.Post("/history/{turn}/files/{file}/hide", playerhistory.Hide).Name("games.history.hide")
			route.Delete("/history/{turn}/hidden", playerhistory.Unhide).Name("games.history.unhide")
		})

		route.Get("/gm/games/{game}/instances/create", gminstances.Create).Name("gm.instances.create")
		route.Post("/gm/games/{game}/instances", gminstances.Store).Name("gm.instances.store")

		route.Prefix("/gm/{game_instance}").Group(func(route *routing.Router) {
			route.Get("", gmdashboard.Show).Name("gm.dashboard")
			route.Get("/settings", gmsettings.Edit).Name("gm.settings.edit")
			route.Patch("/settings", gmsettings.Update).Name("gm.settings.update")

			route.Get("/content", gmcontent.Index).Name("gm.content.index")
			route.Post("/content/resources", gmcontent.StoreResource).Name("gm.content.resources.store")
			route.Delete("/content/resources/{file}", gmcontent.DestroyResource).Name("gm.content.resources.destroy")
			route.Post("/content/working", gmcontent.StoreWorking).Name("gm.content.working.store")
			route.Delete("/content/working/{file}", gmcontent.DestroyWorking).Name("gm.content.working.destroy")

			route.Get("/files/{file}", gmfiles.Show).Name("gm.files.show")

			route.Get("/turns", gmturns.Index).Name("gm.turns.index")
			route.Get("/turns/create", gmturns.Create).Name("gm.turns.create")
			route.Post("/turns", gmturns.Store).Name("gm.turns.store")
			route.Get("/turns/{turn}", gmturns.Show).Name("gm.turns.show")
			route.Patch("/turns/{turn}", gmturns.Update).Name("gm.turns.update")
			route.Post("/turns/{turn}/open", gmturnsopen.Store).Name("gm.turns.open")
			route.Post("/turns/{turn}/lock", gmturnslock.Store).Name("gm.turns.lock")
			route.Post("/turns/{turn}/reopen", gmturnsreopen.Store).Name("gm.turns.reopen")
			route.Post("/turns/{turn}/publish", gmturnspublish.Store).Name("gm.turns.publish")
			route.Post("/turns/{turn}/archive", gmturnsarchive.Store).Name("gm.turns.archive")

			route.Get("/turns/{turn}/export/download", gmexports.Download).Name("gm.turns.export")
			route.Post("/turns/{turn}/import/zip", gmimports.StoreZip).
				Limits(web.Limits{Uploads: 100 << 20}).
				Name("gm.turns.import.zip")
			route.Post("/turns/{turn}/staged", gmimports.StoreFile).Name("gm.turns.staged.store")
			route.Delete("/turns/{turn}/staged/{file}", gmimports.DestroyStaged).Name("gm.turns.staged.destroy")
			route.Post("/turns/{turn}/reports/{file}/correct", gmcorrections.Store).Name("gm.turns.reports.correct")

			route.Get("/players", gmplayers.Index).Name("gm.players.index")
			route.Get("/positions/create", gmpositions.Create).Name("gm.positions.create")
			route.Post("/positions", gmpositions.Store).Name("gm.positions.store")
			route.Get("/positions/{position}/edit", gmpositions.Edit).Name("gm.positions.edit")
			route.Patch("/positions/{position}", gmpositions.Update).Name("gm.positions.update")
			route.Put("/positions/{position}/assignment", gmassignments.Update).Name("gm.positions.assignment.update")

			route.Get("/players/invite", gminvitations.Create).Name("gm.invitations.create")
			route.Post("/players/invite", gminvitations.Store).Name("gm.invitations.store")
			route.Delete("/invitations/{invitation}", gminvitations.Destroy).Name("gm.invitations.destroy")
			route.Post("/invitations/{invitation}/reissue", gminvitationsreissue.Store).Name("gm.invitations.reissue")

			route.Post("/players/{membership}/retire", gmretirements.Store).Name("gm.players.retire")
			route.Delete("/players/{membership}/retire", gmretirements.Destroy).Name("gm.players.reactivate")
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
