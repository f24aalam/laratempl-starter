package installer

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateApplication(t *testing.T) {
	const manifest = "module example.com/app\n\ngo 1.27\n\nrequire go.laravel.com v0.3.0\n"
	tests := []struct {
		name     string
		manifest string
		omit     string
		wantErr  string
	}{
		{name: "standard Laravel Go application", manifest: manifest},
		{name: "missing go.mod", omit: "go.mod", wantErr: "inspect go.mod"},
		{name: "malformed go.mod", manifest: "invalid go.mod", wantErr: "parse go.mod"},
		{name: "missing module declaration", manifest: "require go.laravel.com v0.3.0\n", wantErr: "missing a module declaration"},
		{name: "unrelated Go module", manifest: "module example.com/app\n", wantErr: "must require go.laravel.com"},
		{name: "legacy import path", manifest: strings.Replace(manifest, "go.laravel.com", "github.com/laravel/go-framework", 1), wantErr: "must require go.laravel.com"},
		{name: "missing main", manifest: manifest, omit: "main.go", wantErr: "inspect main.go"},
		{name: "missing bootstrap", manifest: manifest, omit: "bootstrap/app.go", wantErr: "inspect bootstrap/app.go"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			writeAppFile(t, root, "go.mod", tt.manifest, tt.omit)
			writeAppFile(t, root, "main.go", "package main\n", tt.omit)
			writeAppFile(t, root, "bootstrap/app.go", "package bootstrap\n", tt.omit)

			err := ValidateApplication(root, "v0.3.0")
			if tt.wantErr == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("got %v, want error containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestFrameworkCompatibility(t *testing.T) {
	root := t.TempDir()
	writeAppFile(t, root, "go.mod", "module example.com/app\nrequire go.laravel.com v0.3.0\n", "")
	writeAppFile(t, root, "main.go", "package main\n", "")
	writeAppFile(t, root, "bootstrap/app.go", "package bootstrap\n", "")

	for _, tt := range []struct {
		version    string
		compatible bool
	}{
		{version: "v0.3.0", compatible: true},
		{version: "v0.3.12", compatible: true},
		{version: "v0.2.9"},
		{version: "v0.3.1-rc.1"},
		{version: "v0.4.0"},
		{version: "v1.0.0"},
		{version: "unknown"},
	} {
		t.Run(tt.version, func(t *testing.T) {
			err := ValidateApplication(root, tt.version)
			if tt.compatible && err != nil {
				t.Fatal(err)
			}
			if !tt.compatible && (err == nil || !strings.Contains(err.Error(), "expected a stable v0.3.x release")) {
				t.Fatalf("got %v, want framework incompatibility", err)
			}
		})
	}
}

func TestEmbeddedScaffold(t *testing.T) {
	data, err := fs.ReadFile(stubs, "stubs/embed-check.txt")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(data), "LaraTempl Starter scaffold distribution check.\n"; got != want {
		t.Fatalf("embedded scaffold = %q, want %q", got, want)
	}
}

func writeAppFile(t *testing.T, root, name, content, omit string) {
	t.Helper()
	if name == omit {
		return
	}
	path := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
