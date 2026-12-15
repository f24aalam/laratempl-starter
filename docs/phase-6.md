# Phase 6 report: dependency review, embedded scaffold, and installation engine

Date: 2026-12-15
Status: fresh installation verified using published LaraTempl v0.1.1. The generated application passed its PostgreSQL feature suite and Chrome end-to-end checks after starter removal. Phase 7 was not started.

## Scope

Phase 6 turns the read-only eligibility command into a real installer for the authenticated `app` scaffold while keeping the public workflow:

```sh
laravel new my-app --go
cd my-app
go get github.com/f24aalam/laratempl-starter
# register laratemplstarter.New() in bootstrap/app.go
laravel laratempl-starter:install
```

The installer uses `//go:embed`, Laravel Go's native console, and the official `laravel` CLI. It does not add Cobra, Bubble Tea, a separate CLI, a database-backed installer, or a `Docs`, `Blog`, `Website`, React, Vue, or Inertia scaffold.

## 6A — Dependency review and embedded scaffold

### Dependency review

Every component was checked for a newer stable release at the start of the phase. None was available, so the verified baseline did not change:

| Component | Verified |
| --- | --- |
| Go | 1.27.5 |
| Laravel Go | v0.3.0 (stable v0.3.x accepted) |
| Laravel CLI | v0.5.5 |
| LaraTempl | v0.1.0 plus untagged `RenderWithErrors` |
| templ | v0.3.1118 |
| shadcn-templ | v2.0.2 |
| Node.js / npm | 22.24.0 / 10.9.9 |
| Vite / Tailwind / HTMX | Vite Plus 1.8.0 / 4.3.3 / 2.0.11 |

Node 25.2.1, the workstation default, is outside the Laravel Go template's `^22.18.0 || ^24.11.0 || >=26.0.0` range. All builds and tests ran with Node 22.24.0.

### Stub layout

The embedded tree lives in `internal/scaffold/testdata/stubs` and is grouped by ownership:

```
core/                 HTMX helpers
ui/shadcn/            shadcn components, CSS, JS, manifests, icons, Vite config
modules/auth/         sessions, registrations, passwords, verification, guard, user model, tests
modules/admin/        layouts and navigation
modules/settings/     profile, password, appearance, limits, tests
scaffolds/app/        welcome, dashboard, routes, pages, tests
```

`internal/scaffold` defines `Definition`, resolves the union of `core`, the selected UI group, the modules, and the scaffold group, and strips group prefixes when publishing. Duplicate destinations are rejected.

`scripts/sync-stubs.go` refreshes the tree from the verified playground and:

- copies handwritten `.go`, `.templ`, `.js`, CSS, JSON, and config sources;
- refuses generated `*_templ.go` and `scripts_bundle.go` files and the `handlers/uipreview` package;
- strips the development-only `/preview` routes from `routes/web.go` with a Go AST pass.

### Module path substitution

Applications may rename their Go module. The installer rewrites source instead of replacing the text `app`:

- Go imports through `go/parser` and `go/format`;
- quoted paths inside templ import declarations only;
- `components.json` aliases.

`CanonicalModulePath` performs the inverse transformation so a renamed application's framework defaults are still recognized. Regression tests cover `app`, `example.com`, `example.com/acme`, nested module paths, third-party imports that start with similar names, template markup that contains module-like strings, and round trips.

### Embedded defaults and tests

`internal/installer/testdata/defaults` holds byte-for-byte snapshots of the fresh Laravel Go v0.3.0 files the installer replaces or removes. Tests check the scaffold file set, absence of generated/preview files, preview-free routes, manifest normalization, Node range matching, and module rewriting.

## 6B — Installation engine

### Planning and classification

`BuildPlan` validates the application, reads the Go module, resolves every embedded file, rewrites module paths and npm package names, and classifies each destination as create, replace-default, modify, keep, remove, or conflict. It also plans removals, dependencies, tools, and subprocess commands. Building the plan performs no writes. Preflight invokes tool version checks. The official Laravel CLI can rebuild its own local `app` executable before dispatching the command.

Dry-run prints conflicts without prompting. For installation, conflicts stop execution unless `--force` is passed or the developer confirms interactively. With `-n`, the console has no input, so conflicts fail with a non-zero exit status instead of prompting.

### Publishing and edits

- Scaffold files are published by ownership group so progress messages describe a meaningful stage.
- `bootstrap/app.go` is edited through Go's AST: Inertia's `Views` option and middleware are removed, `laratempl.New()` is appended to `Packages`, unrelated packages are preserved, and the result is idempotent.
- Import removal is targeted, not derived from path base. This avoids deleting imports for hyphenated packages (`laratemplstarter`) and versioned modules (`v2`).
- The React/Inertia entry points, SSR directory, `tsconfig.json`, `resources/resources.go`, and `resources/views/app.html` are removed only when they still match the known defaults.
- `.env`, keys, database configuration, migrations, and Git metadata are never touched.
- The generated `package.json`/`package-lock.json` carry the application's package name rather than the playground name.

### Execution and rollback

Execution runs dependency installation, template generation, `go mod tidy`, `npm ci`, the production frontend build, and `go build ./...`, then writes `.laratempl-starter.json`. A repeated run short-circuits on the marker.

A file journal records original contents and modes, created files, and generated output that existed before installation. On failure it restores edited and removed files, deletes files created by the installation, and removes generated output that did not exist before. Go and npm caches and `node_modules` are reported as external side effects. `go.mod` and `go.sum` are preserved before Go commands run.

Unit tests inject failures in Go dependency installation, template generation, npm dependency installation, asset compilation, and Go compilation. A cancellation case stops during npm installation. Tests verify preservation of custom views, database configuration, scripts, environment values, previous generated files, and file permissions. A success test verifies publication, package naming, and marker contents.

### Console command

`internal/commands/install.go` implements:

- `--scaffold=app` (only `app`; unknown names fail and list the supported scaffold);
- `--dry-run` (plan and commands only);
- `--force`;
- unattended `-n` behavior through Laravel's console.

The next-step output points to `laravel migrate`, `laravel dev`, and `laravel queue:work`. It states that the starter registration can be removed with `go mod tidy` afterward.

## 6C — End-to-end verification

All E2E work used disposable applications under `/tmp/opencode/phase6` and the official CLI. The generated app depends on a local LaraTempl checkout for `RenderWithErrors`; that replacement is the only deviation from an eventual public install.

| Scenario | Result |
| --- | --- |
| Fresh app, default module `app`, install from root | Installed 83 files, replaced 8 defaults, modified `bootstrap/app.go`, removed 7 frontend files; build and feature tests passed |
| Install from `resources/` subdirectory | Root and module resolved correctly; install succeeded |
| Renamed module `example.com/acme/app` | All Go and templ imports and `components.json` aliases rewritten; build and feature tests passed |
| `--dry-run` through the official CLI | Printed the plan and commands; `.env`, `bootstrap/app.go`, `go.mod`, `go.sum`, manifests, routes, and frontend files unchanged; no marker |
| Developer-modified file with `-n` | Exit status 1, conflict listed, no marker, file unchanged |
| Same conflict with `--force -n` | Succeeded and replaced the file |
| Repeated install | Reported already installed; no files changed |
| Starter removal (`remove registration`, `go mod tidy`) | Build and feature tests passed without the starter dependency |
| HTTP check (`laravel serve`) | `/`, `/login`, `/register`, `/up` returned 200; `/dashboard` and `/settings/profile` redirected to login |
| Production assets | Vite CSS/JS, `appearance.js`, and the shadcn-templ bundle returned 200 with the expected sizes |
| Rollback test | Restored the bootstrap, removed defaults, and `.env`; deleted published and generated files |
| `go vet`, `go build`, `go test` in the starter | Passed |

The production build emits one Rolldown warning from `htmx.org` because the HTMX ESM bundle uses `eval` internally. The generated entry sets `allowEval: false`, so HTMX does not evaluate attribute expressions. The warning is documented and the third-party package is not patched.

### Installer verification after the safety fixes

The official Laravel CLI ran the installer against a disposable copy of
the cached Laravel Go v0.3.0 starter. The install used a local LaraTempl
replacement and cached Go/npm dependencies. Dry-run from `resources/`
left every file byte-for-byte unchanged except the `app` executable rebuilt
by the Laravel CLI. An unknown scaffold failed and a repeated install
reported the existing installation.

After dropping the starter registration and its temporary module replacement,
the generated application built and its Go dependency graph excluded the
starter. In this initial run, the PostgreSQL feature tests could not connect inside the sandbox. The network-enabled second playground run below completed those checks.

```text
LaraTempl Starter
HTML-first development for Laravel Go

Checking application compatibility
Using Go 1.27.5, Node.js 22.24.0, and npm 10.9.9
Resolving installation plan
Application root: /tmp/laratempl-audit.Fa9Ifo
Module: app
Scaffold: app — Authenticated web application
Files: 83 create, 8 replace, 1 modify, 7 remove
Dependencies: github.com/a-h/templ v0.3.1118, github.com/f24aalam/laratempl v0.1.0, github.com/Oudwins/tailwind-merge-go v0.2.2
Tools: 2 Go tool dependencies

Removing obsolete frontend files
Publishing core helpers
Publishing UI components
Publishing application scaffold
Publishing authentication
Publishing account settings
Publishing application layouts
Installing LaraTempl and Go dependencies
Running go get github.com/a-h/templ@v0.3.1118 github.com/f24aalam/laratempl@v0.1.0 github.com/Oudwins/tailwind-merge-go@v0.2.2
Running go get -tool github.com/a-h/templ/cmd/templ@v0.3.1118 github.com/axadrn/shadcn-templ/v2/cmd/shadcn-templ@v2.0.2
Generating templates
Running go tool shadcn-templ bundle
Running go tool templ generate -path resources/views
Resolving Go dependencies
Running go mod tidy
Installing frontend dependencies
Running npm ci
Building frontend assets
Running npm run build
Verifying application build
Running go build ./...
Go and npm caches and node_modules are external side effects; file rollback does not remove them.

Starter kit installed successfully.

Next steps:

  laravel migrate
  laravel dev

Verification and password-reset email use the configured queue. With
QUEUE_CONNECTION=database, run laravel queue:work in another terminal.
The development script regenerates templates and rebuilds component scripts
as you edit.

The starter package is only needed for installation. Remove its registration
from bootstrap/app.go, then run go mod tidy.
```

### Published LaraTempl verification

The official Laravel CLI v0.5.5 created a new Laravel Go application and
installed the scaffold with Go 1.27.5 and Node.js 22.24.0. The starter was
linked locally for development. The generated app resolved published LaraTempl
v0.1.1 without a LaraTempl replacement. Template generation, npm installation,
production asset compilation, the Go build, and repeat-install detection all
passed. A separate fresh-app run passed dry-run from a subdirectory and
confirmed that unattended dry-run lists conflicts without modifying the custom
routes.

### Second playground end-to-end verification

A disposable second playground was created with the official Laravel CLI.
It used the local starter checkout for installation and published LaraTempl
v0.1.1 for runtime. The starter registration, requirement, and local
replacement were removed before building and running the full Go test suite.
PostgreSQL tests passed using an isolated database on the existing playground's
PostgreSQL server. The original playground and its database were untouched.

| Chrome verification | Result |
| --- | --- |
| Welcome, dashboard access, and production assets | Loaded the built CSS and JavaScript. Guests were redirected to login. The preview route returned HTTP 404. |
| Registration and verification | Registered, resent the verification email, opened the logged link, and reached the verified dashboard. |
| Profile and email change | Saved a profile edit through HTMX, changed the email, and reverified it with the new link. |
| Password and session flows | Changed the password, logged out, requested a reset, opened the reset link, and signed in with JavaScript disabled. |
| Settings and responsive UI | Switched light, dark, and system themes. Opened the mobile navigation and deleted the test account. The previous session then redirected to login. |
| Validation and notifications | Confirmed an HTMX HTTP 422 rendered visible field errors and checked profile, password, verification, and reset notifications. |
| Authentication email delivery | Passed with synchronous delivery and again with the database queue and a running worker. The log mailer kept test messages local. |

The native `laravel dev` command started the application, queue worker,
template watcher, and Vite. The welcome response referenced the Vite client,
and the client and JavaScript entry both returned HTTP 200. Air emitted a
deprecation warning for `build.bin`. The production and development processes
were stopped after verification.

- [Installed dashboard in Chrome](screenshots/phase6-installed-dashboard.png)
- [Installed mobile navigation in Chrome](screenshots/phase6-installed-mobile-navigation.png)

## Remaining verification
- **Node 25.** The Laravel Go template excludes Node 25. Users on Node 25 receive an eligibility error. This is correct behavior for the verified stack.

## Follow-up

1. Tag and publish the starter release after approval.
2. Begin Phase 7 only after Phase 6 is accepted.

## Files changed

- `internal/scaffold`: definitions, embedded stubs, tests.
- `internal/installer`: plan, module rewriting, manifests, bootstrap editing, prerequisites, journal, marker, engine, defaults, tests.
- `internal/commands/install.go`, `package.go`: install command with flags and UI.
- `scripts/sync-stubs.go`: deterministic stub extraction and preview-route stripping.
- `package_cli_test.go`, `.github/workflows/ci.yml`: official CLI dry-run check and opt-in full install test.
- `README.md`, `AGENTS.md`, `docs/compatibility.md`, this report.
