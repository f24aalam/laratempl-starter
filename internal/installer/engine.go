package installer

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/f24aalam/laratempl-starter/internal/scaffold"
)

// UI receives installation progress without depending on Laravel's console
// types, so another presentation layer can replace it.
type UI interface {
	Step(message string)
	Info(message string)
	Success(message string)
	Warn(message string)
	Error(message string)
	Verbose(message string)
	Confirm(question string, fallback bool) (bool, error)
}

// Engine plans and executes one scaffold installation.
type Engine struct {
	Root      string
	Scaffold  scaffold.Definition
	Framework string
	Force     bool
	DryRun    bool
	UI        UI
	Executor  Executor
}

// PublishStep names one ownership group's publishing step.
func publishMessage(group string) string {
	switch {
	case group == "core":
		return "Publishing core helpers"
	case strings.HasPrefix(group, "ui/"):
		return "Publishing UI components"
	case group == "modules/auth":
		return "Publishing authentication"
	case group == "modules/admin":
		return "Publishing application layouts"
	case group == "modules/settings":
		return "Publishing account settings"
	case strings.HasPrefix(group, "scaffolds/"):
		return "Publishing application scaffold"
	default:
		return "Publishing " + group
	}
}

// Plan builds the installation plan and verifies prerequisites.
func (e *Engine) Plan(ctx context.Context) (*Plan, error) {
	if _, ok, err := readMarker(e.Root); err != nil {
		return nil, err
	} else if ok {
		module, err := readModule(e.Root)
		if err != nil {
			return nil, err
		}
		return &Plan{
			Root:        e.Root,
			Module:      module,
			Scaffold:    e.Scaffold,
			Framework:   e.Framework,
			AlreadyDone: true,
		}, nil
	}

	e.UI.Step("Checking application compatibility")
	prerequisites, err := CheckPrerequisites(ctx, e.Root, e.Scaffold, e.Executor)
	if err != nil {
		return nil, err
	}
	e.UI.Success(fmt.Sprintf("Using Go %s, Node.js %s, and npm %s", prerequisites.Go, prerequisites.Node, prerequisites.NPM))

	e.UI.Step("Resolving installation plan")
	plan, err := BuildPlan(e.Root, e.Scaffold, e.Framework, e.Force)
	if err != nil {
		return nil, err
	}
	return plan, nil
}

// Install executes plan. It preserves original files, removes files it created,
// and restores edited configuration when a later step fails. External caches and
// downloads cannot be reversed and are reported separately.
func (e *Engine) Install(ctx context.Context, plan *Plan) (err error) {
	if plan.AlreadyDone || e.DryRun {
		return nil
	}
	if plan.Blocked() {
		return fmt.Errorf("installation has %d file conflicts; rerun with --force to replace them", len(plan.Conflicts))
	}

	if err := ctx.Err(); err != nil {
		return err
	}
	journal := newJournal(e.Root)
	if err := journal.snapshot(); err != nil {
		return fmt.Errorf("prepare failure recovery: %w", err)
	}
	committed := false
	external := false
	defer func() {
		if err == nil || committed {
			return
		}
		rollbackErr := journal.rollback()
		if rollbackErr != nil {
			err = errors.Join(err, fmt.Errorf("restore application files: %w", rollbackErr))
		}
		if external {
			err = errors.Join(err, errors.New("Go and npm caches and node_modules were not rolled back"))
		}
	}()

	fail := func(step string, stepErr error) error {
		return fmt.Errorf("installation failed during %s: %w", step, stepErr)
	}

	removals := append([]Removal(nil), plan.Removals...)
	announcedRemoval := false
	for _, removal := range removals {
		if removal.Kind != Remove {
			continue
		}
		full, err := resolveInside(e.Root, removal.Path)
		if err != nil {
			return fail("removing obsolete files", err)
		}
		if !announcedRemoval {
			e.UI.Step("Removing obsolete frontend files")
			announcedRemoval = true
		}
		e.UI.Verbose("remove " + removal.Path)
		info, statErr := os.Lstat(full)
		if errors.Is(statErr, os.ErrNotExist) {
			continue
		}
		if statErr != nil {
			return fail("removing obsolete files", statErr)
		}
		if info.IsDir() {
			if err := journal.removeTreeFiles(full); err != nil {
				return fail("removing obsolete files", err)
			}
			continue
		}
		if err := journal.remove(full); err != nil {
			return fail("removing obsolete files", err)
		}
	}

	published := map[string]bool{}
	for _, file := range plan.Files {
		if file.Kind == Keep {
			continue
		}
		if file.Kind == Conflict {
			return fail("publishing source files", fmt.Errorf("%s has developer changes", file.Path))
		}
		if !published[file.Group] {
			e.UI.Step(publishMessage(file.Group))
			published[file.Group] = true
		}
		e.UI.Verbose(file.Kind.String() + " " + file.Path)
		full, err := resolveInside(e.Root, file.Path)
		if err != nil {
			return fail("publishing source files", err)
		}
		if err := journal.write(full, file.Content); err != nil {
			return fail("publishing source files", fmt.Errorf("write %s: %w", file.Path, err))
		}
	}

	if err := e.runDependencies(ctx, journal, plan, &external); err != nil {
		return err
	}
	if err := e.runGenerators(ctx, journal, &external); err != nil {
		return err
	}
	if err := e.runFrontend(ctx, &external); err != nil {
		return err
	}

	e.UI.Step("Verifying application build")
	e.UI.Info("Running go build ./...")
	if output, err := e.Executor.Run(ctx, e.Root, "go", "build", "./..."); err != nil {
		if output != "" {
			e.UI.Verbose(output)
		}
		if strings.Contains(output, "RenderWithErrors") {
			e.UI.Warn("This LaraTempl version does not provide RenderWithErrors; use a release or checkout that includes it. See docs/compatibility.md.")
		}
		return fail("verifying application build", err)
	}

	if err := ctx.Err(); err != nil {
		return err
	}
	marker, err := writeMarker(e.Root, e.Scaffold.Name, e.Scaffold.UI, e.Scaffold.Modules)
	if err != nil {
		return fail("writing the installation marker", err)
	}
	markerPath, err := resolveInside(e.Root, MarkerFile)
	if err != nil {
		return fail("writing the installation marker", err)
	}
	if err := journal.write(markerPath, marker); err != nil {
		return fail("writing the installation marker", err)
	}
	committed = true

	if external {
		e.UI.Info("Go and npm caches and node_modules are external side effects; file rollback does not remove them.")
	}
	return nil
}

func (e *Engine) runDependencies(ctx context.Context, journal *journal, plan *Plan, external *bool) error {
	if err := preserveRelative(journal, e.Root, "go.mod", "go.sum"); err != nil {
		return err
	}
	e.UI.Step("Installing LaraTempl and Go dependencies")
	for _, command := range plan.Commands[:dependencyCommandCount(plan)] {
		e.UI.Info("Running " + command)
		*external = true
		if output, err := e.Executor.Run(ctx, e.Root, "go", strings.Fields(command)[1:]...); err != nil {
			if output != "" {
				e.UI.Verbose(output)
			}
			return fmt.Errorf("%s: %w", command, err)
		}
	}
	return nil
}

func (e *Engine) runGenerators(ctx context.Context, journal *journal, external *bool) error {
	e.UI.Step("Generating templates")
	e.UI.Info("Running go tool shadcn-templ bundle")
	*external = true
	if output, err := e.Executor.Run(ctx, e.Root, "go", "tool", "shadcn-templ", "bundle"); err != nil {
		if output != "" {
			e.UI.Verbose(output)
		}
		return fmt.Errorf("generate the shadcn-templ script bundle: %w", err)
	}
	e.UI.Info("Running go tool templ generate -path resources/views")
	if output, err := e.Executor.Run(ctx, e.Root, "go", "tool", "templ", "generate", "-path", "resources/views"); err != nil {
		if output != "" {
			e.UI.Verbose(output)
		}
		return fmt.Errorf("generate templ code: %w", err)
	}
	e.UI.Step("Resolving Go dependencies")
	e.UI.Info("Running go mod tidy")
	if output, err := e.Executor.Run(ctx, e.Root, "go", "mod", "tidy"); err != nil {
		if output != "" {
			e.UI.Verbose(output)
		}
		return fmt.Errorf("resolve Go dependencies: %w", err)
	}
	return nil
}

func (e *Engine) runFrontend(ctx context.Context, external *bool) error {
	e.UI.Step("Installing frontend dependencies")
	e.UI.Info("Running npm ci")
	*external = true
	if output, err := e.Executor.Run(ctx, e.Root, "npm", "ci"); err != nil {
		if output != "" {
			e.UI.Verbose(output)
		}
		return fmt.Errorf("install frontend dependencies: %w", err)
	}
	e.UI.Step("Building frontend assets")
	e.UI.Info("Running npm run build")
	if output, err := e.Executor.Run(ctx, e.Root, "npm", "run", "build"); err != nil {
		if output != "" {
			e.UI.Verbose(output)
		}
		return fmt.Errorf("build frontend assets: %w", err)
	}
	return nil
}

func preserveRelative(journal *journal, root string, paths ...string) error {
	for _, relative := range paths {
		full, err := resolveInside(root, relative)
		if err != nil {
			return err
		}
		if err := journal.preserve(full); err != nil {
			return fmt.Errorf("preserve %s: %w", relative, err)
		}
	}
	return nil
}

// dependencyCommandCount is the number of leading go get commands. The plan's
// generator and npm commands follow them.
func dependencyCommandCount(plan *Plan) int {
	count := 0
	for _, command := range plan.Commands {
		if strings.HasPrefix(command, "go get ") {
			count++
		}
	}
	return count
}

// InstallPaths are the application-relative paths the installer writes. It is
// used by tests and documentation.
func InstallPaths(plan *Plan) []string {
	paths := make([]string, 0, len(plan.Files))
	for _, file := range plan.Files {
		if file.Kind != Keep {
			paths = append(paths, filepath.ToSlash(file.Path))
		}
	}
	return paths
}
