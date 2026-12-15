package installer

import (
	"strings"
	"testing"
)

func TestConfigureBootstrap(t *testing.T) {
	content, ok := defaultFile("bootstrap/app.go")
	if !ok {
		t.Fatal("default bootstrap is not embedded")
	}
	got, err := ConfigureBootstrap("bootstrap/app.go", content, "app")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`"github.com/f24aalam/laratempl"`,
		"laratempl.New()",
	} {
		if !contains(string(got), want) {
			t.Errorf("bootstrap is missing %q:\n%s", want, got)
		}
	}
	for _, unwanted := range []string{"inertia", "resources.Views", "func share", `"go.laravel.com/web"`} {
		if contains(string(got), unwanted) {
			t.Errorf("bootstrap still contains %q:\n%s", unwanted, got)
		}
	}
	t.Logf("\n%s", got)

	again, err := ConfigureBootstrap("bootstrap/app.go", got, "app")
	if err != nil {
		t.Fatal(err)
	}
	if string(again) != string(got) {
		t.Fatalf("second run changed the file:\n%s", again)
	}
}

func TestConfigureBootstrapPreservesPackages(t *testing.T) {
	content, _ := defaultFile("bootstrap/app.go")
	withStarter := []byte(`
package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/routes"
	"app/services"

	laratemplstarter "github.com/f24aalam/laratempl-starter"
)

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{
			laratemplstarter.New(),
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {},
		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,
		Commands:   commands.All,
		Jobs:       jobs.All,
	}
}
`)
	got, err := ConfigureBootstrap("bootstrap/app.go", withStarter, "app")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"laratemplstarter.New()", "laratempl.New()"} {
		if !contains(string(got), want) {
			t.Errorf("bootstrap is missing %q:\n%s", want, got)
		}
	}
	if count := countOf(string(got), "laratempl.New()"); count != 1 {
		t.Fatalf("laratempl.New appears %d times:\n%s", count, got)
	}
	_ = content
}

func contains(haystack, needle string) bool {
	return len(needle) == 0 || (len(haystack) >= len(needle) && indexOf(haystack, needle) >= 0)
}

func indexOf(haystack, needle string) int {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return i
		}
	}
	return -1
}

func countOf(haystack, needle string) int {
	count := 0
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			count++
			i += len(needle) - 1
		}
	}
	return count
}

func TestConfigureBootstrapKeepsUnaliasedHyphenatedImport(t *testing.T) {
	content, ok := defaultFile("bootstrap/app.go")
	if !ok {
		t.Fatal("default bootstrap is not embedded")
	}
	source := strings.Replace(string(content), "import (", "import (\n\t\"github.com/f24aalam/laratempl-starter\"", 1)
	source = strings.Replace(source, "return laravel.Options{", "return laravel.Options{\n\t\tPackages: []laravel.Package{laratemplstarter.New()},", 1)
	got, err := ConfigureBootstrap("bootstrap/app.go", []byte(source), "app")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"github.com/f24aalam/laratempl-starter"`, "laratemplstarter.New()"} {
		if !strings.Contains(string(got), want) {
			t.Fatalf("bootstrap lost %q:\n%s", want, got)
		}
	}
}
