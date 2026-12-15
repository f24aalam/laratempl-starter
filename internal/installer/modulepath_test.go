package installer

import (
	"strings"
	"testing"
)

func TestRewriteModulePathGo(t *testing.T) {
	source := `package handlers

import (
	"app/models"
	"app/support/htmx"
	"go.laravel.com/web"
	"myapp/extras"
)

var _ = htmx.Request
var _ = models.User{}
var _ = web.HTML
`
	for _, target := range []string{"example.com", "example.com/acme/app", "github.com/acme/nested/module"} {
		got, err := RewriteModulePath("handlers/show.go", []byte(source), target)
		if err != nil {
			t.Fatal(err)
		}
		text := string(got)
		for _, want := range []string{`"` + target + `/models"`, `"` + target + `/support/htmx"`, `"go.laravel.com/web"`, `"myapp/extras"`} {
			if !strings.Contains(text, want) {
				t.Errorf("target %q: output is missing %q:\n%s", target, want, text)
			}
		}
		if strings.Contains(text, `"app/`) {
			t.Errorf("target %q: playground imports remain:\n%s", target, text)
		}
	}
}

func TestRewriteModulePathTempl(t *testing.T) {
	source := `package pages

import (
	"app/models"
	"app/resources/views/components/ui/button"
	"github.com/a-h/templ"
)

templ Page(user models.User) {
	<a href="/app/models/keep">app/models</a>
}
`
	got, err := RewriteModulePath("pages/page.templ", []byte(source), "example.com/acme")
	if err != nil {
		t.Fatal(err)
	}
	text := string(got)
	for _, want := range []string{
		`"example.com/acme/models"`,
		`"example.com/acme/resources/views/components/ui/button"`,
		`"github.com/a-h/templ"`,
		`/app/models/keep`,
		`app/models</a>`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("output is missing %q:\n%s", want, text)
		}
	}
}

func TestRewriteModulePathTemplSingleImport(t *testing.T) {
	source := "package card\n\nimport \"app/utils\"\n\ntempl Card() {\n\t<div></div>\n}\n"
	got, err := RewriteModulePath("card.templ", []byte(source), "github.com/acme/app")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), `import "github.com/acme/app/utils"`) {
		t.Fatalf("single import was not rewritten:\n%s", got)
	}
}

func TestRewriteModulePathComponentsJSON(t *testing.T) {
	source := `{"aliases":{"components":"app/resources/views/components/ui","utils":"app/utils"}}`
	got, err := RewriteModulePath("components.json", []byte(source), "example.com/nested")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(got), `"app/`) {
		t.Fatalf("aliases still use the playground module: %s", got)
	}
	if !strings.Contains(string(got), `"example.com/nested/resources/views/components/ui"`) {
		t.Fatalf("component alias was not rewritten: %s", got)
	}
}

func TestRewriteModulePathLeavesAssetsAlone(t *testing.T) {
	source := []byte(`import htmx from 'htmx.org'; // app/models`)
	got, err := RewriteModulePath("resources/js/app.js", source, "example.com/acme")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(source) {
		t.Fatalf("asset changed:\n%s", got)
	}
}

func TestRewriteModulePathRejectsInvalidModule(t *testing.T) {
	if _, err := RewriteModulePath("x.go", []byte("package x\n"), "not a module"); err == nil {
		t.Fatal("expected an invalid module path error")
	}
}

func TestCanonicalModulePath(t *testing.T) {
	source := `package pages

import (
	"example.com/acme/app/models"
	"example.com/acme/app/resources/views/components/ui/button"
	"github.com/a-h/templ"
)

templ Page(user models.User) {
	<a href="/example.com/acme/app/keep">example.com/acme/app</a>
}
`
	got, err := CanonicalModulePath("pages/page.templ", []byte(source), "example.com/acme/app")
	if err != nil {
		t.Fatal(err)
	}
	text := string(got)
	for _, want := range []string{
		`"app/models"`,
		`"app/resources/views/components/ui/button"`,
		`"github.com/a-h/templ"`,
		`/example.com/acme/app/keep`,
		`example.com/acme/app</a>`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("output is missing %q:\n%s", want, text)
		}
	}
}

func TestCanonicalModulePathRoundTrip(t *testing.T) {
	source := `package handlers

import (
	"app/models"
	"app/support/htmx"
)
`
	for _, module := range []string{"app", "example.com", "example.com/acme/app"} {
		rewritten, err := RewriteModulePath("handlers/show.go", []byte(source), module)
		if err != nil {
			t.Fatal(err)
		}
		canonical, err := CanonicalModulePath("handlers/show.go", rewritten, module)
		if err != nil {
			t.Fatal(err)
		}
		if string(canonical) != source {
			t.Errorf("module %q did not round-trip:\n%s", module, canonical)
		}
	}
}
