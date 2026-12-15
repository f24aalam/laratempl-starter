package installer

import (
	"bytes"
	"fmt"
	"go/format"
	"go/parser"
	"go/token"
	"path"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/mod/module"
)

// sourceModule is the module path used by the playground. Only imports and
// aliases rooted at this path are rewritten; third-party imports are preserved.
const sourceModule = "app"

// RewriteModulePath adapts an embedded source file to the target application's
// Go module path. It rewrites Go import paths, templ import blocks, and the
// shadcn-templ aliases instead of replacing the text "app" everywhere.
func RewriteModulePath(relative string, content []byte, target string) ([]byte, error) {
	if err := validateModulePath(target); err != nil {
		return nil, fmt.Errorf("invalid Go module path %q: %w", target, err)
	}
	return rewritePaths(relative, content, sourceModule, target)
}

// CanonicalModulePath rewrites a target application's module imports back to
// the playground module. It lets the installer compare a framework default with
// a source file from an application whose module was renamed.
func CanonicalModulePath(relative string, content []byte, target string) ([]byte, error) {
	if err := validateModulePath(target); err != nil {
		return nil, fmt.Errorf("invalid Go module path %q: %w", target, err)
	}
	if target == sourceModule {
		return content, nil
	}
	return rewritePaths(relative, content, target, sourceModule)
}

// validateModulePath accepts a dotless main module name such as "app", which
// Go allows, while still rejecting paths that cannot be import paths.
func validateModulePath(target string) error {
	err := module.CheckPath(target)
	if err == nil {
		return nil
	}
	first, _, _ := strings.Cut(target, "/")
	if !strings.Contains(first, ".") {
		if relaxed := module.CheckPath("example.com/" + target); relaxed == nil {
			return nil
		}
	}
	return err
}

func rewritePaths(relative string, content []byte, from, to string) ([]byte, error) {
	switch {
	case strings.HasSuffix(relative, ".go"):
		return rewriteGoImports(relative, content, from, to)
	case strings.HasSuffix(relative, ".templ"):
		return rewriteTemplImports(content, from, to)
	case path.Base(relative) == "components.json":
		return bytes.ReplaceAll(content, []byte(`"`+from+`/`), []byte(`"`+to+`/`)), nil
	default:
		return content, nil
	}
}

func rewriteGoImports(relative string, content []byte, from, to string) ([]byte, error) {
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, relative, content, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", relative, err)
	}
	changed := false
	for _, spec := range file.Imports {
		current, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return nil, fmt.Errorf("parse import in %s: %w", relative, err)
		}
		rewritten, ok := rewriteImport(current, from, to)
		if !ok {
			continue
		}
		spec.Path.Value = strconv.Quote(rewritten)
		changed = true
	}
	if !changed {
		return content, nil
	}
	var output bytes.Buffer
	if err := format.Node(&output, set, file); err != nil {
		return nil, fmt.Errorf("format %s: %w", relative, err)
	}
	return output.Bytes(), nil
}

func rewriteImport(current, from, to string) (string, bool) {
	switch {
	case current == from:
		return to, true
	case strings.HasPrefix(current, from+"/"):
		return to + strings.TrimPrefix(current, from), true
	default:
		return current, false
	}
}

// rewriteTemplImports changes quoted paths only inside the templ file's Go
// import declaration. Template markup that happens to contain the module path
// is left untouched.
func rewriteTemplImports(content []byte, from, to string) ([]byte, error) {
	lines := strings.Split(string(content), "\n")
	inBlock := false
	for index, line := range lines {
		trimmed := strings.TrimSpace(line)
		switch {
		case !inBlock && strings.HasPrefix(trimmed, "import ("):
			inBlock = true
		case !inBlock && strings.HasPrefix(trimmed, "import "):
			lines[index] = rewriteTemplLine(line, from, to)
		case !inBlock:
			continue
		case trimmed == ")":
			inBlock = false
		default:
			lines[index] = rewriteTemplLine(line, from, to)
		}
	}
	if inBlock {
		return nil, fmt.Errorf("unterminated import declaration")
	}
	return []byte(strings.Join(lines, "\n")), nil
}

func rewriteTemplLine(line, from, to string) string {
	pattern := regexp.MustCompile(`"(` + regexp.QuoteMeta(from) + `(?:/[^"]*)?)"`)
	return pattern.ReplaceAllStringFunc(line, func(match string) string {
		importPath := match[1 : len(match)-1]
		rewritten, ok := rewriteImport(importPath, from, to)
		if !ok {
			return match
		}
		return strconv.Quote(rewritten)
	})
}
