package installer

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/f24aalam/laratempl-starter/internal/scaffold"
)

type recordingExecutor struct {
	failOn string
	calls  []string
	cancel context.CancelFunc
}

func (e *recordingExecutor) Run(ctx context.Context, dir, name string, args ...string) (string, error) {
	command := name
	if len(args) > 0 {
		command += " " + strings.Join(args, " ")
	}
	e.calls = append(e.calls, command)
	if e.cancel != nil && command == "npm ci" {
		e.cancel()
		return "", ctx.Err()
	}
	if command == "npm run build" {
		if err := os.MkdirAll(filepath.Join(dir, "public", "build"), 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(filepath.Join(dir, "public", "build", "new.css"), []byte("new"), 0o644); err != nil {
			return "", err
		}
	}
	if e.failOn != "" && strings.HasPrefix(command, e.failOn) {
		return "simulated failure", errors.New("exit status 1")
	}
	if strings.Contains(command, "templ generate") {
		generated := filepath.Join(dir, "resources", "views", "pages", "generated_templ.go")
		if err := os.MkdirAll(filepath.Dir(generated), 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(generated, []byte("package pages\n"), 0o644); err != nil {
			return "", err
		}
	}
	return "", nil
}

type silentUI struct{}

func (silentUI) Step(string)    {}
func (silentUI) Info(string)    {}
func (silentUI) Success(string) {}
func (silentUI) Warn(string)    {}
func (silentUI) Error(string)   {}
func (silentUI) Verbose(string) {}
func (silentUI) Confirm(string, bool) (bool, error) {
	return false, nil
}

// fixture creates a minimal Lucid application whose files still match the
// embedded Laravel Go defaults.
func fixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"go.mod":  "module app\n\ngo 1.27.5\n\nrequire go.laravel.com v0.4.0\n",
		"main.go": "package main\n\nfunc main() {}\n",
		".env":    "APP_KEY=keep-me\nDATABASE_URL=postgres://localhost/keep\n",
	}
	for relative, content := range files {
		full := filepath.Join(root, relative)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, relative := range []string{
		"bootstrap/app.go",
		"resources/views/app.html",
		"resources/resources.go",
		"tsconfig.json",
		"routes/web.go",
		"resources/js/app.tsx",
	} {
		data, ok := defaultFile(relative)
		if !ok {
			t.Fatalf("default %s is not embedded", relative)
		}
		full := filepath.Join(root, filepath.FromSlash(relative))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestInstallRollsBackFileChanges(t *testing.T) {
	for _, stage := range []string{"go get", "go tool templ generate", "npm ci", "npm run build", "go build", "cancel"} {
		t.Run(stage, func(t *testing.T) {
			testInstallRollback(t, stage)
		})
	}
}

func TestPlanAcceptsDefaultsFromUpgradedApplication(t *testing.T) {
	root := fixture(t)
	for _, relative := range []string{"models/user.go", "vite.config.ts", "resources/js/pages/Welcome.tsx"} {
		content, err := defaults.ReadFile("testdata/defaults-v0.3/" + relative)
		if err != nil {
			t.Fatal(err)
		}
		writeAppFile(t, root, relative, string(content), "")
	}
	plan, err := BuildPlan(root, scaffold.App, "v0.4.0", false)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Blocked() {
		t.Fatalf("old skeleton defaults were classified as custom files: %v", plan.Conflicts)
	}
}

func testInstallRollback(t *testing.T, stage string) {
	root := fixture(t)
	existing := map[string]string{
		"resources/views/custom.templ":             "custom view",
		"resources/views/pages/generated_templ.go": "previous generated source",
		"public/assets/js/custom.js":               "custom script",
		"public/build/previous.css":                "previous asset",
		"config/database.go":                       "custom database configuration",
	}
	for path, content := range existing {
		full := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o640); err != nil {
			t.Fatal(err)
		}
	}
	plan, err := BuildPlan(root, scaffold.App, "v0.4.0", true)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Blocked() {
		t.Fatalf("unexpected conflicts: %v", plan.Conflicts)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	executor := &recordingExecutor{failOn: stage}
	if stage == "cancel" {
		executor.cancel = cancel
	}
	engine := &Engine{Root: root, Scaffold: scaffold.App, Framework: "v0.4.0", UI: silentUI{}, Executor: executor}
	err = engine.Install(ctx, plan)
	if err == nil {
		t.Fatal("expected the installation to fail")
	}

	if stage == "cancel" && !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}
	if stage != "go build" && executor.calls[len(executor.calls)-1] == "go build ./..." {
		t.Fatal("installation reached the final build after a failure")
	}
	for path, want := range existing {
		full := filepath.Join(root, path)
		got, err := os.ReadFile(full)
		if err != nil || string(got) != want {
			t.Errorf("restore %s: got %q, err %v", path, got, err)
		}
		info, err := os.Stat(full)
		if err == nil && info.Mode().Perm() != 0o640 {
			t.Errorf("restore %s: mode %v", path, info.Mode().Perm())
		}
	}

	if _, err := os.Stat(filepath.Join(root, MarkerFile)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("marker should not exist after rollback: %v", err)
	}
	for _, relative := range []string{
		"handlers/welcome/welcome.go",
		"resources/views/pages/welcome.templ",
		"public/build/new.css",
	} {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(relative))); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s should have been removed by rollback: %v", relative, err)
		}
	}
	for _, relative := range []string{
		"bootstrap/app.go",
		"resources/views/app.html",
		"resources/resources.go",
		"tsconfig.json",
		"resources/js/app.tsx",
	} {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(relative)))
		if err != nil {
			t.Errorf("read restored %s: %v", relative, err)
			continue
		}
		if want, _ := defaultFile(relative); string(data) != string(want) {
			t.Errorf("%s was not restored", relative)
		}
	}
	env, err := os.ReadFile(filepath.Join(root, ".env"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(env), "APP_KEY=keep-me") {
		t.Fatalf(".env was changed:\n%s", env)
	}
}

func TestInstallSucceedsAndWritesMarker(t *testing.T) {
	root := fixture(t)
	plan, err := BuildPlan(root, scaffold.App, "v0.4.0", false)
	if err != nil {
		t.Fatal(err)
	}
	engine := &Engine{Root: root, Scaffold: scaffold.App, Framework: "v0.4.0", UI: silentUI{}, Executor: &recordingExecutor{}}
	if err := engine.Install(context.Background(), plan); err != nil {
		t.Fatal(err)
	}
	marker, ok, err := readMarker(root)
	if err != nil || !ok {
		t.Fatalf("marker = %+v, ok = %v, err = %v", marker, ok, err)
	}
	if marker.Scaffold != "app" || marker.UI != "shadcn" {
		t.Fatalf("unexpected marker: %+v", marker)
	}
	if _, err := os.Stat(filepath.Join(root, "handlers", "welcome", "welcome.go")); err != nil {
		t.Fatalf("scaffold file was not published: %v", err)
	}
	packageJSON, err := os.ReadFile(filepath.Join(root, "package.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(packageJSON), `"name": "`+sanitizePackageName(filepath.Base(root))+`"`) {
		t.Fatalf("package.json is missing the application name:\n%s", packageJSON)
	}
}
