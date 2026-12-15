package settings

import (
	"app/models"
	"app/resources/views/pages"

	"github.com/f24aalam/laratempl"
	"go.laravel.com/web"
)

func renderProfile(r *web.Request, user models.User) *web.Response {
	return laratempl.Render(r, pages.ProfilePage(user))
}

func renderPassword(r *web.Request) *web.Response {
	return laratempl.Render(r, pages.PasswordPage())
}

func renderAppearance(r *web.Request) *web.Response {
	return laratempl.Render(r, pages.AppearancePage())
}
