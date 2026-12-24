package installer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/f24aalam/laratempl-starter/internal/scaffold"
)

func TestSupportsNode(t *testing.T) {
	const constraint = "^22.18.0 || ^24.11.0 || >=26.0.0"
	cases := map[string]bool{
		"22.18.0": true,
		"22.24.0": true,
		"22.17.9": false,
		"24.11.0": true,
		"24.10.0": false,
		"25.2.1":  false,
		"26.0.0":  true,
		"30.1.2":  true,
	}
	for version, want := range cases {
		if got := supportsNode(version, constraint); got != want {
			t.Errorf("supportsNode(%q) = %v, want %v", version, got, want)
		}
	}
}

func TestCompareVersions(t *testing.T) {
	if compareVersions("1.27.5", "1.27") <= 0 {
		t.Fatal("1.27.5 should be newer than 1.27")
	}
	if compareVersions("1.27.5", "1.28.0") >= 0 {
		t.Fatal("1.27.5 should be older than 1.28.0")
	}
}

func TestPlanRejectsUnsafeDestinations(t *testing.T) {
	t.Run("read-only file", func(t *testing.T) {
		root := fixture(t)
		if err := os.Chmod(filepath.Join(root, "bootstrap", "app.go"), 0o444); err != nil {
			t.Fatal(err)
		}
		if _, err := BuildPlan(root, scaffold.App, "v0.5.0", false); err == nil || !strings.Contains(err.Error(), "writable") {
			t.Fatalf("expected a write-access error, got %v", err)
		}
	})
	t.Run("symlink in generated directory", func(t *testing.T) {
		root := fixture(t)
		dir := filepath.Join(root, "public", "build")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(t.TempDir(), filepath.Join(dir, "external")); err != nil {
			t.Fatal(err)
		}
		if _, err := BuildPlan(root, scaffold.App, "v0.5.0", true); err == nil || !strings.Contains(err.Error(), "symlink") {
			t.Fatalf("expected a symlink error, got %v", err)
		}
	})
	t.Run("populated build directory", func(t *testing.T) {
		root := fixture(t)
		dir := filepath.Join(root, "public", "build")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "custom.css"), []byte("custom"), 0o644); err != nil {
			t.Fatal(err)
		}
		plan, err := BuildPlan(root, scaffold.App, "v0.5.0", false)
		if err != nil || !plan.Blocked() {
			t.Fatalf("expected a conflicting build directory, got %v", err)
		}
	})
}
