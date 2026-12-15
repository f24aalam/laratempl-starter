package settings

import (
	"errors"
	"net/url"

	"github.com/a-h/templ"
	"go.laravel.com/rate"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/support/htmx"
)

func tooMany(r *web.Request, key, field, message string, fragment templ.Component) (*web.Response, bool) {
	if _, err := rate.Attempt(r, key, rate.PerMinute(5)); err != nil {
		if limited, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return htmx.Reject(r, limited.On(field, message), fragment), true
		}

		return web.Fail(err), true
	}

	return nil, false
}

func redirectTo(r *web.Request, route, status string) *web.Response {
	location, err := urls.Route(r, route)
	if err != nil {
		return web.Fail(err)
	}
	// Named home URLs are the origin with no path. Browsers request "/" for
	// that location; a path keeps the redirect on the home route.
	if parsed, err := url.Parse(location); err == nil && parsed.Path == "" {
		parsed.Path = "/"
		location = parsed.String()
	}
	res := web.Redirect(location)
	if status != "" {
		res = res.With("status", status)
	}

	return htmx.Redirect(r, res, "/")
}
