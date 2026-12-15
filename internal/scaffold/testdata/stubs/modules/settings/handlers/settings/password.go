package settings

import (
	"app/models"
	"app/resources/views/pages"
	"app/support/htmx"

	"github.com/f24aalam/laratempl"
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

const passwordSaved = "Your password has been updated."

type ChangePassword struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *ChangePassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func PasswordEdit(r *web.Request) *web.Response {
	return renderPassword(r)
}

func PasswordUpdate(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if res, stop := tooMany(r, "password-change:"+user.AuthIdentifier(), "current_password", "Too many password change attempts. Please try again later.", pages.PasswordForm()); stop {
		return res
	}
	form, err := r.Validate[ChangePassword]()
	if err != nil {
		return htmx.Reject(r, err, pages.PasswordForm())
	}

	// UpdatePassword keeps this session, rewrites its password fingerprint,
	// and asks session stores that index by user id to delete the other rows.
	// Remember cookies on other devices stop matching because the fingerprint
	// covers the password hash. A remember cookie on this request is reissued
	// for the new hash.
	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}
	if htmx.Request(r) {
		return laratempl.Render(r, pages.PasswordSaved(passwordSaved))
	}

	return redirectTo(r, "password.edit", passwordSaved)
}
