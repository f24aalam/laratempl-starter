package installer

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"path"
	"regexp"
	"strconv"
)

// ConfigureBootstrap registers LaraTempl and removes the default Inertia
// rendering integration from the application's bootstrap/app.go. It edits the
// Go syntax tree instead of replacing text, preserves existing package
// registrations, and is safe to run twice.
func ConfigureBootstrap(relative string, content []byte, module string) ([]byte, error) {
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, relative, content, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", relative, err)
	}

	options, err := optionsLiteral(file)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", relative, err)
	}

	removedViews, err := removeOptionsField(options, "Views")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", relative, err)
	}
	removeInertiaMiddleware(file)
	removeImport(file, "go.laravel.com/inertia")
	if removedViews {
		removeImport(file, module+"/resources")
	}

	alias, err := ensureLaraTemplImport(file)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", relative, err)
	}
	framework, err := importedName(file, "go.laravel.com")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", relative, err)
	}
	if err := ensureLaraTemplPackage(options, alias, framework); err != nil {
		return nil, fmt.Errorf("%s: %w", relative, err)
	}

	if removeUnusedFunction(file, "share") {
		removeImportIfUnused(file, "go.laravel.com/web")
	}
	removeEmptyImports(file)

	var output bytes.Buffer
	if err := format.Node(&output, set, file); err != nil {
		return nil, fmt.Errorf("format %s: %w", relative, err)
	}
	// Removing the Inertia registration leaves the blank line that separated
	// the statements. Collapse blank lines before closing braces.
	return blankBeforeBrace.ReplaceAll(output.Bytes(), []byte("\n$1}")), nil
}

var blankBeforeBrace = regexp.MustCompile(`\n\n(\t*)\}`)

func optionsLiteral(file *ast.File) (*ast.CompositeLit, error) {
	var found *ast.CompositeLit
	ast.Inspect(file, func(node ast.Node) bool {
		if found != nil {
			return false
		}
		literal, ok := node.(*ast.CompositeLit)
		if !ok {
			return true
		}
		selector, ok := literal.Type.(*ast.SelectorExpr)
		if !ok || selector.Sel.Name != "Options" {
			return true
		}
		found = literal
		return false
	})
	if found == nil {
		return nil, fmt.Errorf("no laravel.Options literal found")
	}
	return found, nil
}

func removeOptionsField(options *ast.CompositeLit, name string) (bool, error) {
	for index, element := range options.Elts {
		field, ok := element.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		key, ok := field.Key.(*ast.Ident)
		if !ok || key.Name != name {
			continue
		}
		if selector, ok := field.Value.(*ast.SelectorExpr); ok && selector.Sel.Name == name {
			options.Elts = append(options.Elts[:index], options.Elts[index+1:]...)
			return true, nil
		}
		return false, fmt.Errorf("the %s option has a custom value; remove it before installing", name)
	}
	return false, nil
}

func removeInertiaMiddleware(file *ast.File) {
	ast.Inspect(file, func(node ast.Node) bool {
		block, ok := node.(*ast.BlockStmt)
		if !ok {
			return true
		}
		kept := block.List[:0]
		for _, statement := range block.List {
			if isInertiaMiddleware(statement) {
				continue
			}
			kept = append(kept, statement)
		}
		block.List = kept
		return true
	})
}

func isInertiaMiddleware(statement ast.Stmt) bool {
	expression, ok := statement.(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := expression.X.(*ast.CallExpr)
	if !ok {
		return false
	}
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != "Append" {
		return false
	}
	for _, argument := range call.Args {
		literal, ok := argument.(*ast.CompositeLit)
		if !ok {
			continue
		}
		if middleware, ok := literal.Type.(*ast.SelectorExpr); ok && middleware.Sel.Name == "Middleware" {
			if target, ok := middleware.X.(*ast.Ident); ok && target.Name == "inertia" {
				return true
			}
		}
	}
	return false
}

// ensureLaraTemplImport adds the LaraTempl import and returns the package name
// that references it.
func ensureLaraTemplImport(file *ast.File) (string, error) {
	const importPath = "github.com/f24aalam/laratempl"
	for _, spec := range file.Imports {
		current, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return "", err
		}
		if current != importPath {
			continue
		}
		if spec.Name != nil {
			return spec.Name.Name, nil
		}
		return path.Base(importPath), nil
	}

	spec := &ast.ImportSpec{Path: &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(importPath)}}
	for _, declaration := range file.Decls {
		general, ok := declaration.(*ast.GenDecl)
		if ok && general.Tok == token.IMPORT {
			general.Specs = append(general.Specs, spec)
			return path.Base(importPath), nil
		}
	}
	file.Decls = append([]ast.Decl{&ast.GenDecl{
		Tok:   token.IMPORT,
		Specs: []ast.Spec{spec},
	}}, file.Decls...)
	return path.Base(importPath), nil
}

func ensureLaraTemplPackage(options *ast.CompositeLit, alias, framework string) error {
	newPackage := func() ast.Expr {
		return &ast.CallExpr{Fun: &ast.SelectorExpr{X: ast.NewIdent(alias), Sel: ast.NewIdent("New")}}
	}
	slice := func() *ast.CompositeLit {
		return &ast.CompositeLit{
			Type: &ast.ArrayType{Elt: &ast.SelectorExpr{X: ast.NewIdent(framework), Sel: ast.NewIdent("Package")}},
			Elts: []ast.Expr{newPackage()},
		}
	}

	for _, element := range options.Elts {
		field, ok := element.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		key, ok := field.Key.(*ast.Ident)
		if !ok || key.Name != "Packages" {
			continue
		}
		switch value := field.Value.(type) {
		case *ast.CompositeLit:
			if packages(value, alias) {
				return nil
			}
			value.Elts = append(value.Elts, newPackage())
			return nil
		case *ast.Ident:
			if value.Name != "nil" {
				return fmt.Errorf("the Packages option is not a slice literal")
			}
			field.Value = slice()
			return nil
		default:
			return fmt.Errorf("the Packages option is not a slice literal")
		}
	}

	options.Elts = append([]ast.Expr{&ast.KeyValueExpr{
		Key:   ast.NewIdent("Packages"),
		Value: slice(),
	}}, options.Elts...)
	return nil
}

// importedName returns the name that refers to an import path in file.
func importedName(file *ast.File, importPath string) (string, error) {
	for _, spec := range file.Imports {
		current, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return "", err
		}
		if current != importPath {
			continue
		}
		if spec.Name != nil {
			return spec.Name.Name, nil
		}
		return path.Base(importPath), nil
	}
	return "", fmt.Errorf("the file does not import %s", importPath)
}

func packages(list *ast.CompositeLit, alias string) bool {
	for _, element := range list.Elts {
		call, ok := element.(*ast.CallExpr)
		if !ok {
			continue
		}
		selector, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || selector.Sel.Name != "New" {
			continue
		}
		if target, ok := selector.X.(*ast.Ident); ok && target.Name == alias {
			return true
		}
	}
	return false
}

// removeUnusedFunction removes a top-level function when no other identifier
// refers to it and reports whether it removed the function.
func removeUnusedFunction(file *ast.File, name string) bool {
	references := 0
	ast.Inspect(file, func(node ast.Node) bool {
		if identifier, ok := node.(*ast.Ident); ok && identifier.Name == name {
			references++
		}
		return true
	})
	if references > 1 {
		return false
	}
	removed := false
	declarations := file.Decls[:0]
	for _, declaration := range file.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if ok && function.Recv == nil && function.Name.Name == name {
			removed = true
			continue
		}
		declarations = append(declarations, declaration)
	}
	file.Decls = declarations
	return removed
}

// removeImport deletes one exact import path.
func removeImport(file *ast.File, importPath string) bool {
	removed := false
	for _, declaration := range file.Decls {
		general, ok := declaration.(*ast.GenDecl)
		if !ok || general.Tok != token.IMPORT {
			continue
		}
		kept := general.Specs[:0]
		for _, spec := range general.Specs {
			importSpec := spec.(*ast.ImportSpec)
			current, err := strconv.Unquote(importSpec.Path.Value)
			if err == nil && current == importPath {
				removed = true
				continue
			}
			kept = append(kept, spec)
		}
		general.Specs = kept
	}
	return removed
}

// removeImportIfUnused deletes an exact import path only when no selector in
// the file refers to the name it introduces. Names derived from a module path
// that is not a valid identifier are left alone because the actual package
// name cannot be inferred safely.
func removeImportIfUnused(file *ast.File, importPath string) bool {
	name, ok := importName(file, importPath)
	if !ok {
		return false
	}
	if selectorUses(file, name) > 0 {
		return false
	}
	return removeImport(file, importPath)
}

func importName(file *ast.File, importPath string) (string, bool) {
	for _, spec := range file.Imports {
		current, err := strconv.Unquote(spec.Path.Value)
		if err != nil || current != importPath {
			continue
		}
		if spec.Name != nil {
			return spec.Name.Name, true
		}
		name := path.Base(importPath)
		if !token.IsIdentifier(name) {
			return "", false
		}
		return name, true
	}
	return "", false
}

func selectorUses(file *ast.File, name string) int {
	count := 0
	ast.Inspect(file, func(node ast.Node) bool {
		selector, ok := node.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if identifier, ok := selector.X.(*ast.Ident); ok && identifier.Name == name {
			count++
		}
		return true
	})
	return count
}

// removeEmptyImports drops import declarations whose specs were all removed.
func removeEmptyImports(file *ast.File) {
	declarations := file.Decls[:0]
	for _, declaration := range file.Decls {
		general, ok := declaration.(*ast.GenDecl)
		if ok && general.Tok == token.IMPORT && len(general.Specs) == 0 {
			continue
		}
		declarations = append(declarations, declaration)
	}
	file.Decls = declarations
}
