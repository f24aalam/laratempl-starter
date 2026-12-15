# LaraTempl Starter

LaraTempl Starter installs a complete, HTML-first application scaffold into a fresh [Laravel Go](https://laravel.com/go) application. It is inspired by Laravel Breeze and built on [LaraTempl](https://github.com/f24aalam/laratempl), templ, HTMX, shadcn-templ, Tailwind CSS v4, and Vite. The generated application owns its source and builds after the starter package is removed.

> The scaffold pins LaraTempl v0.1.1, which includes `RenderWithErrors`. See the [Phase 6 report](docs/phase-6.md) for installation verification status.

## Requirements

- Go 1.27.5 or newer.
- A stable Laravel Go v0.3.x application, created with the official Laravel CLI. v0.3.0 and CLI v0.5.5 are the verified versions.
- Node.js and npm supported by the Laravel Go application template: `^22.18.0`, `^24.11.0`, or `>=26.0.0`. Node.js 25 is rejected by the template's engine range.

## Installation

Create the application and add the starter package:

```sh
laravel new my-app --go
cd my-app
go get github.com/f24aalam/laratempl-starter
```

Register the package in `bootstrap/app.go`:

```go
import (
    // ...
    "github.com/f24aalam/laratempl-starter"
)

func Options() laravel.Options {
    return laravel.Options{
        Packages: []laravel.Package{
            laratemplstarter.New(),
        },
        // ... keep the rest of the generated options
    }
}
```

If `Packages` already exists, add `laratemplstarter.New()` to it.

Run the installer from the application root or any subdirectory:

```sh
laravel laratempl-starter:install
```

### Options

| Flag | Behavior |
| --- | --- |
| `--scaffold=app` | Select the scaffold. `app` is the only supported scaffold. |
| `--dry-run` | Print the installation plan, including conflicts, without applying it. |
| `--force` | Replace files that have developer changes. Without it, conflicts require confirmation or manual resolution. |

Dry-run runs tool version checks. The Laravel CLI can rebuild its own local
`app` executable to dispatch the command, including during dry-run.
| `-n` | Laravel's no-interaction flag. Conflicts fail instead of prompting. |

### What is installed

- Authentication: registration, login, logout, password reset, password confirmation, email verification, and session guards.
- Dashboard, profile, password, and appearance settings pages.
- Responsive guest and authenticated layouts, navigation, flash messages, and form components.
- shadcn-templ components, Tailwind CSS, HTMX helpers, and the minimal browser JavaScript needed for interactive components.
- templ pages and handlers that replace the default React/Inertia frontend.
- Tests for the installed authentication and settings flows.

The installer preserves `.env`, application keys, database configuration and data, migrations, and Git history. It never runs migrations and never leaves a development server running.

### After installation

```sh
laravel migrate
laravel dev
```

`laravel dev` runs the application server, queue worker, templ watcher, and Vite development server. Verification and password-reset email use the configured queue; with `QUEUE_CONNECTION=database`, run `laravel queue:work` in another terminal.

### Reinstalling, conflicts, and recovery

- A completed installation writes `.laratempl-starter.json`. Running the command again reports the installation and changes nothing.
- If a scaffold file already exists with developer changes, the command lists the conflicts and stops. Use `--force` to replace them, or resolve them manually.
- Framework default frontend files are removed only when they still match the known Laravel Go default.
- File changes are journaled. If a later step fails, created files are deleted, removed defaults are restored, and edited configuration is restored. Go module caches, npm caches, and `node_modules` are external side effects and are not rolled back.
- Installation is planned before execution: every path is classified as create, replace-default, modify, keep, remove, or conflict.

### Removing the starter

The starter package is only needed for installation. Remove its registration from `bootstrap/app.go`, then:

```sh
go mod tidy
```

The generated application, its tests, and its build continue to work without the starter dependency. Remove the local `replace` directive if one was added for development.

## Verified stack

| Component | Verified version |
| --- | --- |
| Go | 1.27.5 |
| Laravel Go | v0.3.0 |
| Official Laravel CLI | v0.5.5 |
| Node.js / npm | 22.24.0 / 10.9.9 |
| templ | v0.3.1118 |
| shadcn-templ | v2.0.2 |
| LaraTempl | v0.1.1 |
| Tailwind CSS / Vite | Tailwind v4.3.3 with Vite Plus 1.8.0 |
| HTMX | v2.0.11 |

See [compatibility notes](docs/compatibility.md) for API details, upstream limitations, and the HTMX bundler warning.

## Development

The embedded scaffold lives in `internal/scaffold/testdata/stubs`. After verifying a change in the playground, refresh it from the starter module root:

```sh
go run scripts/sync-stubs.go
```

The script copies only handwritten sources and rejects generated `*_templ.go`, `scripts_bundle.go`, and development-only preview files. The installer regenerates template code and the shadcn-templ script bundle during installation.

Run the starter's checks:

```sh
gofmt -l .
go vet ./...
go build ./...
go test ./...
```

CI runs those checks and a dry-run installation through the official CLI in a fresh Laravel Go application:

```sh
LARATEMPL_STARTER_TEST_FRESH=1 go test -count=1 -run '^TestFreshApplicationDryRun$' -v .
```

The full installation test is opt-in because it creates a fresh application and downloads Go and npm dependencies:

```sh
LARATEMPL_STARTER_TEST_INSTALL=1 \
go test -count=1 -run '^TestFreshApplicationInstall$' -v .
```

Do not publish a release or push to a remote without approval.

## License

[MIT](LICENSE)
