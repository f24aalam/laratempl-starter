package installer

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/mod/modfile"

	"github.com/f24aalam/laratempl-starter/internal/scaffold"
)

// ActionKind describes what an installation does to one path.
type ActionKind int

const (
	// Create writes a file that does not exist yet.
	Create ActionKind = iota
	// ReplaceDefault replaces a file that still matches the Laravel Go default.
	ReplaceDefault
	// Modify edits an existing file structurally, such as bootstrap/app.go.
	Modify
	// Keep leaves a file that already has the desired content.
	Keep
	// Conflict reports a developer-owned change that the plan will not
	// overwrite without --force or an interactive confirmation.
	Conflict
	// Remove deletes an obsolete default or generated file.
	Remove
	// AlreadyInstalled reports that the scaffold marker is present.
	AlreadyInstalled
)

func (k ActionKind) String() string {
	switch k {
	case Create:
		return "create"
	case ReplaceDefault:
		return "replace"
	case Modify:
		return "modify"
	case Keep:
		return "keep"
	case Conflict:
		return "conflict"
	case Remove:
		return "remove"
	default:
		return "unknown"
	}
}

// FileAction is one planned file write.
type FileAction struct {
	Path    string
	Group   string
	Kind    ActionKind
	Content []byte
}

// Removal is one planned file or generated directory removal.
type Removal struct {
	Path   string
	Kind   ActionKind
	Reason string
}

// Plan is a complete installation plan. Building a plan reads the application
// and embedded stubs but performs no writes and starts no subprocesses.
type Plan struct {
	Root         string
	Module       string
	Scaffold     scaffold.Definition
	Framework    string
	Dependencies []scaffold.Dependency
	Tools        []scaffold.Tool
	Files        []FileAction
	Removals     []Removal
	Commands     []string
	Conflicts    []string
	Forced       bool
	AlreadyDone  bool
}

// Counts returns the number of actions of each kind, excluding keeps.
func (p *Plan) Counts() map[ActionKind]int {
	counts := map[ActionKind]int{}
	for _, file := range p.Files {
		counts[file.Kind]++
	}
	for _, removal := range p.Removals {
		counts[removal.Kind]++
	}
	return counts
}

// Blocked reports whether conflicts prevent execution.
func (p *Plan) Blocked() bool {
	return len(p.Conflicts) > 0 && !p.Forced
}

// ResolveConflicts turns every conflict into an explicit write or removal.
func (p *Plan) ResolveConflicts() {
	p.Forced = true
	for index := range p.Files {
		if p.Files[index].Kind == Conflict {
			p.Files[index].Kind = ReplaceDefault
		}
	}
	for index := range p.Removals {
		if p.Removals[index].Kind == Conflict {
			p.Removals[index].Kind = Remove
		}
	}
}

// BuildPlan validates the application and resolves the requested scaffold into
// a complete plan.
func BuildPlan(root string, definition scaffold.Definition, frameworkVersion string, force bool) (*Plan, error) {
	if err := ValidateApplication(root, frameworkVersion); err != nil {
		return nil, err
	}
	module, err := readModule(root)
	if err != nil {
		return nil, err
	}
	packageName := applicationPackageName(root)
	plan := &Plan{
		Root:         root,
		Module:       module,
		Scaffold:     definition,
		Framework:    frameworkVersion,
		Dependencies: definition.Dependencies,
		Tools:        definition.Tools,
		Forced:       force,
	}

	files, err := definition.Files()
	if err != nil {
		return nil, fmt.Errorf("read embedded scaffold: %w", err)
	}
	for relative, embedded := range files {
		content, err := scaffold.Read(embedded)
		if err != nil {
			return nil, fmt.Errorf("read embedded %s: %w", embedded, err)
		}
		content, err = RewriteModulePath(relative, content, module)
		if err != nil {
			return nil, err
		}
		content = setManifestName(relative, content, packageName)
		group := strings.TrimSuffix(strings.TrimPrefix(embedded, "testdata/stubs/"), "/"+relative)
		action, err := classifyWrite(root, relative, content, module)
		if err != nil {
			return nil, err
		}
		if action == Conflict && force {
			action = ReplaceDefault
		}
		if action == Conflict {
			plan.Conflicts = append(plan.Conflicts, relative)
		}
		plan.Files = append(plan.Files, FileAction{Path: relative, Group: group, Kind: action, Content: content})
	}

	bootstrap, err := plan.bootstrapAction()
	if err != nil {
		return nil, err
	}
	plan.Files = append(plan.Files, *bootstrap)

	removals, conflicts, err := plan.removalActions()
	if err != nil {
		return nil, err
	}
	plan.Removals = removals
	plan.Conflicts = append(plan.Conflicts, conflicts...)

	slices.Sort(plan.Conflicts)
	slices.SortFunc(plan.Files, func(a, b FileAction) int { return strings.Compare(a.Path, b.Path) })
	slices.SortFunc(plan.Removals, func(a, b Removal) int { return strings.Compare(a.Path, b.Path) })

	if err := checkPlanPermissions(plan); err != nil {
		return nil, err
	}
	plan.Commands = commandsFor(definition)
	return plan, nil
}

func (p *Plan) bootstrapAction() (*FileAction, error) {
	relative := "bootstrap/app.go"
	full, err := resolveInside(p.Root, relative)
	if err != nil {
		return nil, err
	}
	current, err := os.ReadFile(full)
	if err != nil {
		return nil, fmt.Errorf("read bootstrap/app.go: %w", err)
	}
	desired, err := ConfigureBootstrap(relative, current, p.Module)
	if err != nil {
		return nil, err
	}
	kind := Modify
	if bytes.Equal(current, desired) {
		kind = Keep
	}
	return &FileAction{Path: relative, Group: "core", Kind: kind, Content: desired}, nil
}

func (p *Plan) removalActions() ([]Removal, []string, error) {
	var removals []Removal
	var conflicts []string
	for _, relative := range p.Scaffold.Remove {
		full, err := resolveInside(p.Root, relative)
		if err != nil {
			return nil, nil, err
		}
		info, err := os.Lstat(full)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, nil, fmt.Errorf("inspect %s: %w", relative, err)
		}
		if info.IsDir() {
			if relative != "bootstrap/ssr" && relative != "public/build" {
				return nil, nil, fmt.Errorf("%s is a directory where a file was expected", relative)
			}
			entries, err := os.ReadDir(full)
			if err != nil {
				return nil, nil, err
			}
			if len(entries) > 0 && !p.Forced {
				removals = append(removals, Removal{Path: relative, Kind: Conflict, Reason: "existing frontend output directory"})
				conflicts = append(conflicts, relative)
			} else {
				removals = append(removals, Removal{Path: relative, Kind: Remove, Reason: "existing frontend output directory"})
			}
			continue
		}
		current, err := os.ReadFile(full)
		if err != nil {
			return nil, nil, fmt.Errorf("read %s: %w", relative, err)
		}
		known, ok := defaultFile(relative)
		switch {
		case ok && bytes.Equal(current, known):
			removals = append(removals, Removal{Path: relative, Kind: Remove, Reason: "Laravel Go default frontend file"})
		case p.Forced:
			removals = append(removals, Removal{Path: relative, Kind: Remove, Reason: "forced replacement"})
		default:
			removals = append(removals, Removal{Path: relative, Kind: Conflict, Reason: "modified developer file"})
			conflicts = append(conflicts, relative)
		}
	}
	return removals, conflicts, nil
}

// classifyWrite decides how the installer handles an existing destination.
func classifyWrite(root, relative string, desired []byte, module string) (ActionKind, error) {
	full, err := resolveInside(root, relative)
	if err != nil {
		return 0, err
	}
	info, err := os.Lstat(full)
	if errors.Is(err, fs.ErrNotExist) {
		return Create, nil
	}
	if err != nil {
		return 0, fmt.Errorf("inspect %s: %w", relative, err)
	}
	if info.IsDir() {
		return 0, fmt.Errorf("%s is a directory where a file is required", relative)
	}
	current, err := os.ReadFile(full)
	if err != nil {
		return 0, fmt.Errorf("read %s: %w", relative, err)
	}
	if bytes.Equal(normalizeManifest(relative, current), normalizeManifest(relative, desired)) {
		return Keep, nil
	}
	if known, ok := defaultFile(relative); ok {
		canonical, err := CanonicalModulePath(relative, current, module)
		if err != nil {
			return 0, err
		}
		if bytes.Equal(normalizeManifest(relative, canonical), normalizeManifest(relative, known)) {
			return ReplaceDefault, nil
		}
	}
	return Conflict, nil
}

func readModule(root string) (string, error) {
	full, err := resolveInside(root, "go.mod")
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(full)
	if err != nil {
		return "", fmt.Errorf("read go.mod: %w", err)
	}
	file, err := modfile.Parse("go.mod", data, nil)
	if err != nil {
		return "", fmt.Errorf("parse go.mod: %w", err)
	}
	if file.Module == nil {
		return "", errors.New("go.mod is missing a module declaration")
	}
	return file.Module.Mod.Path, nil
}

func commandsFor(definition scaffold.Definition) []string {
	commands := []string{}
	dependencies := make([]string, 0, len(definition.Dependencies))
	for _, dependency := range definition.Dependencies {
		dependencies = append(dependencies, dependency.Path+"@"+dependency.Version)
	}
	if len(dependencies) > 0 {
		commands = append(commands, "go get "+strings.Join(dependencies, " "))
	}
	tools := make([]string, 0, len(definition.Tools))
	for _, tool := range definition.Tools {
		tools = append(tools, tool.Path+"@"+tool.Version)
	}
	if len(tools) > 0 {
		commands = append(commands, "go get -tool "+strings.Join(tools, " "))
	}
	return append(commands,
		"go tool shadcn-templ bundle",
		"go tool templ generate -path resources/views",
		"go mod tidy",
		"npm ci",
		"npm run build",
		"go build ./...",
	)
}

// resolveInside returns the absolute path of relative inside root, refusing
// absolute paths, parent traversal, and symlinked path components.
func resolveInside(root, relative string) (string, error) {
	relative = filepath.FromSlash(relative)
	if relative == "" || filepath.IsAbs(relative) {
		return "", fmt.Errorf("invalid installation path %q", relative)
	}
	clean := filepath.Clean(relative)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("installation path %q escapes the application", relative)
	}
	full := filepath.Join(root, clean)
	inside, err := filepath.Rel(root, full)
	if err != nil || inside == ".." || strings.HasPrefix(inside, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("installation path %q escapes the application", relative)
	}

	current := root
	parts := strings.Split(clean, string(filepath.Separator))
	for _, part := range parts {
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if errors.Is(err, fs.ErrNotExist) {
			break
		}
		if err != nil {
			return "", fmt.Errorf("inspect %s: %w", relative, err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("%s traverses the symlink %s", relative, current)
		}
	}
	return full, nil
}
