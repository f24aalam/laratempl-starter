# LaraTempl Starter development guide

## Architecture

- The module is `github.com/f24aalam/laratempl-starter`. LaraTempl is its own independently maintained and versioned project. Obtain explicit approval before changing LaraTempl.
- Register commands with Laravel Go's `laravel.Package`, `Options.Packages`, and `Registrar.Commands`. Keep registration deterministic because Laravel may invoke it multiple times. Use the official `laravel` CLI as the public entry point.
- Keep the package entry point in `package.go`, Laravel console code in `internal/commands`, and application checks and embedded files in `internal/installer`.
- Follow the installed Laravel Go version's documentation and source for APIs. Record compatibility findings and upstream limitations in `docs/compatibility.md`.

## Phase 6 boundaries

- The install command publishes the authenticated `app` scaffold. It plans every change before executing and only implements the `app` scaffold; do not add Docs, Blog, Website, React, Vue, or Inertia scaffolds.
- Keep embedded sources in `internal/scaffold/testdata/stubs`, grouped by ownership (`core`, `ui/<ui>`, `modules/<name>`, `scaffolds/<name>`). Refresh them from the verified playground with `go run scripts/sync-stubs.go`; never commit generated `*_templ.go`, `scripts_bundle.go`, or preview files.
- Keep embedded Laravel Go defaults in `internal/installer/testdata/defaults` in sync with the tested framework release. Conflict detection, default replacement, and removal depend on them.
- Preserve `.env`, keys, database configuration and data, migrations, and Git history. Never run migrations or leave a development server running. Journal file changes and roll back on failure; report external caches and `node_modules` separately.
- Use Go's AST for `bootstrap/app.go` and import-safe rewriting for Go, templ, and `components.json`. Do not replace the text `app` globally.
- Support repeated installs through `.laratempl-starter.json` and keep generated applications working after the starter registration is removed. Do not store installer state in the database.

## Conventions

- Use `gofmt`, `go vet ./...`, `go build ./...`, and `go test ./...`. Use Go's native tests and exercise the official CLI dry-run test when package registration, the command, compatibility checks, or the scaffold change.
- Prefer framework features and existing Go packages. Keep templ views, HTMX helpers, and generated application code owned by the application. Keep starter features removable after installation.
- Build for the HTMX and templ stack with shadcn-templ, Tailwind CSS v4, vanilla JavaScript, Vite, and native Laravel Go authentication. Keep JavaScript minimal. Stay within this stack and avoid frontend stack abstraction, a custom template engine, or a separate CLI.
- Obtain approval before publishing a release or pushing to a remote. Generated applications require a LaraTempl release containing `RenderWithErrors`; do not claim a public installation works before that release exists.
