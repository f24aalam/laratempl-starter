package feature_test

import (
	"html"
	"regexp"
	"testing"

	"go.laravel.com/webtest"

	"app/tests"
)

func TestTheWelcomePageRenders(t *testing.T) {
	tests.New(t).Get("/").AssertOK().
		AssertHeader("Content-Type", "text/html; charset=utf-8").
		AssertSeeHTML("<title>LaraTempl</title>").
		AssertSee("Create an account").
		AssertSee("Log in").
		AssertDontSee("Phase 2 frontend foundation")
}

var csrfFieldPattern = regexp.MustCompile(`<input type="hidden" name="_token" value="([^"]+)" autocomplete="off">`)

func demoToken(t *testing.T, page *webtest.Response) string {
	t.Helper()
	match := csrfFieldPattern.FindStringSubmatch(page.Body)
	if len(match) != 2 {
		t.Fatal("demo form is missing a CSRF field")
	}
	if page.Request == nil || !page.Request.HasSession() {
		t.Fatal("demo page was rendered without a Laravel session")
	}
	token := page.Request.Session().Token()
	if html.UnescapeString(match[1]) != token {
		t.Fatal("the demo form CSRF field does not match the session token")
	}
	return html.UnescapeString(match[1])
}
