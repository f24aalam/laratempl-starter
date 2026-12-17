package installer

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/semver"
)

// ValidateApplication checks the standard application layout and the linked
// framework version. It does not load application configuration or use a database.
func ValidateApplication(root, frameworkVersion string) error {
	path := filepath.Join(root, "go.mod")
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("inspect go.mod: %w", err)
	}
	if !info.Mode().IsRegular() {
		return errors.New("go.mod must be a regular file")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read go.mod: %w", err)
	}
	module, err := modfile.Parse("go.mod", data, nil)
	if err != nil {
		return fmt.Errorf("parse go.mod: %w", err)
	}
	if module.Module == nil {
		return errors.New("go.mod is missing a module declaration")
	}
	if !requiresLaravel(module) {
		return errors.New("go.mod must require go.laravel.com")
	}

	for _, name := range []string{"main.go", "bootstrap/app.go"} {
		info, err := os.Stat(filepath.Join(root, filepath.FromSlash(name)))
		if err != nil {
			return fmt.Errorf("inspect %s: %w", name, err)
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s must be a regular file", name)
		}
	}

	if semver.MajorMinor(frameworkVersion) != "v0.4" || semver.Prerelease(frameworkVersion) != "" {
		return fmt.Errorf("Laravel Go %s is unsupported (expected a stable v0.4.x release)", frameworkVersion)
	}
	return nil
}

func requiresLaravel(module *modfile.File) bool {
	for _, requirement := range module.Require {
		if requirement.Mod.Path == "go.laravel.com" {
			return true
		}
	}
	return false
}
