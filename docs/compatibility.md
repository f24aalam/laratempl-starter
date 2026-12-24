# Compatibility notes

These notes record the installer's dependency baseline and upstream behavior. They supplement the [Phase 6 report](phase-6.md).

## Dependency baseline

| Component | Version | Notes |
| --- | --- | --- |
| Go | 1.27.5 | `go.mod` minimum and the toolchain used for verification |
| Laravel Go | v0.5.0 | The installer accepts stable v0.5.x releases |
| Official Laravel CLI | v0.5.5 | Creates the app, forwards commands, and returns exit status |
| LaraTempl | v0.1.3 | Targets Laravel Go v0.5.0 and includes `RenderWithErrors` |
| templ | v0.3.1118 | Go tool dependency recorded in the generated app |
| shadcn-templ | v2.0.2 | Go tool dependency; bundles component scripts at install time |
| Node.js / npm | 22.24.0 / 10.9.9 | Node 25.2.1 fails the template's engine range |
| Tailwind CSS / Vite | 4.3.3 / Vite Plus 1.8.0 | Carried by the generated `package.json` |
| HTMX | 2.0.11 | Loaded by the generated browser entry |

The app scaffold uses `Request.IPNetwork()` for login, registration, and password reset limits. IPv4 clients are counted by address and IPv6 clients share a limit within each /64 network.

## Package and command lifecycle

The application adds `laratemplstarter.New()` to `laravel.Options.Packages`. Laravel calls `Register(*laravel.Registrar)` while constructing the application and may call it again while collecting metadata. Registration only adds the command, so it is deterministic and safe to repeat.

The command implements `Name`, `Description`, `Flags(*flag.FlagSet)`, and `Run(context.Context, *console.Console)`. It uses Laravel Go's native console types directly: `Line`, `Linef`, `Step`, `Info`, `Success`, `Warn`, `Error`, `Verbose`, `Confirm`, and `Paint`. No Cobra command tree, Bubble Tea program, or separate CLI is introduced.

The console API has no structured progress component that fits the installer's staged output, so staged `Step`/`Info` messages are used. This is a presentation limitation, not a functional one.

With `-n`, the Laravel CLI clears `Console.Input` (`c.Input = nil`). The installer treats that as unattended mode: it never prompts, and unresolved conflicts fail the command with exit status 1. `--force` is the unattended way to replace conflicts.

`config.Root()` finds the nearest Go module, so the command works from the application root or any subdirectory. The official CLI compiles the application before forwarding a command; an application that does not build cannot run the installer.

## Embedded scaffold architecture

The scaffold is embedded with `//go:embed all:testdata/stubs`. The directory name keeps test fixtures and embedded data separate from Go's ordinary `internal` packages while remaining part of the module.

Files are grouped by ownership rather than by destination:

```
testdata/stubs/
  core/                 shared HTMX helpers
  ui/shadcn/            shadcn components, CSS, JS, manifests, Vite config
  modules/auth/         authentication handlers, model, guard, pages, tests
  modules/admin/        layouts and navigation
  modules/settings/     settings handlers, pages, tests
  scaffolds/app/        welcome/dashboard handlers, routes, pages, tests
```

A scaffold definition lists its groups; publishing strips the group prefix and writes each file relative to the application root. Duplicate destinations across groups are rejected at build/test time.

`scripts/sync-stubs.go` refreshes the tree from the verified playground. It refuses generated `*_templ.go` and `scripts_bundle.go` files and the development-only `handlers/uipreview` package. It also rewrites the published `routes/web.go` with a Go AST pass that removes the `/preview` routes and the preview handler import, so the application never links preview code.

Generated files are rebuilt during installation:

- `go tool shadcn-templ bundle` writes the component script bundle.
- `go tool templ generate` writes `*_templ.go`.
- `npm run build` writes `public/build`.

## Module path substitution

Fresh Laravel Go applications use the module path `app`, but applications may rename their module. The installer rewrites only import declarations and shadcn aliases:

- Go files: parsed with `go/parser`; only import paths equal to `app` or prefixed with `app/` are rewritten, then `go/format` prints the file.
- templ files: only quoted paths inside the Go import declaration are rewritten; template markup that contains `app/...` is untouched.
- `components.json`: the `components` and `utils` aliases are rewritten.

The inverse transformation canonicalizes an application file back to the playground module path. This allows default-file comparison after a module rename without treating every import as a developer change.

Dotless module names such as `app` are accepted even though `golang.org/x/mod/module.CheckPath` rejects them, because Go permits a main module without a dot in its first element.

## Bootstrap editing

`bootstrap/app.go` is edited as a Go syntax tree, not by text replacement:

- Removes the `Views` option and its `resources` import.
- Removes the default `inertia.Middleware` registration and its import.
- Removes the now-unused `share` helper and, when nothing else uses it, the `go.laravel.com/web` import.
- Adds the LaraTempl import and appends `laratempl.New()` to the existing `Packages` slice, creating the field or slice when needed.
- Preserves every other package registration and option.
- Is idempotent: a second run produces identical bytes.

Import removal is deliberately targeted. Deriving a package's local name from an import path is unsafe for hyphenated modules (`github.com/f24aalam/laratempl-starter` declares package `laratemplstarter`) and versioned modules (`.../v2`). The installer removes only the exact paths its edits make unused, and only removes `go.laravel.com/web` after confirming that no selector refers to its local name.

## Planning, conflicts, and removals

The installer builds a plan before touching the application. Each path is classified as:

- **create** — no destination exists.
- **replace-default** — the destination still matches a known Laravel Go default.
- **modify** — a structural edit such as `bootstrap/app.go`.
- **keep** — the destination already has the desired content.
- **remove** — an obsolete default frontend file or generated build directory.
- **conflict** — a developer-owned change that is not overwritten without `--force` or interactive confirmation.

Laravel Go v0.5.0 retains the v0.4.0 application files used for default detection. The installer embeds those defaults. It also recognizes the v0.3.0 versions of the user model, welcome page, and Vite config in upgraded applications. npm manifests are compared with the top-level package name removed, because Laravel Go names `package.json` and `package-lock.json` after the application directory. The installer writes the application's package name into the published manifests instead of leaving the playground name.

Removal covers the React/Inertia entry points, pages, SSR output, `tsconfig.json`, `resources/resources.go`, `resources/views/app.html`, and generated build/hot files. A file is removed only when it matches the known default; a modified file becomes a conflict. Nonempty `bootstrap/ssr` and `public/build` directories require confirmation or `--force`. Removal journals every file first.

`.env`, application keys, database configuration, migrations, and Git metadata are never written.

## Execution, rollback, and state

Execution order:

1. Remove obsolete default files.
2. Publish scaffold files by ownership group.
3. `go get` LaraTempl, templ, and tailwind-merge.
4. `go get -tool` templ and shadcn-templ.
5. `go tool shadcn-templ bundle`.
6. `go tool templ generate`.
7. `go mod tidy`.
8. `npm ci`.
9. `npm run build`.
10. `go build ./...`.
11. Write `.laratempl-starter.json`.

Original contents and modes are journaled before each write or removal. Generated files that exist before installation are snapshotted. On failure, the journal restores originals, deletes files created by the installation, removes empty directories it created, and deletes generated output that did not exist before. `go.mod` and `go.sum` are preserved before Go commands run.

External effects are reported but not reversible: Go module downloads and caches, npm caches, and `node_modules`.

Installed state is a small JSON marker at the application root. No installer state is stored in the database. A marker short-circuits a repeated installation.

## Frontend workflow

The generated `package.json` carries the verified playground scripts:

- `predev`/`prebuild` run the shadcn-templ bundle and templ generation.
- `dev` runs the application server through Air, a queue worker, the templ watcher, and Vite concurrently.
- `build` runs the Vite production build.

`laravel dev` executes the `dev` script, so templates and component scripts stay current while developing. No permanent development server is started by the installer.

## Node.js engine range

The Laravel Go template and the generated manifest require Node `^22.18.0 || ^24.11.0 || >=26.0.0`. Node 25 is outside the range even though it is newer than 24. The installer checks the running Node version before planning and reports an actionable error. Verification used Node 22.24.0 because the workstation's default Node 25.2.1 is unsupported.

## HTMX bundler warning

The production Vite build emits a Rolldown warning for `node_modules/htmx.org/dist/htmx.esm.js`: `eval` is used inside HTMX. The generated entry initializes HTMX with `allowEval: false`, so HTMX does not evaluate attribute expressions. The warning comes from a third-party package and is not patched; it does not fail the build.

## LaraTempl release dependency

The scaffold pins [LaraTempl v0.1.3](https://github.com/f24aalam/laratempl/releases/tag/v0.1.3) for Laravel Go v0.5.x. The full installation test exercises the tagged module without a local LaraTempl replacement.
