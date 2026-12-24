package passwords

import (
	"errors"

	"app/models"
	"app/resources/views/pages"
	"app/support/htmx"

	"github.com/f24aalam/laratempl"
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/rate"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

const resetStatus = "If that email has an account, we've sent it a reset link."

type ForgotPassword struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *ForgotPassword) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email))
}

type NewPassword struct {
	Token    string `json:"token"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *NewPassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Create(r *web.Request) *web.Response {
	return laratempl.Render(r, pages.ForgotPasswordPage())
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ForgotPassword]()
	if err != nil {
		return htmx.Reject(r, err, pages.ForgotPasswordForm(form.Email))
	}

	limit := rate.PerMinute(5)
	if _, err := rate.Attempt(r, "password-email:"+r.IPNetwork(), limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return htmx.Reject(r, tooMany.On("email", "Too many password reset attempts. Please try again later."), pages.ForgotPasswordForm(form.Email))
		}

		return web.Fail(err)
	}

	if err := auth.SendResetLink[models.User](r, form.Email); err != nil {
		return web.Fail(err)
	}
	if htmx.Request(r) {
		return laratempl.Render(r, pages.ForgotPasswordResult(form.Email, resetStatus))
	}

	return web.Back().With("status", resetStatus)
}

func Edit(r *web.Request) *web.Response {
	token := r.PathValue("token")
	email := r.URL.Query().Get("email")
	user, err := auth.ValidateResetToken[models.User](r, email, token)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return laratempl.Render(r, pages.ResetLinkExpired())
	}

	return laratempl.Render(r, pages.ResetPasswordPage(token, email))
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[NewPassword]()
	if err != nil {
		return htmx.Reject(r, err, pages.ResetPasswordForm(form.Token, form.Email))
	}

	if _, err := auth.ResetPassword[models.User](r, form.Email, form.Token, form.Password); err != nil {
		return htmx.Reject(r, err, pages.ResetPasswordForm(form.Token, form.Email))
	}

	login, err := urls.Route(r, "login")
	if err != nil {
		return web.Fail(err)
	}

	return htmx.Redirect(r, web.Redirect(login).With("status", "Your password has been reset."), "/")
}
