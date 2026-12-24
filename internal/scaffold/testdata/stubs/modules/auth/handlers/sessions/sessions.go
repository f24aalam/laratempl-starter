package sessions

import (
	"errors"
	"strings"

	"app/resources/views/pages"
	"app/support/htmx"

	"github.com/f24aalam/laratempl"
	"go.laravel.com/auth"
	"go.laravel.com/rate"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Create(r *web.Request) *web.Response {
	return laratempl.Render(r, pages.LoginPage())
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return htmx.Reject(r, err, pages.LoginForm(form.Email, form.Remember))
	}

	limit := rate.PerMinute(5)
	key := "login:" + strings.ToLower(form.Email) + "|" + r.IPNetwork()
	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return htmx.Reject(r, tooMany.On("email", "Too many login attempts. Please try again later."), pages.LoginForm(form.Email, form.Remember))
		}

		return web.Fail(err)
	}

	if err := auth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
		if hitErr := rate.Hit(r, key, limit); hitErr != nil {
			return web.Fail(hitErr)
		}

		return htmx.Reject(r, err, pages.LoginForm(form.Email, form.Remember))
	}
	_ = rate.Clear(r, key)

	return redirectIntended(r, "dashboard")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	home, err := urls.Route(r, "home")
	if err != nil {
		return web.Fail(err)
	}

	return htmx.Redirect(r, web.Redirect(home), "/")
}

func redirectIntended(r *web.Request, fallback string) *web.Response {
	location, err := urls.Route(r, fallback)
	if err != nil {
		return web.Fail(err)
	}

	return htmx.Redirect(r, auth.RedirectIntendedRoute(fallback), location)
}
