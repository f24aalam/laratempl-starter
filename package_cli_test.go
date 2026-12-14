package laratemplstarter_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestFreshApplicationCLI(t *testing.T) {
	if os.Getenv("LARATEMPL_STARTER_TEST_FRESH") != "1" {
		t.Skip("set LARATEMPL_STARTER_TEST_FRESH=1 to create a fresh Laravel Go application")
	}
	t.Setenv("GOWORK", "off")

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

	run(t, temp, cli, "new", "fresh-app", "--go")
	app := filepath.Join(temp, "fresh-app")
	const module = "github.com/f24aalam/laratempl-starter"
	run(t, app, "go", "mod", "edit", "-replace", module+"="+starterRoot)
	run(t, app, "go", "mod", "edit", "-require", module+"@v0.0.0")

	bootstrap := filepath.Join(app, "bootstrap", "app.go")
	source, err := os.ReadFile(bootstrap)
	if err != nil {
		t.Fatal(err)
	}
	registered := string(source)
	for _, edit := range []struct{ anchor, replacement string }{
		{"import (", "import (\n\t\"" + module + "\""},
		{"return laravel.Options{", "return laravel.Options{\n\t\tPackages: []laravel.Package{laratemplstarter.New()},"},
	} {
		if strings.Count(registered, edit.anchor) != 1 {
			t.Fatalf("fresh bootstrap/app.go layout changed near %q", edit.anchor)
		}
		registered = strings.Replace(registered, edit.anchor, edit.replacement, 1)
	}
	if err := os.WriteFile(bootstrap, []byte(registered), 0o644); err != nil {
		t.Fatal(err)
	}
	run(t, app, "go", "mod", "tidy")

	before := make(map[string][]byte)
	for _, name := range []string{".env", ".env.example", "bootstrap/app.go", "go.mod", "go.sum", "package.json", "vite.config.ts"} {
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
	output := run(t, filepath.Join(app, "resources"), cli, install)
	for _, line := range []string{"LaraTempl Starter", "Application root: " + app, "eligible for installation"} {
		if !strings.Contains(output, line) {
			t.Errorf("command output is missing %q:\n%s", line, output)
		}
	}

	for name, want := range before {
		got, err := os.ReadFile(filepath.Join(app, name))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s changed after running the application commands", name)
		}
	}
	t.Log(output)
}

func run(t *testing.T, dir, executable string, args ...string) string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), executable, args...)
	cmd.Dir = dir
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v failed: %v\n%s", executable, args, err, output)
	}
	return string(output)
}
