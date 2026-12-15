package dashboard

import (
	"app/models"
	"app/resources/views/pages"

	"github.com/f24aalam/laratempl"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	user := r.User[models.User]()

	return laratempl.Render(r, pages.Dashboard(user.Name))
}
