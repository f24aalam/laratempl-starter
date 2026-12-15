package verification

import (
	"errors"

	"app/models"
	"app/resources/views/pages"
	"app/support/htmx"

	"github.com/f24aalam/laratempl"
	"go.laravel.com/auth"
	"go.laravel.com/urls"
	"go.laravel.com/web"
)

const resent = "We've sent you a new verification link."
const invalidLink = "That verification link has expired or is invalid. Please request a new one."

func Notice(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user.HasVerifiedEmail() {
		return redirectIntended(r)
	}

	return laratempl.Render(r, pages.VerifyEmailPage(user.Email))
}

func Store(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user.HasVerifiedEmail() {
		return redirectIntended(r)
	}
	if err := auth.SendVerificationLink(r, user); err != nil {
		return web.Fail(err)
	}
	if htmx.Request(r) {
		return laratempl.Render(r, pages.VerifyEmailResult(user.Email, resent))
	}

	return web.Back().With("status", resent)
}

func Verify(r *web.Request) *web.Response {
	_, err := auth.VerifyEmail[models.User](r)
	switch {
	case errors.Is(err, urls.ErrExpired), errors.Is(err, urls.ErrInvalidSignature), errors.Is(err, auth.ErrInvalidVerificationLink):
		notice, routeErr := urls.Route(r, "verification.notice")
		if routeErr != nil {
			return web.Fail(routeErr)
		}

		return htmx.Redirect(r, web.Redirect(notice).With("status", invalidLink), "/")
	case err != nil:
		return web.Fail(err)
	}

	return redirectIntended(r, "Your email is verified.")
}

func redirectIntended(r *web.Request, status ...string) *web.Response {
	dashboard, err := urls.Route(r, "dashboard")
	if err != nil {
		return web.Fail(err)
	}
	res := auth.RedirectIntendedRoute("dashboard")
	if len(status) > 0 && status[0] != "" {
		res = res.With("status", status[0])
	}

	return htmx.Redirect(r, res, dashboard)
}
