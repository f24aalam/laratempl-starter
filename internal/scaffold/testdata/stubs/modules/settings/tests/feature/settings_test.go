package feature_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func signIn(t *testing.T, client *laraveltest.Client, user models.User) {
	t.Helper()
	client.Post("/login", loginValues(user.Email, "password")).AssertRedirect("/dashboard")
}

func profileValues(name, email, current string) url.Values {
	values := url.Values{"name": {name}, "email": {email}}
	if current != "" {
		values.Set("current_password", current)
	}
	return values
}

func TestProfileNameUpdateKeepsVerification(t *testing.T) {
	client := authClient(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	signIn(t, client, user)

	client.From("/settings/profile").Patch("/settings/profile", profileValues("Ada Lovelace", user.Email, "")).
		AssertRedirect("/settings/profile").
		AssertSee("Profile updated.").
		AssertSee("Verified")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "name": "Ada Lovelace", "email": user.Email})
	saved, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil || saved.EmailVerifiedAt == nil || saved.Password != user.Password {
		t.Fatalf("profile update changed verification or password: %+v %v", saved, err)
	}
	emails.AssertQueuedTimes[auth.VerificationEmail](0)
	client.Get("/dashboard").AssertOK().AssertSee("Ada Lovelace")
}

func TestProfileRejectsInvalidAndDuplicateEmail(t *testing.T) {
	client := authClient(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	signIn(t, client, user)

	client.From("/settings/profile").Patch("/settings/profile", profileValues("", "not-an-email", "")).
		AssertRedirectBackWithErrors("name", "email").
		AssertSee("not-an-email")
	client.From("/settings/profile").Patch("/settings/profile", profileValues("Ada", strings.ToUpper(other.Email), "password")).
		AssertRedirectBackWithErrors("email").
		AssertSee("already been taken")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "name": user.Name, "email": user.Email})
	client.AssertDatabaseHas("users", db.Values{"id": other.ID, "name": other.Name, "email": other.Email})
}

func TestEmailChangeRequiresPasswordAndReverification(t *testing.T) {
	client := authClient(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	signIn(t, client, user)
	page := client.Get("/dashboard").AssertOK()
	previous, err := auth.VerificationLink(page.Request, &user)
	if err != nil {
		t.Fatal(err)
	}

	client.Get("/settings/profile").AssertOK().AssertDontSeeHTML(`id="profile-current-password"`)
	client.From("/settings/profile").Patch("/settings/profile", profileValues("Ada", "ada@example.com", "")).
		AssertRedirectBackWithErrors("current_password").
		AssertSee("Confirm email change").
		AssertSeeHTML(`id="profile-current-password"`)
	client.From("/settings/profile").Patch("/settings/profile", profileValues("Ada", "ada@example.com", "wrong-password")).
		AssertRedirectBackWithErrors("current_password").
		AssertSee("The password is incorrect.").
		AssertDontSee("wrong-password")
	client.Get("/dashboard").AssertOK()

	client.Patch("/settings/profile", profileValues("Ada", "Ada@Example.com", "password")).
		AssertRedirect("/email/verify").
		AssertSee("Verify your new email address").
		AssertSee("ada@example.com")
	saved, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil || saved.EmailVerifiedAt != nil || saved.Email != "ada@example.com" {
		t.Fatalf("email change = %+v %v", saved, err)
	}
	client.Get("/settings/profile").AssertRedirect("/email/verify")
	client.Get("/dashboard").AssertRedirect("/email/verify")

	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 || !sent[0].HasTo("ada@example.com") {
		t.Fatalf("verification email = %#v", sent)
	}
	previousLink, err := url.Parse(previous)
	if err != nil {
		t.Fatal(err)
	}
	client.Get(previousLink.RequestURI()).AssertRedirect("/email/verify").AssertSee("expired or is invalid")

	next, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	client.Get(next.RequestURI()).AssertRedirect("/dashboard").AssertSee("Your email is verified.")
	client.Get("/dashboard").AssertOK().AssertSee("Ada")
}

func TestUsersCannotUpdateAnotherProfile(t *testing.T) {
	client := authClient(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	signIn(t, client, user)

	client.Patch("/settings/profile", url.Values{
		"name": {user.Name}, "email": {user.Email}, "id": {"999"}, "password": {"injected"},
	}).AssertRedirect("/settings/profile")
	client.AssertDatabaseHas("users", db.Values{"id": other.ID, "name": other.Name, "email": other.Email, "password": other.Password})
	saved, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil || saved.Password != user.Password {
		t.Fatalf("profile write changed the password hash: %v", err)
	}
}

func TestProfileHTMXAndMethodOverride(t *testing.T) {
	client := authClient(t)
	user := client.Create(factories.User)
	signIn(t, client, user)
	hx := client.WithHeader("HX-Request", "true")

	hx.Post("/settings/profile", url.Values{"_method": {"PATCH"}, "name": {""}, "email": {"bad"}}).
		AssertStatus(http.StatusUnprocessableEntity).
		AssertSeeHTML(`id="profile-form"`).
		AssertSeeHTML(`value="bad"`).
		AssertDontSeeHTML("<html")

	hx.Patch("/settings/profile", profileValues("Grace Hopper", "grace@example.com", "")).
		AssertStatus(http.StatusUnprocessableEntity).
		AssertSee("Confirm email change").
		AssertSeeHTML(`id="profile-current-password"`).
		AssertDontSeeHTML("<html")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email": user.Email})

	hx.Post("/settings/profile", url.Values{"_method": {"PATCH"}, "name": {"Grace Hopper"}, "email": {user.Email}}).
		AssertOK().
		AssertSee("Profile updated.").
		AssertSeeHTML(`id="app-notifications" hx-swap-oob="innerHTML"`).
		AssertSeeHTML(`value="Grace Hopper"`).
		AssertDontSeeHTML("<html")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "name": "Grace Hopper"})
}

func TestPasswordChange(t *testing.T) {
	client := authClient(t)
	user := client.Create(factories.User)
	phone := client.NewBrowser()
	client.Post("/login", loginValues(user.Email, "password")).AssertRedirect("/dashboard")
	phoneValues := loginValues(user.Email, "password")
	phoneValues.Set("remember", "on")
	phone.Post("/login", phoneValues).AssertRedirect("/dashboard").AssertCookiePresent("remember_web")

	client.From("/settings/password").Put("/settings/password", url.Values{
		"current_password": {"wrong"}, "password": {"replacement-password"}, "password_confirmation": {"replacement-password"},
	}).AssertRedirectBackWithErrors("current_password").AssertDontSee("wrong").AssertDontSee("replacement-password")

	client.From("/settings/password").Put("/settings/password", url.Values{
		"current_password": {"password"}, "password": {"short"}, "password_confirmation": {"short"},
	}).AssertRedirectBackWithErrors("password").AssertSee("at least 8 characters").AssertDontSee("short")

	client.From("/settings/password").Put("/settings/password", url.Values{
		"current_password": {"password"}, "password": {"replacement-password"}, "password_confirmation": {"other-password"},
	}).AssertRedirectBackWithErrors("password").AssertSee("confirmation does not match").AssertDontSee("replacement-password")

	long := strings.Repeat("a", hash.MaxBytes+1)
	client.From("/settings/password").Put("/settings/password", url.Values{
		"current_password": {"password"}, "password": {long}, "password_confirmation": {long},
	}).AssertRedirectBackWithErrors("password").AssertSee("72 bytes").AssertDontSee(long)

	client.Put("/settings/password", url.Values{
		"current_password": {"password"}, "password": {"replacement-password"}, "password_confirmation": {"replacement-password"},
	}).AssertRedirect("/settings/password").AssertSee("Your password has been updated.").AssertDontSee("replacement-password")

	client.Get("/dashboard").AssertOK().AssertSee(user.Name)
	phone.Get("/dashboard").AssertRedirect("/login").AssertGuest().AssertCookieExpired("remember_web")

	client.Post("/logout", nil).AssertRedirect("/")
	client.From("/login").Post("/login", loginValues(user.Email, "password")).AssertRedirectBackWithErrors("email")
	client.Post("/login", loginValues(user.Email, "replacement-password")).AssertRedirect("/dashboard")
}

func TestPasswordChangeKeepsTheCurrentRememberCookie(t *testing.T) {
	client := authClient(t)
	user := client.Create(factories.User)
	values := loginValues(user.Email, "password")
	values.Set("remember", "on")
	client.Post("/login", values).AssertRedirect("/dashboard").AssertCookiePresent("remember_web")

	client.Post("/settings/password", url.Values{
		"_method": {"PUT"}, "current_password": {"password"}, "password": {"replacement-password"}, "password_confirmation": {"replacement-password"},
	}).AssertRedirect("/settings/password")
	client.SetCookie("laravel_session", "")
	client.Get("/dashboard").AssertOK().AssertSee(user.Name)
}

func TestPasswordChangeIsRateLimited(t *testing.T) {
	client := authClient(t)
	user := client.Create(factories.User)
	signIn(t, client, user)
	for range 5 {
		client.From("/settings/password").Put("/settings/password", url.Values{
			"current_password": {"wrong"}, "password": {"replacement-password"}, "password_confirmation": {"replacement-password"},
		}).AssertRedirectBackWithErrors("current_password")
	}
	client.From("/settings/password").Put("/settings/password", url.Values{
		"current_password": {"password"}, "password": {"replacement-password"}, "password_confirmation": {"replacement-password"},
	}).AssertRedirectBackWithErrors("current_password").AssertSee("Too many password change attempts.")
	client.Post("/logout", nil)
	client.Post("/login", loginValues(user.Email, "password")).AssertRedirect("/dashboard")
}

func TestHTMXPasswordChangeDoesNotRepopulatePasswords(t *testing.T) {
	client := authClient(t)
	user := client.Create(factories.User)
	signIn(t, client, user)

	client.WithHeader("HX-Request", "true").Post("/settings/password", url.Values{
		"_method": {"PUT"}, "current_password": {"wrong"}, "password": {"replacement-password"}, "password_confirmation": {"replacement-password"},
	}).AssertStatus(http.StatusUnprocessableEntity).
		AssertSeeHTML(`id="password-form"`).
		AssertDontSee("wrong").
		AssertDontSee("replacement-password").
		AssertDontSeeHTML("<html")
}

func TestDatabaseSessionsKeepOnlyThePasswordChanger(t *testing.T) {
	client := tests.New(t, laraveltest.RefreshDatabase, laraveltest.Env(map[string]string{
		"SESSION_DRIVER": "database",
	}))
	user := client.Create(factories.User)
	phone := client.NewBrowser()
	client.Post("/login", loginValues(user.Email, "password")).AssertRedirect("/dashboard")
	phone.Post("/login", loginValues(user.Email, "password")).AssertRedirect("/dashboard")

	count := func() int {
		t.Helper()
		n, err := db.Table("sessions").Where("user_id", "=", user.ID).Count(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if count() != 2 {
		t.Fatalf("sessions before change = %d, want 2", count())
	}
	client.Put("/settings/password", url.Values{
		"current_password": {"password"}, "password": {"replacement-password"}, "password_confirmation": {"replacement-password"},
	}).AssertRedirect("/settings/password")
	if count() != 1 {
		t.Fatalf("sessions after change = %d, want 1", count())
	}
	client.Get("/dashboard").AssertOK()
	phone.Get("/dashboard").AssertRedirect("/login")
}

func TestAccountDeletion(t *testing.T) {
	client := authClient(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	client.From("/forgot-password").Post("/forgot-password", url.Values{"email": {user.Email}}).AssertRedirect("/forgot-password")
	reset := emails.Queued[auth.ResetPasswordEmail]()
	if len(reset) != 1 {
		t.Fatal("expected a reset email")
	}
	link, err := url.Parse(reset[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	token := strings.TrimPrefix(link.Path, "/reset-password/")

	values := loginValues(user.Email, "password")
	values.Set("remember", "on")
	client.Post("/login", values).AssertRedirect("/dashboard").AssertCookiePresent("remember_web")
	phone := client.NewBrowser()
	phone.Post("/login", values).AssertRedirect("/dashboard").AssertCookiePresent("remember_web")

	client.From("/settings/profile").Post("/settings/profile", url.Values{"_method": {"DELETE"}, "password": {"wrong"}}).
		AssertRedirectBackWithErrors("password").
		AssertSee("The password is incorrect.").
		AssertDontSee("wrong")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID})

	client.WithHeader("Sec-Fetch-Site", "cross-site").
		Post("/settings/profile", url.Values{"_method": {"DELETE"}, "password": {"password"}}).
		AssertForbidden()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID})

	client.Post("/settings/profile", url.Values{
		"_method": {"DELETE"}, "password": {"password"}, "id": {other.Email},
	}).AssertRedirect("/").
		AssertSee("Your account has been deleted.").
		AssertGuest().
		AssertCookieExpired("remember_web")
	client.Get("/dashboard").AssertRedirect("/login").AssertGuest()
	client.AssertDatabaseMissing("users", db.Values{"id": user.ID})
	client.AssertDatabaseHas("users", db.Values{"id": other.ID, "email": other.Email})
	phone.Get("/dashboard").AssertRedirect("/login").AssertGuest().AssertCookieExpired("remember_web")

	client.From("/login").Post("/login", loginValues(user.Email, "password")).AssertRedirectBackWithErrors("email").AssertGuest()
	client.From(link.RequestURI()).Post("/reset-password", url.Values{
		"token": {token}, "email": {user.Email}, "password": {"replacement-password"}, "password_confirmation": {"replacement-password"},
	}).AssertRedirectBackWithErrors("email").AssertGuest()
	client.AssertDatabaseMissing("users", db.Values{"email": user.Email})
	client.Post("/login", loginValues(other.Email, "password")).AssertRedirect("/dashboard")
}

func TestAccountDeletionIsRateLimited(t *testing.T) {
	client := authClient(t)
	user := client.Create(factories.User)
	signIn(t, client, user)
	for range 5 {
		client.From("/settings/profile").Post("/settings/profile", url.Values{"_method": {"DELETE"}, "password": {"wrong"}}).
			AssertRedirectBackWithErrors("password")
	}
	client.From("/settings/profile").Post("/settings/profile", url.Values{"_method": {"DELETE"}, "password": {"password"}}).
		AssertRedirectBackWithErrors("password").
		AssertSee("Too many account deletion attempts.")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID})
}

func TestHTMXAccountDeletionRedirects(t *testing.T) {
	client := authClient(t)
	user := client.Create(factories.User)
	signIn(t, client, user)

	client.WithHeader("HX-Request", "true").WithoutRedirects().Post("/settings/profile", url.Values{
		"_method": {"DELETE"}, "password": {"nope"},
	}).AssertStatus(http.StatusUnprocessableEntity).
		AssertSeeHTML(`id="delete-account-form"`).
		AssertDontSee("nope").
		AssertDontSeeHTML("<html")

	client.WithHeader("HX-Request", "true").WithoutRedirects().Post("/settings/profile", url.Values{
		"_method": {"DELETE"}, "password": {"password"},
	}).AssertStatus(http.StatusNoContent).
		AssertHeaderContains("Hx-Redirect", "/").
		AssertDontSeeHTML("<html")
	client.AssertDatabaseMissing("users", db.Values{"id": user.ID})
}

func TestSettingsRequireAVerifiedUser(t *testing.T) {
	client := authClient(t)
	for _, path := range []string{"/dashboard", "/settings/profile", "/settings/password", "/settings/appearance"} {
		client.Get(path).AssertRedirect("/login")
		client.WithHeader("HX-Request", "true").WithoutRedirects().Get(path).
			AssertStatus(http.StatusNoContent).
			AssertHeaderContains("Hx-Redirect", "/login").
			AssertDontSeeHTML("<html")
	}

	unverified := authClient(t)
	user := unverified.Create(factories.User.State(factories.Unverified))
	signIn(t, unverified, user)
	client = unverified
	client.Get("/email/verify").AssertOK().AssertDontSee("Profile")
	for _, path := range []string{"/dashboard", "/settings/profile", "/settings/password", "/settings/appearance"} {
		client.Get(path).AssertRedirect("/email/verify")
		client.WithHeader("HX-Request", "true").WithoutRedirects().Get(path).
			AssertStatus(http.StatusNoContent).
			AssertHeaderContains("Hx-Redirect", "/email/verify")
	}
	client.Get("/email/verify").AssertOK()
	client.Post("/logout", nil).AssertRedirect("/")

	verified := client.Create(factories.User)
	signIn(t, client, verified)
	client.Get("/email/verify").AssertRedirect("/dashboard")
	client.Get("/settings/profile").AssertOK().AssertSee(verified.Name).AssertSee("Delete account")
	client.Get("/settings/password").AssertOK().AssertSee("Update password")
	client.Get("/settings/appearance").AssertOK().AssertSee("System")
	client.Get("/dashboard").AssertOK().AssertSee("Signed in as " + verified.Name)
}

func TestExpiredSessionsCannotOpenSettings(t *testing.T) {
	client := authClient(t)
	user := client.Create(factories.User)
	signIn(t, client, user)
	client.Travel(121 * time.Minute)
	client.Get("/settings/profile").AssertRedirect("/login").AssertGuest()
	client.Get("/dashboard").AssertRedirect("/login")

	remembered := authClient(t)
	account := remembered.Create(factories.User)
	values := loginValues(account.Email, "password")
	values.Set("remember", "on")
	remembered.Post("/login", values).AssertRedirect("/dashboard")
	remembered.Travel(121 * time.Minute)
	remembered.Get("/dashboard").AssertOK().AssertSee(account.Name)
}

func TestExpiredDatabaseSessionsCannotOpenSettings(t *testing.T) {
	client := tests.New(t, laraveltest.RefreshDatabase, laraveltest.Env(map[string]string{
		"SESSION_DRIVER": "database",
	}))
	user := client.Create(factories.User)
	client.Post("/login", loginValues(user.Email, "password")).AssertRedirect("/dashboard")
	client.Travel(121 * time.Minute)
	client.Get("/settings/profile").AssertRedirect("/login").AssertGuest()
	client.Get("/dashboard").AssertRedirect("/login")
}
