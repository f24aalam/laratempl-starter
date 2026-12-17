// Package scaffold defines the application scaffolds the starter can install
// and exposes their embedded source files.
package scaffold

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
)

//go:embed all:testdata/stubs
var files embed.FS

// Dependency is a Go module the installed application requires.
type Dependency struct {
	Path    string
	Version string
}

// Tool is a Go tool the installed application records in go.mod so templ and
// shadcn-templ commands run through the Go toolchain.
type Tool struct {
	Path    string
	Version string
}

// Definition describes one application scaffold. The embedded source for a
// scaffold is the union of the core group, the selected UI group, each module
// group, and the scaffold group. Files inside a group are published relative
// to the application root.
type Definition struct {
	Name         string
	Description  string
	UI           string
	Modules      []string
	Dependencies []Dependency
	Tools        []Tool
	// Remove lists Laravel Go default frontend files that the scaffold
	// replaces. The installer removes only files that still match the known
	// framework default, unless the developer explicitly forces the removal.
	Remove []string
}

// Groups returns the embedded ownership groups that make up the scaffold.
func (d Definition) Groups() []string {
	groups := []string{"core", "ui/" + d.UI}
	for _, module := range d.Modules {
		groups = append(groups, "modules/"+module)
	}
	return append(groups, "scaffolds/"+d.Name)
}

// App is the authenticated web application scaffold.
var App = Definition{
	Name:        "app",
	Description: "Authenticated web application",
	UI:          "shadcn",
	Modules:     []string{"auth", "admin", "settings"},
	Dependencies: []Dependency{
		{Path: "github.com/a-h/templ", Version: "v0.3.1118"},
		{Path: "github.com/f24aalam/laratempl", Version: "v0.1.2"},
		{Path: "github.com/Oudwins/tailwind-merge-go", Version: "v0.2.2"},
	},
	Tools: []Tool{
		{Path: "github.com/a-h/templ/cmd/templ", Version: "v0.3.1118"},
		{Path: "github.com/axadrn/shadcn-templ/v2/cmd/shadcn-templ", Version: "v2.0.2"},
	},
	Remove: []string{
		"bootstrap/ssr",
		"resources/js/app.tsx",
		"resources/js/pages/Error.tsx",
		"resources/js/pages/Welcome.tsx",
		"resources/js/welcome/artwork.tsx",
		"resources/resources.go",
		"resources/views/app.html",
		"tsconfig.json",
		"public/build",
		"public/hot",
	},
}

// All lists the installable scaffolds. Only the app scaffold is implemented.
var All = []Definition{App}

// Get returns the scaffold with name.
func Get(name string) (Definition, bool) {
	for _, definition := range All {
		if definition.Name == name {
			return definition, true
		}
	}
	return Definition{}, false
}

// Names lists the supported scaffold names for error messages.
func Names() []string {
	names := make([]string, 0, len(All))
	for _, definition := range All {
		names = append(names, definition.Name)
	}
	return names
}

// Files returns the embedded source files of the scaffold grouped by their
// ownership group. Each map key is a slash-separated path relative to the
// application root and each value is its embedded path.
func (d Definition) Files() (map[string]string, error) {
	paths := map[string]string{}
	for _, group := range d.Groups() {
		prefix := path.Join("testdata/stubs", group)
		entries, err := fs.ReadDir(files, prefix)
		if err != nil {
			return nil, fmt.Errorf("read embedded %s group: %w", group, err)
		}
		if len(entries) == 0 {
			return nil, fmt.Errorf("embedded %s group is empty", group)
		}
		err = fs.WalkDir(files, prefix, func(embedded string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				return nil
			}
			relative := strings.TrimPrefix(embedded, prefix+"/")
			if previous, ok := paths[relative]; ok {
				return fmt.Errorf("%s is owned by both %s and %s", relative, previous, embedded)
			}
			paths[relative] = embedded
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return paths, nil
}

// Read returns an embedded stub file.
func Read(embedded string) ([]byte, error) {
	return fs.ReadFile(files, embedded)
}

// ModuleNames returns the scaffold's module names in a stable order.
func (d Definition) ModuleNames() []string {
	names := slices.Clone(d.Modules)
	slices.Sort(names)
	return names
}
