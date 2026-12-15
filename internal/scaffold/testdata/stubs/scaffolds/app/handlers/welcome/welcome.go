package welcome

import (
	"github.com/f24aalam/laratempl"
	"go.laravel.com/web"

	"app/resources/views/pages"
)

func Show(r *web.Request) *web.Response {
	return laratempl.Render(r, pages.Welcome())
}
