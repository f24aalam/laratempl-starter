package registrations

import (
	"errors"

	"app/models"
	"app/resources/views/pages"
	"app/support/htmx"

	"github.com/f24aalam/laratempl"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type SignUp struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *SignUp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Create(r *web.Request) *web.Response {
	return laratempl.Render(r, pages.RegisterPage())
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SignUp]()
	if err != nil {
		return htmx.Reject(r, err, pages.RegisterForm(form.Name, form.Email))
	}

	limit := rate.PerMinute(5)
	if _, err := rate.Attempt(r, "register:"+r.IPNetwork(), limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return htmx.Reject(r, tooMany.On("email", "Too many registration attempts. Please try again later."), pages.RegisterForm(form.Name, form.Email))
		}

		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Password: hashed}
	if err := model.Create(r, &user); err != nil {
		if db.IsUniqueViolation(err) {
			var fields validation.Errors
			fields.Add("email", "The email has already been taken.")

			return htmx.Reject(r, &web.InputError{Fields: fields}, pages.RegisterForm(form.Name, form.Email))
		}

		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}
	if err := auth.SendVerificationLink(r, &user); err != nil {
		return web.Fail(err)
	}

	notice, err := urls.Route(r, "verification.notice")
	if err != nil {
		return web.Fail(err)
	}

	return htmx.Redirect(r, web.Redirect(notice), "/")
}
