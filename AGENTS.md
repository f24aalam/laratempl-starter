# LaraTempl Starter development guide

## Architecture

- The module is `github.com/f24aalam/laratempl-starter`. LaraTempl is its own independently maintained and versioned project. Obtain explicit approval before changing LaraTempl.
- Register commands with Laravel Go's `laravel.Package`, `Options.Packages`, and `Registrar.Commands`. Keep registration deterministic because Laravel may invoke it multiple times. Use the official `laravel` CLI as the public entry point.
- Keep the package entry point in `package.go`, Laravel console code in `internal/commands`, and application checks and embedded files in `internal/installer`.
- Follow the installed Laravel Go version's documentation and source for APIs. Record compatibility findings and upstream limitations in `docs/compatibility.md`.

## Phase 1 boundaries

- Keep the install command read-only. It reports eligibility after checking for the standard application layout and a compatible linked Laravel Go version.
- Use `//go:embed` for starter files. The sample file exists to test distribution. Implement publishing, merging, replacement, and authentication when their phases are authorized.
- Preserve the application's database configuration. Leave frontend tools, dependencies, routes, and application configuration alone during eligibility checks.

## Conventions

- Use `gofmt`, `go vet ./...`, `go build ./...`, and `go test ./...`. Use Go's native tests and exercise the official CLI test when package registration, the command, or compatibility checks change.
- Prefer framework features and existing Go packages. Keep templ views, HTMX helpers, and generated application code owned by the application. Keep starter features removable after installation.
- Build for the HTMX and templ stack with shadcn-templ, Tailwind CSS v4, vanilla JavaScript, Vite, and native Laravel Go authentication. Keep JavaScript minimal. Stay within this stack and avoid frontend stack abstraction, a custom template engine, or a separate CLI.
- Obtain approval before publishing a release or pushing to a remote.
