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
	// Resolve root as the app does, including systems with a symlinked temp directory.
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root = filepath.Dir(root)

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
	if err := app.Call(t.Context(), c, "laratempl-starter:install"); err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{"LaraTempl Starter\n", "Application root: " + root + "\n", "eligible for installation"} {
		if !strings.Contains(output.String(), line) {
			t.Errorf("output %q is missing %q", output.String(), line)
		}
	}

	output.Reset()
	if err := os.Remove(filepath.Join(root, "main.go")); err != nil {
		t.Fatal(err)
	}
	err = app.Call(t.Context(), c, "laratempl-starter:install")
	if err == nil || !strings.Contains(err.Error(), "is ineligible for installation") {
		t.Fatalf("got %v, want the command to report ineligibility", err)
	}
	if strings.Contains(output.String(), "eligible for installation") {
		t.Fatalf("ineligible application reported success: %q", output.String())
	}
}
