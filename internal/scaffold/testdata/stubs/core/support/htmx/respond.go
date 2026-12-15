package htmx

import (
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/a-h/templ"
	"github.com/f24aalam/laratempl"
	"go.laravel.com/web"
)

// Reject renders a validation error into fragment for an HTMX request.
// Other clients receive Laravel's normal failure response, including the
// redirect back to the form.
func Reject(r *web.Request, err error, fragment templ.Component) *web.Response {
	if invalid, ok := errors.AsType[*web.InputError](err); ok && Request(r) {
		return laratempl.RenderWithErrors(r, fragment, invalid)
	}

	return web.Fail(err)
}

// Redirect turns a redirect response into a full browser navigation for HTMX.
// A normal browser receives the redirect unchanged. Locations that point at
// another site are replaced with fallback so a poisoned intended URL cannot
// leave the application.
func Redirect(r *web.Request, res *web.Response, fallback string) *web.Response {
	secured := res.Then(func(req *web.Request, res *web.Response) error {
		location := res.Header.Get("Location")
		if location == "" || sameSite(req, location) {
			return nil
		}
		res.Header.Set("Location", fallback)

		return nil
	})
	if !Request(r) {
		return secured
	}

	return secured.Then(func(_ *web.Request, res *web.Response) error {
		location := res.Header.Get("Location")
		if location == "" {
			return nil
		}
		res.Header.Del("Location")
		res.Header.Set("HX-Redirect", location)
		res.Status = http.StatusNoContent
		res.Body = nil
		res.Header.Del("Content-Type")

		return nil
	})
}

func sameSite(r *web.Request, location string) bool {
	if strings.HasPrefix(location, "/") && !strings.HasPrefix(location, "//") && !strings.Contains(location, "\\") && !strings.Contains(location, "://") {
		return true
	}
	parsed, err := url.Parse(location)
	if err != nil || parsed.Host == "" {
		return false
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return false
	}

	return strings.EqualFold(parsed.Host, r.Host)
}
