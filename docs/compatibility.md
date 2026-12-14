# Phase 1 compatibility notes

## Package and command lifecycle

The application adds `laratemplstarter.New()` to `laravel.Options.Packages`. Laravel calls `Register(*laravel.Registrar) error` during application construction and can call it again when collecting migrations. The registrar adds the command that implements `Name`, `Description`, and `Run(context.Context, *console.Console) error`. Application commands may override package commands with the same name. Starter registration only adds the command. [Package source at v0.3.0](https://github.com/laravel/go-framework/blob/v0.3.0/package.go), [console source at v0.3.0](https://github.com/laravel/go-framework/blob/v0.3.0/command.go)

The official CLI finds the application from its root or a subdirectory, compiles it, and forwards the command and exit status. App build or boot failures prevent the eligibility command from running. The CLI may update its own local build output. The starter command itself reads the project manifest and checks file metadata. [Laravel CLI command forwarding](https://github.com/laravel/cli#running-application-commands), [CLI v0.5.5](https://github.com/laravel/cli-releases/releases/tag/v0.5.5)

The command uses Laravel's `config.Root()` to find the nearest Go module, then checks `go.mod`, `main.go`, and `bootstrap/app.go`. Custom layouts outside these conventions are outside Phase 1's eligibility check. The version check uses the linked framework's `laravel.Version` so it reflects the framework executing the command, even if Go selected a different version from the one declared in the application's `go.mod`. It does not certify custom replacements or forks. The check allows stable v0.3.x releases. v0.3.0 is the verified baseline. [Application release v0.3.0](https://github.com/laravel/go/releases/tag/v0.3.0), [framework root discovery](https://github.com/laravel/go-framework/blob/v0.3.0/config/env.go)

## Embedding

`internal/installer/stubs.go` embeds the `stubs` directory in an `embed.FS` at compile time. A unit test reads the embedded sample through `io/fs`. Publishing app files and handling conflicts belong to a later phase. [Go embed documentation](https://pkg.go.dev/embed)

## Authentication for later phases

Laravel Go v0.3.0 supplies a typed session guard, the `auth.Authenticatable` user contract, credential checks and session login through `auth.Attempt` and `auth.Login`, logout through `auth.Logout`, and route middleware. Its password reset and signed email verification helpers handle token and link workflows. The fresh application provides a user model and migration. The generated application will own the registration and profile handlers, routes, forms, validation rendering, and the mail delivery configuration. [Authentication](https://laravel.com/go/docs/authentication), [password reset](https://laravel.com/go/docs/passwords), [email verification](https://laravel.com/go/docs/verification)

## Dependency baseline

| Component | Phase 1 status |
| --- | --- |
| Go | Module minimum and verified toolchain are 1.27.5 |
| Laravel Go | Pinned to `go.laravel.com v0.3.0` |
| Official Laravel CLI | v0.5.5 verified for app creation and package command forwarding |
| LaraTempl and templ | LaraTempl v0.1.0 pairs with Laravel Go v0.3.0 and templ v0.3.1118. It exposes `Render` for Laravel responses, request and form helpers, `Vite`, and optional native templ commands through `New()`. [LaraTempl v0.1.0](https://github.com/f24aalam/laratempl/tree/v0.1.0) |
| shadcn-templ | v2.0.2 is a candidate for the scaffold. Its Go 1.26 and templ v0.3.1100 minimums fit the LaraTempl toolchain. [shadcn-templ v2.0.2 module](https://github.com/axadrn/shadcn-templ/blob/v2.0.2/go.mod) |
| Vite, Tailwind, and HTMX | The Laravel Go v0.3.0 app template uses Vite Plus 1.8.0 and Tailwind CSS v4.3.3 or compatible. HTMX v2.0.11 is a candidate for the generated JavaScript entry. [Fresh app manifest](https://github.com/laravel/go/blob/v0.3.0/package.json), [HTMX installation](https://htmx.org/docs/#installing) |

LaraTempl and the frontend tools are planned dependencies of generated applications. Phase 1 depends directly on Laravel Go for integration and `golang.org/x/mod` for parsing module manifests and framework version syntax.

## Open integration decisions

- The upstream app's Vite config has a React entry and Inertia plugin. A later scaffold needs to establish how to replace those entries with templ pages, a vanilla JavaScript entry and HTMX, and continue using Laravel's native Vite hot file and manifest. Final frontend pins depend on that build test. [Fresh app Vite config](https://github.com/laravel/go/blob/v0.3.0/vite.config.ts), [Laravel Go Vite](https://laravel.com/go/docs/vite)
- shadcn-templ's documented copy workflow creates `components.json`, Go component sources, helpers, theme CSS, and a browser script bundle for components that need JavaScript. Its standalone setup documents Tailwind v4.1+ and the Tailwind CLI. With Vite in the starter stack, the scaffold still needs to verify CSS source discovery and choose how to serve component scripts and preserve them across HTMX swaps. [shadcn-templ installation](https://shadcn-templ.com/docs/installation)
- The official CLI compiles the application before it forwards commands. Verify when the scaffold generates `*_templ.go` and how it will coexist with `laravel dev`. Prefer upstream tools and documented APIs for the generated workflow. [LaraTempl CLI limitations](https://github.com/f24aalam/laratempl/blob/v0.1.0/docs/limitations.md)
- Decide how scaffolding handles existing user edits and how it removes the starter registration after installation. Generated application code should build without the starter as a runtime dependency.
