# LaraTempl Starter

LaraTempl Starter is an HTML-first application starter kit for Laravel Go, inspired by Laravel Breeze. It follows Laravel Go's package and application conventions, uses Go's existing tools, and keeps browser JavaScript to a minimum. The application will own the generated source and can remove the starter package after scaffolding.

[LaraTempl](https://github.com/f24aalam/laratempl) integrates templ rendering with Laravel Go's request lifecycle and provides route, form, session, authentication, and Vite helpers. LaraTempl Starter is a separate, independently versioned package for installing an application scaffold built on that integration.

## Phase 1 status

The native `laratempl-starter:install` command reports whether a project is eligible for installation. It locates the application module, checks its layout and linked framework version, and returns an error on failure. It performs no application file writes, migrations, or database checks. An embedded sample verifies how future scaffold files will ship with the Go module.

The planned generated stack is Laravel Go, LaraTempl, templ, HTMX, shadcn-templ, Tailwind CSS v4, vanilla JavaScript, and Vite, with Laravel Go's native authentication and Go's native testing tools. The initial scaffold will include authentication by default, including login, registration, logout, password reset, and email verification. It will also include dashboard and profile pages, password management, responsive layouts, light and dark mode, HTMX forms, server-rendered validation errors, and flash notifications.

## Intended installation

Create a fresh application with the [official Laravel CLI](https://laravel.com/go/docs/installation). This is the intended public workflow once the starter module is published.

```sh
laravel new my-app --go
cd my-app
go get github.com/f24aalam/laratempl-starter
```

In `bootstrap/app.go`, add the import `"github.com/f24aalam/laratempl-starter"` and add `laratemplstarter.New()` to `Packages` in your existing `laravel.Options`. If you are adding the field for the first time, use:

```go
Packages: []laravel.Package{
    laratemplstarter.New(),
},
```

Run the command from the application root or a subdirectory.

```sh
laravel laratempl-starter:install
```

## Compatibility

- Use Go 1.27.5 or newer. The starter module's Go directive enforces the minimum at build time.
- Phase 1 targets stable Laravel Go v0.3.x under `go.laravel.com`. The tested framework and fresh application release are v0.3.0.
- The standard layout includes `go.mod` requiring `go.laravel.com`, `main.go`, and `bootstrap/app.go`.
- The official Laravel CLI v0.5.5 was used for end-to-end verification. It builds and boots the application before it calls the command, so existing build and startup errors must be resolved first.

See [compatibility notes](docs/compatibility.md) for the verified APIs, frontend version candidates, and open decisions.

## Development

From the starter checkout, run:

```sh
go mod download
go vet ./...
go build ./...
go test ./...
```

To test the package with a fresh application, install the official Laravel CLI v0.5.5 and a Node.js version supported by the Laravel app template. CI uses Node.js 24. The test downloads a fresh app into a temporary directory, registers the local starter checkout using a Go module replacement, and executes the command through the official CLI.

```sh
LARATEMPL_STARTER_TEST_FRESH=1 go test -count=1 -run '^TestFreshApplicationCLI$' -v .
```

## License

[MIT](LICENSE)
