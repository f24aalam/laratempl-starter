package settings

import "go.laravel.com/web"

func AppearanceEdit(r *web.Request) *web.Response {
	return renderAppearance(r)
}
