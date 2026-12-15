package commands

import (
	"context"
	"flag"
	"fmt"
	"sort"
	"strings"

	"github.com/f24aalam/laratempl-starter/internal/installer"
	"github.com/f24aalam/laratempl-starter/internal/scaffold"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
)

// Install publishes the selected application scaffold into the current
// application.
type Install struct {
	Scaffold string
	DryRun   bool
	Force    bool
}

func (*Install) Name() string {
	return "laratempl-starter:install"
}

func (*Install) Description() string {
	return "Install a LaraTempl application scaffold"
}

func (i *Install) Flags(flags *flag.FlagSet) {
	flags.StringVar(&i.Scaffold, "scaffold", "app", "Application `scaffold` to install")
	flags.BoolVar(&i.DryRun, "dry-run", false, "Preview the installation plan without changing files")
	flags.BoolVar(&i.Force, "force", false, "Replace supported conflicting files")
}

func (i *Install) Run(ctx context.Context, c *console.Console) error {
	c.Line("LaraTempl Starter")
	c.Line("HTML-first development for Laravel Go")
	c.NewLine()

	definition, ok := scaffold.Get(i.Scaffold)
	if !ok {
		return fmt.Errorf("unsupported scaffold %q; supported scaffolds: %s", i.Scaffold, strings.Join(scaffold.Names(), ", "))
	}

	root := config.Root()
	engine := &installer.Engine{
		Root:      root,
		Scaffold:  definition,
		Framework: "v" + laravel.Version,
		Force:     i.Force,
		DryRun:    i.DryRun,
		UI:        consoleUI{ctx: ctx, console: c},
		Executor:  installer.OSExecutor{},
	}

	plan, err := engine.Plan(ctx)
	if err != nil {
		return fmt.Errorf("application in %s is ineligible for installation: %w", root, err)
	}
	if plan.AlreadyDone {
		c.Success("LaraTempl Starter is already installed in " + root + ".")
		nextSteps(c)
		return nil
	}

	c.Linef("Application root: %s", root)
	c.Linef("Module: %s", plan.Module)
	c.Linef("Scaffold: %s — %s", definition.Name, definition.Description)
	showPlan(c, plan, i.DryRun)

	if plan.Blocked() {
		showConflicts(c, plan)
	}
	if i.DryRun {
		c.NewLine()
		c.Success("Dry run complete. No scaffold files were changed and no installation commands were executed.")
		return nil
	}

	if plan.Blocked() {
		if c.Input == nil {
			return fmt.Errorf("installation stopped: %d conflicting file(s) need --force or manual resolution", len(plan.Conflicts))
		}
		confirmed, err := c.Confirm(ctx, "Replace the conflicting files with the scaffold version?", false)
		if err != nil {
			return err
		}
		if !confirmed {
			return fmt.Errorf("installation cancelled; no files were changed")
		}
		plan.ResolveConflicts()
		c.Warn("Replacing the conflicting files because you confirmed.")
	}

	if err := engine.Install(ctx, plan); err != nil {
		return err
	}

	c.NewLine()
	c.Success("Starter kit installed successfully.")
	nextSteps(c)
	return nil
}

func showPlan(c *console.Console, plan *installer.Plan, dryRun bool) {
	counts := plan.Counts()
	actions := []struct {
		kind  installer.ActionKind
		label string
	}{
		{installer.Create, "create"},
		{installer.ReplaceDefault, "replace"},
		{installer.Modify, "modify"},
		{installer.Remove, "remove"},
		{installer.Keep, "keep"},
	}
	parts := make([]string, 0, len(actions))
	for _, action := range actions {
		if counts[action.kind] > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", counts[action.kind], action.label))
		}
	}
	c.Linef("Files: %s", strings.Join(parts, ", "))

	dependencies := make([]string, 0, len(plan.Dependencies))
	for _, dependency := range plan.Dependencies {
		dependencies = append(dependencies, dependency.Path+" "+dependency.Version)
	}
	c.Linef("Dependencies: %s", strings.Join(dependencies, ", "))
	c.Linef("Tools: %d Go tool dependencies", len(plan.Tools))
	if dryRun {
		c.NewLine()
		c.Line("Planned commands:")
		for _, command := range plan.Commands {
			c.Line("  " + command)
		}
	}
	c.NewLine()
}

func showConflicts(c *console.Console, plan *installer.Plan) {
	c.Warn("Existing files with developer changes were found:")
	conflicts := append([]string(nil), plan.Conflicts...)
	sort.Strings(conflicts)
	for _, conflict := range conflicts {
		c.Line("  - " + conflict)
	}
}

func nextSteps(c *console.Console) {
	c.NewLine()
	c.Line("Next steps:")
	c.Line("")
	c.Line("  " + c.Paint(console.Accent, "laravel migrate"))
	c.Line("  " + c.Paint(console.Accent, "laravel dev"))
	c.NewLine()
	c.Line("Verification and password-reset email use the configured queue. With")
	c.Line("QUEUE_CONNECTION=database, run " + c.Paint(console.Accent, "laravel queue:work") + " in another terminal.")
	c.Line("The development script regenerates templates and rebuilds component scripts")
	c.Line("as you edit.")
	c.NewLine()
	c.Line("The starter package is only needed for installation. Remove its registration")
	c.Line("from bootstrap/app.go, then run " + c.Paint(console.Accent, "go mod tidy") + ".")
}

type consoleUI struct {
	ctx     context.Context
	console *console.Console
}

func (u consoleUI) Step(message string)    { u.console.Step(message) }
func (u consoleUI) Info(message string)    { u.console.Info(message) }
func (u consoleUI) Success(message string) { u.console.Success(message) }
func (u consoleUI) Warn(message string)    { u.console.Warn(message) }
func (u consoleUI) Error(message string)   { u.console.Error(message) }
func (u consoleUI) Verbose(message string) { u.console.Verbose(message) }
func (u consoleUI) Confirm(question string, fallback bool) (bool, error) {
	return u.console.Confirm(u.ctx, question, fallback)
}
