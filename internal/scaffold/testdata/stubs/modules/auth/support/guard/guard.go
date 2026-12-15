package guard

import (
	"net/http"

	"app/models"
	"app/support/htmx"

	"go.laravel.com/auth"
	"go.laravel.com/urls"
	"go.laravel.com/web"
)

// intendedURL is the session key auth.RedirectIntended reads after a guest
// is sent to log in, or an unverified user is sent to the verification notice.
const intendedURL = "url.intended"

// Guest sends an authenticated visitor away from login, registration, and
// password pages. HTMX receives HX-Redirect instead of a document to swap
// into the form.
type Guest struct{}

func (Guest) Handle(r *web.Request, next web.Next) *web.Response {
	return htmx.Redirect(r, auth.RedirectIfAuthenticated{}.Handle(r, next), "/")
}

// Authenticate allows only a signed-in user through. Guests go to the login
// page. A GET request keeps its address so login can return there.
type Authenticate struct{}

func (Authenticate) Handle(r *web.Request, next web.Next) *web.Response {
	if auth.Check(r) {
		return next(r)
	}
	if htmx.Request(r) {
		return redirectGuest(r, "login")
	}

	return web.Fail(auth.ErrUnauthenticated)
}

// Verified allows only a user with a confirmed email address. Unverified
// users go to the verification notice, and guests go to login.
type Verified struct{}

func (Verified) Handle(r *web.Request, next web.Next) *web.Response {
	if !auth.Check(r) {
		if htmx.Request(r) {
			return redirectGuest(r, "login")
		}

		return web.Fail(auth.ErrUnauthenticated)
	}
	user := auth.User[models.User](r)
	if user != nil && user.HasVerifiedEmail() {
		return next(r)
	}
	if htmx.Request(r) {
		remember(r)

		return htmx.Redirect(r, web.RedirectRoute("verification.notice"), "/")
	}

	return auth.RequireVerifiedEmail{}.Handle(r, next)
}

func redirectGuest(r *web.Request, route string) *web.Response {
	remember(r)
	location, err := urls.Route(r, route)
	if err != nil {
		return web.Fail(err)
	}

	return htmx.Redirect(r, web.Redirect(location), "/")
}

func remember(r *web.Request) {
	if r.Method == http.MethodGet && r.HasSession() {
		r.Session().Put(intendedURL, r.FullURL())
	}
}
