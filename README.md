# LaraTempl Starter

LaraTempl Starter installs a complete, HTML-first application scaffold into a fresh [Laravel Go](https://laravel.com/go) application. It is inspired by Laravel Breeze and built on [LaraTempl](https://github.com/f24aalam/laratempl), templ, HTMX, shadcn-templ, Tailwind CSS v4, and Vite. The generated application owns its source and builds after the starter package is removed.

## Requirements

- Go 1.27.5 or newer.
- A stable Laravel Go v0.5.x application, created with the official Laravel CLI.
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
| `--dry-run` | Show the plan and conflicts without applying changes. |
| `--force` | Replace conflicting files without prompting. |
| `-n` | Run without prompts. Installation stops on conflicts unless you also pass `--force`. |

Use `laravel laratempl-starter:install --dry-run -n` to inspect conflicts in a script. A dry run can succeed with conflicts. Leave off `--force` to see them listed. Laravel may rebuild the local `app` executable during a dry run.

### What is installed

- Authentication: registration, login, logout, password reset, email verification, and session guards.
- Dashboard, profile, password, and appearance settings pages.
- Responsive guest and authenticated layouts, navigation, flash messages, and form components.
- shadcn-templ components, Tailwind CSS, HTMX helpers, and the minimal browser JavaScript needed for interactive components.
- templ pages and handlers that replace the default React/Inertia frontend.
- Tests for the installed authentication and settings flows.

The installer preserves `.env`, application keys, database configuration and data, migrations, and Git history. It never runs migrations and never leaves a development server running.

### First login

Set `DATABASE_URL` in `.env` to your local PostgreSQL database. Check that `APP_URL` matches the address you open in your browser. Then run:

```sh
laravel migrate
laravel dev
```

1. Open [the registration page](http://localhost:8000/register) and create an account.
2. With the default `MAIL_MAILER=log` and `LOG_CHANNEL=stderr`, find the verification email in the terminal running `laravel dev`. The log mailer writes the message there instead of sending it to your inbox.
3. Open the verification link in the same browser to reach the dashboard. Next time, use [the login page](http://localhost:8000/login).

`laravel dev` starts the server, queue worker, templ watcher, and Vite. If you run the server separately with `QUEUE_CONNECTION=database`, start `laravel queue:work` to process verification and password-reset emails.

### Reinstalling, conflicts, and recovery

- A completed installation writes `.laratempl-starter.json`. Running the command again reports the installation and changes nothing.
- If a scaffold file already exists with developer changes, the command lists the conflicts and stops. Use `--force` to replace them, or resolve them manually.
- Framework default frontend files are removed only when they still match the known Laravel Go default.
- File changes are journaled. If a later step fails, created files are deleted, removed defaults are restored, and edited configuration is restored. Go module caches, npm caches, and `node_modules` are external side effects and are not rolled back.
- Installation is planned before execution: every path is classified as create, replace-default, modify, keep, remove, or conflict.

### Removing the starter

Remove the Starter import and `laratemplstarter.New()` from `bootstrap/app.go`. Keep `laratempl.New()` for the templ commands. If you linked a local Starter checkout, remove its requirement and replacement together before running `go mod tidy`:

```sh
go mod edit -droprequire=github.com/f24aalam/laratempl-starter -dropreplace=github.com/f24aalam/laratempl-starter
```

```sh
go mod tidy
```

The generated application, its tests, and its build continue to work without the starter dependency.

## Verified stack

| Component | Verified version |
| --- | --- |
| Go | 1.27.5 |
| Laravel Go | v0.5.0 |
| Official Laravel CLI | v0.5.5 |
| Node.js / npm | 22.24.0 / 10.9.9 |
| templ | v0.3.1118 |
| shadcn-templ | v2.0.2 |
| LaraTempl | v0.1.3 |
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

CI runs both installation checks through the official Laravel CLI. To run them locally, set `DATABASE_URL` to a local PostgreSQL database. Laravel creates isolated test databases, so the database user needs permission to create them.

```sh
LARATEMPL_STARTER_TEST_FRESH=1 LARATEMPL_STARTER_TEST_INSTALL=1 \
go test -count=1 -run '^TestFreshApplication(DryRun|Install)$' -v .
```

The full test installs the scaffold, checks the published LaraTempl version and repeat installation, removes Starter, then builds and tests the generated app.

Do not publish a release or push to a remote without approval.

## License

[MIT](LICENSE)
