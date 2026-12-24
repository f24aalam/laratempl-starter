package feature_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func authClient(t *testing.T) *laraveltest.Client {
	t.Helper()

	return tests.New(t, laraveltest.RefreshDatabase)
}

func loginValues(email, password string) url.Values {
	return url.Values{"email": {email}, "password": {password}}
}

func TestUsersCanLogInAndOut(t *testing.T) {
	client := authClient(t)
	user := client.Create(factories.User)
	guest := client.Get("/login").AssertOK().AssertSee("Log in").AssertSeeHTML(`hx-history="false"`)
	beforeID := guest.Request.Session().ID()
	beforeToken := guest.Request.Session().Token()

	session := client.Get("/login").Cookie("laravel_session")
	if session == nil || !session.HttpOnly || session.SameSite != http.SameSiteLaxMode || session.Secure {
		t.Fatalf("session cookie = %#v", session)
	}

	loggedIn := client.WithoutRedirects().Post("/login", loginValues(user.Email, "password")).AssertRedirect("/dashboard")
	if loggedIn.Request.Session().ID() == beforeID || loggedIn.Request.Session().Token() == beforeToken {
		t.Fatal("login left the session id or CSRF token unchanged")
	}
	client.Get("/dashboard").AssertOK().AssertSee(user.Name).AssertHeader("Cache-Control", "no-store")

	client.Post("/logout", nil).AssertRedirect("/").AssertGuest()
	client.Get("/dashboard").AssertRedirect("/login")
	client.ActingAs(&user).Get("/logout").AssertStatus(http.StatusMethodNotAllowed)
}

func TestRememberMeSetsAndClearsTheRememberCookie(t *testing.T) {
	client := authClient(t)
	user := client.Create(factories.User)
	values := loginValues(user.Email, "password")
	values.Set("remember", "on")

	client.Post("/login", values).AssertRedirect("/dashboard").AssertAuthenticatedAs(&user).AssertCookiePresent("remember_web")
	client.Post("/logout", nil).AssertRedirect("/").AssertGuest().AssertCookieExpired("remember_web")
}

func TestLoginRejectsInvalidCredentialsAndInput(t *testing.T) {
	client := authClient(t)
	user := client.Create(factories.User)

	client.From("/login").Post("/login", loginValues(user.Email, "wrong-password")).
		AssertRedirectBackWithErrors("email").
		AssertSee("These credentials do not match our records.").
		AssertDontSee("wrong-password").
		AssertDontSee("No account")
	client.From("/login").Post("/login", url.Values{"email": {"not-an-email"}, "password": {""}}).
		AssertRedirectBackWithErrors("email", "password")
}

func TestLoginIsRateLimited(t *testing.T) {
	client := authClient(t)
	user := client.Create(factories.User)
	for range 5 {
		client.From("/login").Post("/login", loginValues(user.Email, "wrong-password")).AssertRedirectBackWithErrors("email")
	}

	client.From("/login").Post("/login", loginValues(user.Email, "password")).
		AssertRedirectBackWithErrors("email").
		AssertSee("Too many login attempts.").
		AssertGuest()
}

func TestLoginRateLimitIsSharedWithinIPv6Network(t *testing.T) {
	client := authClient(t)
	user := client.Create(factories.User)
	for range 5 {
		client.WithIP("2001:db8:1::1").From("/login").
			Post("/login", loginValues(user.Email, "wrong-password")).
			AssertRedirectBackWithErrors("email")
	}

	client.WithIP("2001:db8:1::2").From("/login").
		Post("/login", loginValues(user.Email, "password")).
		AssertRedirectBackWithErrors("email").
		AssertSee("Too many login attempts.").
		AssertGuest()
	client.WithIP("2001:db8:2::1").Post("/login", loginValues(user.Email, "password")).
		AssertRedirect("/dashboard")
}

func TestLoginReturnsToTheIntendedPageAndIgnoresOtherSites(t *testing.T) {
	client := authClient(t)
	user := client.Create(factories.User)
	client.Get("/dashboard").AssertRedirect("/login")
	client.Post("/login", loginValues(user.Email, "password")).AssertRedirect("/dashboard").AssertSee(user.Name)

	other := authClient(t)
	account := other.Create(factories.User)
	redirect := other.WithSession(map[string]any{"url.intended": "https://evil.example/phish"}).
		WithoutRedirects().
		Post("/login", loginValues(account.Email, "password")).
		AssertRedirectToRoute("dashboard")
	if strings.Contains(redirect.Header.Get("Location"), "evil.example") {
		t.Fatalf("login redirected off site to %s", redirect.Header.Get("Location"))
	}
}

func TestHTMXLoginValidationAndRedirect(t *testing.T) {
	client := authClient(t)
	user := client.Create(factories.User)
	page := client.Get("/login").AssertOK()
	token := demoToken(t, page)
	hx := client.WithHeader("HX-Request", "true")

	hx.Post("/login", url.Values{"email": {user.Email}, "password": {"nope"}}).
		AssertStatus(http.StatusUnprocessableEntity).
		AssertSeeHTML(`id="login-form"`).
		AssertSeeHTML(`value="` + user.Email + `"`).
		AssertDontSee("nope").
		AssertDontSeeHTML("<html")

	hx.WithHeader("Sec-Fetch-Site", "cross-site").
		Post("/login", loginValues(user.Email, "password")).
		AssertForbidden().
		AssertHeader("X-CSRF-Error", "token-mismatch")

	hx.WithHeader("Sec-Fetch-Site", "cross-site").
		WithoutRedirects().
		Post("/login", url.Values{"_token": {token}, "email": {user.Email}, "password": {"password"}}).
		AssertStatus(http.StatusNoContent).
		AssertHeaderContains("Hx-Redirect", "/dashboard").
		AssertDontSeeHTML("<html")
}

func TestGuestHTMXRequestsRedirectInsteadOfSwapping(t *testing.T) {
	client := authClient(t)
	client.WithHeader("HX-Request", "true").WithoutRedirects().Post("/logout", nil).
		AssertStatus(http.StatusNoContent).
		AssertHeaderContains("Hx-Redirect", "/login").
		AssertDontSee("Log in")
}

func TestUsersCanRegister(t *testing.T) {
	client := authClient(t)
	emails := mailtest.New(client)

	client.Post("/register", url.Values{
		"name":                  {"Ada Lovelace"},
		"email":                 {"Ada@Example.com"},
		"password":              {"correct-horse"},
		"password_confirmation": {"correct-horse"},
	}).AssertRedirect("/email/verify").AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{"email": "ada@example.com", "name": "Ada Lovelace"})
	emails.AssertQueued(func(message auth.VerificationEmail, email mail.QueuedEmail) bool {
		return email.HasTo("ada@example.com") && strings.Contains(message.URL, "/email/verify/")
	})
	client.Get("/email/verify").AssertOK().AssertSee("ada@example.com").AssertSee("Log out")
	client.Get("/dashboard").AssertRedirect("/email/verify")
}

func TestRegistrationRejectsInvalidAccounts(t *testing.T) {
	client := authClient(t)
	existing := client.Create(factories.User)

	client.From("/register").Post("/register", url.Values{
		"name":                  {"Ada"},
		"email":                 {existing.Email},
		"password":              {"correct-horse"},
		"password_confirmation": {"correct-horse"},
	}).AssertRedirectBackWithErrors("email").AssertSee("already been taken")

	client.From("/register").Post("/register", url.Values{
		"name":                  {"Ada"},
		"email":                 {"not-an-email"},
		"password":              {"short"},
		"password_confirmation": {"short"},
	}).AssertRedirectBackWithErrors("email", "password").AssertSee("at least 8 characters").AssertDontSee("short")

	client.From("/register").Post("/register", url.Values{
		"name":                  {"Ada"},
		"email":                 {"ada@example.com"},
		"password":              {"correct-horse"},
		"password_confirmation": {"other-horse"},
	}).AssertRedirectBackWithErrors("password").AssertSee("confirmation does not match").AssertDontSee("correct-horse")
}

func TestTheUsersTableRejectsADuplicateEmail(t *testing.T) {
	client := authClient(t)
	user := client.Create(factories.User)
	err := model.Create(client.Context(), &models.User{Name: "Other", Email: user.Email, Password: user.Password})
	if !db.IsUniqueViolation(err) {
		t.Fatalf("duplicate email error = %v", err)
	}
}

func TestPasswordReset(t *testing.T) {
	client := authClient(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.From("/forgot-password").Post("/forgot-password", url.Values{"email": {"missing@example.com"}}).
		AssertRedirectBack().
		AssertSee("If that email has an account")
	emails.AssertNotSent[auth.ResetPasswordEmail]()

	client.From("/forgot-password").Post("/forgot-password", url.Values{"email": {user.Email}}).
		AssertRedirectBack().
		AssertSee("If that email has an account")
	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) != 1 || !sent[0].HasTo(user.Email) {
		t.Fatalf("reset email = %#v", sent)
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	token := strings.TrimPrefix(link.Path, "/reset-password/")
	if token == "" || strings.Contains(token, user.Password) {
		t.Fatal("reset link did not include a token path")
	}

	client.Get(link.RequestURI()).AssertOK().AssertSee("Choose a new password").AssertSee(user.Email)
	client.From(link.RequestURI()).Post("/reset-password", url.Values{
		"token":                 {token},
		"email":                 {user.Email},
		"password":              {"replacement-password"},
		"password_confirmation": {"replacement-password"},
	}).AssertRedirect("/login").AssertSee("Your password has been reset.").AssertGuest()

	client.From("/login").Post("/login", loginValues(user.Email, "password")).AssertRedirectBackWithErrors("email")
	client.Post("/login", loginValues(user.Email, "replacement-password")).AssertRedirect("/dashboard")
	client.Post("/logout", nil)

	client.From(link.RequestURI()).Post("/reset-password", url.Values{
		"token":                 {token},
		"email":                 {user.Email},
		"password":              {"another-password"},
		"password_confirmation": {"another-password"},
	}).AssertRedirectBackWithErrors("email").AssertSee("This password reset token is invalid.")
}

func TestPasswordResetRejectsExpiredAndTamperedTokens(t *testing.T) {
	client := authClient(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	client.From("/forgot-password").Post("/forgot-password", url.Values{"email": {user.Email}}).AssertRedirectBack()
	sent := emails.Queued[auth.ResetPasswordEmail]()
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}

	client.Travel(61 * time.Minute)
	client.Get(link.RequestURI()).AssertOK().AssertSee("This reset link is not valid")

	fresh := authClient(t)
	freshMail := mailtest.New(fresh)
	account := fresh.Create(factories.User)
	fresh.From("/forgot-password").Post("/forgot-password", url.Values{"email": {account.Email}})
	next := freshMail.Queued[auth.ResetPasswordEmail]()
	tampered, err := url.Parse(next[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	tampered.Path += "x"
	fresh.Get(tampered.RequestURI()).AssertOK().AssertSee("This reset link is not valid")
}

func TestPasswordResetIsRateLimited(t *testing.T) {
	client := authClient(t)
	for range 5 {
		client.From("/forgot-password").Post("/forgot-password", url.Values{"email": {"person@example.com"}}).AssertRedirectBack()
	}
	client.From("/forgot-password").Post("/forgot-password", url.Values{"email": {"person@example.com"}}).
		AssertRedirectBackWithErrors("email").
		AssertSee("Too many password reset attempts.")
}

func TestHTMXPasswordResetKeepsTheConfirmationInThePage(t *testing.T) {
	client := authClient(t)
	hx := client.WithHeader("HX-Request", "true")
	hx.Post("/forgot-password", url.Values{"email": {"person@example.com"}}).
		AssertOK().
		AssertSeeHTML(`id="forgot-form"`).
		AssertSeeHTML(`id="app-notifications" hx-swap-oob="innerHTML"`).
		AssertSee("If that email has an account").
		AssertDontSeeHTML("<html")
}

func TestUsersCanVerifyTheirEmail(t *testing.T) {
	client := authClient(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))

	client.Post("/login", loginValues(user.Email, "password")).AssertRedirect("/dashboard")
	client.From("/email/verify").Post("/email/verification-notification", nil).AssertRedirect("/email/verify")
	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 || !sent[0].HasTo(user.Email) {
		t.Fatalf("verification email = %#v", sent)
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}

	client.Get(link.RequestURI()).AssertRedirect("/dashboard").AssertSee("Your email is verified.").AssertSee(user.Name)
	client.Get("/dashboard").AssertOK().AssertSee(user.Name)
	client.Post("/email/verification-notification", nil).AssertRedirect("/dashboard")
	emails.AssertQueuedTimes[auth.VerificationEmail](1)
}

func TestVerificationRejectsBadLinks(t *testing.T) {
	client := authClient(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))
	other := client.Create(factories.User.State(factories.Unverified))
	signedIn := client.ActingAs(&user)
	signedIn.From("/email/verify").Post("/email/verification-notification", nil)
	sent := emails.Queued[auth.VerificationEmail]()
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}

	tampered, err := url.Parse(link.RequestURI())
	if err != nil {
		t.Fatal(err)
	}
	tampered.Path += "x"
	signedIn.Get(tampered.RequestURI()).AssertRedirect("/email/verify").AssertSee("expired or is invalid")

	client.ActingAs(&other).Get(link.RequestURI()).AssertRedirect("/email/verify").AssertSee("expired or is invalid")

	client.Travel(61 * time.Minute)
	signedIn.Get(link.RequestURI()).AssertRedirect("/email/verify").AssertSee("expired or is invalid")
	signedIn.Get("/dashboard").AssertRedirect("/email/verify")
}

func TestVerificationResendIsRateLimited(t *testing.T) {
	client := authClient(t)
	user := client.Create(factories.User.State(factories.Unverified))
	authed := client.ActingAs(&user).From("/email/verify")
	for range 6 {
		authed.Post("/email/verification-notification", nil).AssertRedirect("/email/verify")
	}
	authed.WithoutRedirects().Post("/email/verification-notification", nil).AssertStatus(http.StatusTooManyRequests)
}

func TestAuthenticatedVisitorsSkipGuestPages(t *testing.T) {
	client := authClient(t)
	user := client.Create(factories.User)
	authed := client.ActingAs(&user)
	authed.Get("/login").AssertRedirect("/dashboard")
	authed.Get("/register").AssertRedirect("/dashboard")
	authed.Get("/forgot-password").AssertRedirect("/dashboard")
}
