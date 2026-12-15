// Package laratemplstarter provides the LaraTempl Starter installation command
// for Laravel Go applications.
package laratemplstarter

import (
	"github.com/f24aalam/laratempl-starter/internal/commands"
	laravel "go.laravel.com"
)

type starter struct{}

var _ laravel.Package = starter{}

// New returns the starter package for use in laravel.Options.Packages.
func New() laravel.Package {
	return starter{}
}

func (starter) Register(registrar *laravel.Registrar) error {
	registrar.Commands(&commands.Install{})
	return nil
}
