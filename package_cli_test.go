package laratemplstarter_test

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const starterModule = "github.com/f24aalam/laratempl-starter"

// freshApplication creates a Laravel Go application, links this starter
// checkout, registers the package, and returns its root.
func freshApplication(t *testing.T, name string, extraReplaces map[string]string) string {
	t.Helper()
	cli, err := exec.LookPath("laravel")
	if err != nil {
		t.Fatal(err)
	}
	starterRoot, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	temp, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if version := run(t, temp, cli, "--version"); !strings.HasPrefix(version, "Laravel CLI ") {
		t.Fatalf("expected the official Laravel CLI, got %q", version)
	}
	run(t, temp, cli, "new", name, "--go")
	app := filepath.Join(temp, name)

	args := []string{"mod", "edit", "-replace", starterModule + "=" + starterRoot}
	for path, directory := range extraReplaces {
		args = append(args, "-replace", path+"="+directory)
	}
	args = append(args, "-require", starterModule+"@v0.0.0")
	run(t, app, "go", args...)

	setStarterRegistration(t, app, true)
	run(t, app, "go", "mod", "tidy")
	return app
}

// The fresh Laravel Go template has one import block and no Packages option.
// The installer adds LaraTempl to that slice alongside Starter.
func setStarterRegistration(t *testing.T, app string, register bool) {
	t.Helper()
	bootstrap := filepath.Join(app, "bootstrap", "app.go")
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, bootstrap, nil, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	var imports *ast.GenDecl
	var options *ast.CompositeLit
	ast.Inspect(file, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.GenDecl:
			if n.Tok == token.IMPORT {
				imports = n
			}
		case *ast.CompositeLit:
			if selector, ok := n.Type.(*ast.SelectorExpr); ok && selector.Sel.Name == "Options" {
				options = n
			}
		}
		return true
	})
	if imports == nil || options == nil {
		t.Fatal("fresh bootstrap/app.go is missing imports or laravel.Options")
	}
	if register {
		imports.Specs = append(imports.Specs, &ast.ImportSpec{
			Path: &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(starterModule)},
		})
		packages, err := parser.ParseExpr("[]laravel.Package{laratemplstarter.New()}")
		if err != nil {
			t.Fatal(err)
		}
		options.Elts = append(options.Elts, &ast.KeyValueExpr{Key: ast.NewIdent("Packages"), Value: packages})
	} else {
		imports.Specs = slices.DeleteFunc(imports.Specs, func(spec ast.Spec) bool {
			return spec.(*ast.ImportSpec).Path.Value == strconv.Quote(starterModule)
		})
		for _, element := range options.Elts {
			field := element.(*ast.KeyValueExpr)
			if field.Key.(*ast.Ident).Name != "Packages" {
				continue
			}
			packages := field.Value.(*ast.CompositeLit)
			packages.Elts = slices.DeleteFunc(packages.Elts, func(entry ast.Expr) bool {
				call, ok := entry.(*ast.CallExpr)
				if !ok {
					return false
				}
				selector, ok := call.Fun.(*ast.SelectorExpr)
				if !ok || selector.Sel.Name != "New" {
					return false
				}
				name, ok := selector.X.(*ast.Ident)
				return ok && name.Name == "laratemplstarter"
			})
		}
	}
	var output bytes.Buffer
	if err := format.Node(&output, set, file); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bootstrap, output.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestFreshApplicationDryRun(t *testing.T) {
	if os.Getenv("LARATEMPL_STARTER_TEST_FRESH") != "1" {
		t.Skip("set LARATEMPL_STARTER_TEST_FRESH=1 to create a fresh Laravel Go application")
	}
	t.Setenv("GOWORK", "off")
	app := freshApplication(t, "fresh-app", nil)
	cli, err := exec.LookPath("laravel")
	if err != nil {
		t.Fatal(err)
	}

	before := make(map[string][]byte)
	for _, name := range []string{
		".env",
		".env.example",
		"bootstrap/app.go",
		"go.mod",
		"go.sum",
		"package.json",
		"package-lock.json",
		"vite.config.ts",
		"routes/web.go",
		"resources/js/app.tsx",
		"resources/views/app.html",
		"resources/resources.go",
	} {
		data, err := os.ReadFile(filepath.Join(app, name))
		if err != nil {
			t.Fatal(err)
		}
		before[name] = data
	}

	const install = "laratempl-starter:install"
	if list := run(t, app, cli, "list"); !strings.Contains(list, install) {
		t.Fatalf("%s is missing from the command list:\n%s", install, list)
	}
	output := run(t, filepath.Join(app, "resources"), cli, install, "--dry-run")
	for _, line := range []string{
		"LaraTempl Starter",
		"Application root: " + app,
		"Module: app",
		"Scaffold: app",
		"Files: ",
		"Dependencies: github.com/a-h/templ",
		"Planned commands:",
		"Dry run complete. No scaffold files were changed and no installation commands were executed.",
	} {
		if !strings.Contains(output, line) {
			t.Errorf("command output is missing %q:\n%s", line, output)
		}
	}
	if _, err := os.Stat(filepath.Join(app, ".laratempl-starter.json")); !os.IsNotExist(err) {
		t.Fatalf("a dry run wrote the installation marker: %v", err)
	}
	for name, want := range before {
		got, err := os.ReadFile(filepath.Join(app, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s changed during a dry run", name)
		}
	}

	routes := filepath.Join(app, "routes", "web.go")
	customRoutes := append(bytes.Clone(before["routes/web.go"]), []byte("\n// Local route customizations.\n")...)
	if err := os.WriteFile(routes, customRoutes, 0o644); err != nil {
		t.Fatal(err)
	}
	conflictOutput := run(t, app, cli, install, "--dry-run", "-n")
	if !strings.Contains(conflictOutput, "routes/web.go") || !strings.Contains(conflictOutput, "Dry run complete") {
		t.Fatalf("unattended dry-run did not report custom routes:\n%s", conflictOutput)
	}
	if got, err := os.ReadFile(routes); err != nil || !bytes.Equal(got, customRoutes) {
		t.Fatalf("dry-run changed the custom routes: %v", err)
	}

	if _, err := runAllowFailure(t, app, cli, install, "--scaffold=blog", "--dry-run"); err == nil {
		t.Fatal("an unsupported scaffold should fail")
	}
	t.Log(output)
}

// TestFreshApplicationInstall exercises installation with the tagged LaraTempl dependency.
func TestFreshApplicationInstall(t *testing.T) {
	if os.Getenv("LARATEMPL_STARTER_TEST_INSTALL") != "1" {
		t.Skip("set LARATEMPL_STARTER_TEST_INSTALL=1 to install into a fresh application")
	}
	t.Setenv("GOWORK", "off")
	app := freshApplication(t, "installed-app", nil)
	cli, err := exec.LookPath("laravel")
	if err != nil {
		t.Fatal(err)
	}

	output := run(t, app, cli, "laratempl-starter:install", "-n")
	for _, line := range []string{
		"Starter kit installed successfully.",
		"Running go tool templ generate",
		"Running npm run build",
	} {
		if !strings.Contains(output, line) {
			t.Errorf("command output is missing %q:\n%s", line, output)
		}
	}
	if _, err := os.Stat(filepath.Join(app, ".laratempl-starter.json")); err != nil {
		t.Fatalf("the installation marker is missing: %v", err)
	}
	for _, name := range []string{
		"resources/views/pages/auth.templ",
		"resources/views/pages/welcome.templ",
		"resources/views/pages/dashboard.templ",
		"public/build",
	} {
		if _, err := os.Stat(filepath.Join(app, name)); err != nil {
			t.Errorf("expected installed %s: %v", name, err)
		}
	}
	run(t, app, "go", "build", "./...")

	module := run(t, app, "go", "list", "-m", "-f", "{{.Version}}{{with .Replace}} => {{.Path}}{{end}}", "github.com/f24aalam/laratempl")
	if got := strings.TrimSpace(module); got != "v0.1.3" {
		t.Fatalf("expected published LaraTempl v0.1.3, got %q", got)
	}

	again := run(t, app, cli, "laratempl-starter:install")
	if !strings.Contains(again, "already installed") {
		t.Fatalf("a repeated install should be a no-op:\n%s", again)
	}

	setStarterRegistration(t, app, false)
	run(t, app, "go", "mod", "edit", "-droprequire", starterModule, "-dropreplace", starterModule)
	run(t, app, "go", "mod", "tidy")
	if modules := run(t, app, "go", "list", "-m", "-f", "{{.Path}}", "all"); slices.Contains(strings.Fields(modules), starterModule) {
		t.Fatal("the generated app still depends on Starter")
	}
	run(t, app, "go", "build", "./...")
	run(t, app, "go", "test", "-count=1", "./...")
	t.Log(output)
}

func run(t *testing.T, dir, executable string, args ...string) string {
	t.Helper()
	output, err := runAllowFailure(t, dir, executable, args...)
	if err != nil {
		t.Fatalf("%s %v failed: %v\n%s", executable, args, err, output)
	}
	return output
}

func runAllowFailure(t *testing.T, dir, executable string, args ...string) (string, error) {
	t.Helper()
	command := exec.CommandContext(t.Context(), executable, args...)
	command.Dir = dir
	output, err := command.CombinedOutput()
	return string(output), err
}
