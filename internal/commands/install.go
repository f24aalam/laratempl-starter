package commands

import (
	"context"
	"fmt"

	"github.com/f24aalam/laratempl-starter/internal/installer"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
)

type Install struct{}

func (Install) Name() string {
	return "laratempl-starter:install"
}

func (Install) Description() string {
	return "Check whether the application is eligible for LaraTempl Starter"
}

func (Install) Run(_ context.Context, c *console.Console) error {
	c.Line("LaraTempl Starter")

	root := config.Root()
	if err := installer.ValidateApplication(root, "v"+laravel.Version); err != nil {
		return fmt.Errorf("application in %s is ineligible for installation: %w", root, err)
	}

	c.Linef("Application root: %s", root)
	c.Linef("Laravel Go v%s", laravel.Version)
	c.Line("The application is eligible for installation. Phase 1 runs an eligibility check only.")
	return nil
}
