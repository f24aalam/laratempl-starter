package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/dashboard"
	"app/handlers/passwords"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/settings"

	"app/handlers/verification"
	"app/handlers/welcome"
	"app/support/guard"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")

	route.Middleware(guard.Guest{}, middleware.CacheHeaders{NoStore: true}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store)
		route.Get("/forgot-password", passwords.Create).Name("password.request")
		route.Post("/forgot-password", passwords.Store).Name("password.email")
		route.Get("/reset-password/{token}", passwords.Edit).Name("password.reset")
		route.Post("/reset-password", passwords.Update).Name("password.update")
	})

	route.Middleware(guard.Authenticate{}, middleware.CacheHeaders{NoStore: true}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Get("/email/verify", verification.Notice).Name("verification.notice")
		route.Post("/email/verification-notification", verification.Store).Name("verification.send").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-resend"))
		route.Get("/email/verify/{id}/{hash}", verification.Verify).Name("verification.verify").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))
	})

	route.Middleware(guard.Authenticate{}, guard.Verified{}, middleware.CacheHeaders{NoStore: true}).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Get("/settings/profile", settings.ProfileEdit).Name("profile.edit")
		route.Patch("/settings/profile", settings.ProfileUpdate).Name("profile.update")
		route.Delete("/settings/profile", settings.ProfileDestroy).Name("profile.destroy")
		route.Get("/settings/password", settings.PasswordEdit).Name("password.edit")
		route.Put("/settings/password", settings.PasswordUpdate).Name("password.change")
		route.Get("/settings/appearance", settings.AppearanceEdit).Name("appearance.edit")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
