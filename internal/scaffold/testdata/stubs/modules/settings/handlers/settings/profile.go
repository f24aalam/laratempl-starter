package settings

import (
	"context"

	"app/models"
	"app/resources/views/pages"
	"app/support/htmx"

	"github.com/f24aalam/laratempl"
	"go.laravel.com/auth"
	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

const profileSaved = "Profile updated."
const emailChanged = "Verify your new email address to continue."
const accountDeleted = "Your account has been deleted."

// resetCacheKey is the cache entry auth.SendResetLink writes. The helper that
// builds it is not exported. Deleting the user already makes the token unusable;
// removing the entry drops it immediately.
func resetCacheKey(id string) string {
	return "password_reset:web:" + id
}

type Profile struct {
	Name            string `json:"name"`
	Email           string `json:"email" transform:"lowercase"`
	CurrentPassword string `json:"current_password"`
}

func (f *Profile) Rules(r *web.Request) (validation.Rules, error) {
	user := auth.User[models.User](r)
	var ignore any
	current := ""
	if user != nil {
		ignore = user
		current = user.Email
	}
	rules := []validation.FieldRules{
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, model.Unique[models.User]().Ignore(ignore)),
	}
	if f.Email != current {
		rules = append(rules, rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword))
	}

	return validation.For(f, rules...), nil
}

type DeleteAccount struct {
	Password string `json:"password"`
}

func (f *DeleteAccount) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, auth.CurrentPassword))
}

func ProfileEdit(r *web.Request) *web.Response {
	return renderProfile(r, *r.User[models.User]())
}

func ProfileUpdate(r *web.Request) *web.Response {
	user := r.User[models.User]()
	form, err := r.Validate[Profile]()
	fragment := pages.ProfileForm(form.Name, form.Email, user.HasVerifiedEmail())
	if form.Email != user.Email {
		if res, stop := tooMany(r, "profile-email:"+user.AuthIdentifier(), "email", "Too many email change attempts. Please try again later.", fragment); stop {
			return res
		}
	}
	if err != nil {
		return htmx.Reject(r, err, fragment)
	}

	changing := form.Email != user.Email
	values := db.Values{"name": form.Name}
	if changing {
		values["email"] = form.Email
		values["email_verified_at"] = nil
	}
	if err := model.Update(r, user, values); err != nil {
		if db.IsUniqueViolation(err) {
			var fields validation.Errors
			fields.Add("email", "The email has already been taken.")

			return htmx.Reject(r, &web.InputError{Fields: fields}, pages.ProfileForm(form.Name, form.Email, user.HasVerifiedEmail()))
		}

		return web.Fail(err)
	}
	if !changing {
		if htmx.Request(r) {
			return laratempl.Render(r, pages.ProfileSaved(user.Name, user.Email, user.HasVerifiedEmail(), profileSaved))
		}

		return redirectTo(r, "profile.edit", profileSaved)
	}
	if err := auth.SendVerificationLink(r, user); err != nil {
		return web.Fail(err)
	}

	return redirectTo(r, "verification.notice", emailChanged)
}

func ProfileDestroy(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if res, stop := tooMany(r, "profile-delete:"+user.AuthIdentifier(), "password", "Too many account deletion attempts. Please try again later.", pages.DeleteAccountForm()); stop {
		return res
	}
	if _, err := r.Validate[DeleteAccount](); err != nil {
		return htmx.Reject(r, err, pages.DeleteAccountForm())
	}

	id := user.AuthIdentifier()
	if err := db.Transaction(r.Context(), func(ctx context.Context) error {
		if err := model.Delete(ctx, user); err != nil {
			return err
		}

		return cache.Forget(ctx, resetCacheKey(id))
	}); err != nil {
		return web.Fail(err)
	}

	// Database session stores drop the other rows now. Every store then
	// rejects the old session and remember cookie because the user is gone.
	r.Session().DestroyOtherSessions(id)
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	return redirectTo(r, "home", accountDeleted)
}
