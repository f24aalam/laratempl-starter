package laratemplstarter_test

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/f24aalam/laratempl-starter"
	laravel "go.laravel.com"
	"go.laravel.com/console"
)

func TestPackageRegistration(t *testing.T) {
	root := t.TempDir()
	bootstrap := filepath.Join(root, "bootstrap")
	if err := os.Mkdir(bootstrap, 0o755); err != nil {
		t.Fatal(err)
	}
	for path, content := range map[string]string{
		filepath.Join(root, "go.mod"):      "module example.com/app\nrequire go.laravel.com v0.3.0\n",
		filepath.Join(root, "main.go"):     "package main\n",
		filepath.Join(bootstrap, "app.go"): "package bootstrap\n",
	} {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(bootstrap)

	app, err := laravel.New(laravel.Options{
		Packages: []laravel.Package{laratemplstarter.New()},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := app.Close(); err != nil {
			t.Error(err)
		}
	})

	var output bytes.Buffer
	c := console.New(nil, &output, io.Discard)
	err = app.Call(t.Context(), c, "laratempl-starter:install", "--scaffold=blog")
	if err == nil || !strings.Contains(err.Error(), "unsupported scaffold") {
		t.Fatalf("got %v, want an unsupported scaffold error", err)
	}
	for _, name := range []string{"--scaffold", "--dry-run", "--force"} {
		if !strings.Contains(err.Error(), name) && !strings.Contains(output.String(), name) {
			// The unknown scaffold error lists only scaffold names; the flags
			// are covered by the help output below.
			continue
		}
	}

	output.Reset()
	if err := app.Call(t.Context(), c, "help", "laratempl-starter:install"); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"--scaffold", "--dry-run", "--force", "Install a LaraTempl application scaffold"} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("help output is missing %q:\n%s", want, output.String())
		}
	}
}
