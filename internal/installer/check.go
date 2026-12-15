package installer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/mod/modfile"

	"github.com/f24aalam/laratempl-starter/internal/scaffold"
)

// Prerequisites holds the verified toolchain versions.
type Prerequisites struct {
	Go      string
	Node    string
	NPM     string
	NodeRaw string
}

// CheckPrerequisites verifies the tools the installer invokes. It never
// installs software and never changes the application.
func CheckPrerequisites(ctx context.Context, root string, definition scaffold.Definition, executor Executor) (Prerequisites, error) {
	var prerequisites Prerequisites

	cli, err := exec.LookPath("laravel")
	if err != nil {
		return prerequisites, errors.New("Laravel CLI is not on PATH; install Laravel CLI 0.5.5 or newer")
	}
	version, err := toolVersion(ctx, executor, root, cli, "--version")
	if err != nil {
		return prerequisites, fmt.Errorf("read the Laravel CLI version: %w", err)
	}
	if number, ok := strings.CutPrefix(version, "Laravel CLI "); !ok || compareVersions(number, "0.5.5") < 0 {
		return prerequisites, fmt.Errorf("Laravel CLI 0.5.5 or newer is required; found %q", version)
	}

	goBinary, err := exec.LookPath("go")
	if err != nil {
		return prerequisites, errors.New("Go is not installed or not on PATH")
	}
	goVersion, err := toolVersion(ctx, executor, root, goBinary, "env", "GOVERSION")
	if err != nil {
		return prerequisites, fmt.Errorf("read the Go version: %w", err)
	}
	prerequisites.Go = strings.TrimPrefix(goVersion, "go")
	required, err := moduleGoVersion(root)
	if err != nil {
		return prerequisites, err
	}
	if compareVersions(prerequisites.Go, required) < 0 {
		return prerequisites, fmt.Errorf("Go %s or newer is required, but %s is installed", required, prerequisites.Go)
	}

	nodeBinary, err := exec.LookPath("node")
	if err != nil {
		return prerequisites, errors.New("Node.js is not installed or not on PATH")
	}
	nodeVersion, err := toolVersion(ctx, executor, root, nodeBinary, "--version")
	if err != nil {
		return prerequisites, fmt.Errorf("read the Node.js version: %w", err)
	}
	prerequisites.NodeRaw = strings.TrimPrefix(strings.TrimSpace(nodeVersion), "v")
	prerequisites.Node = prerequisites.NodeRaw
	engine, err := nodeEngine(definition)
	if err != nil {
		return prerequisites, err
	}
	if !supportsNode(prerequisites.NodeRaw, engine) {
		return prerequisites, fmt.Errorf("Node.js %s is unsupported (this scaffold requires %s); install a supported Node.js release", prerequisites.NodeRaw, engine)
	}

	npmBinary, err := exec.LookPath("npm")
	if err != nil {
		return prerequisites, errors.New("npm is not installed or not on PATH")
	}
	npmVersion, err := toolVersion(ctx, executor, root, npmBinary, "--version")
	if err != nil {
		return prerequisites, fmt.Errorf("read the npm version: %w", err)
	}
	prerequisites.NPM = strings.TrimSpace(npmVersion)

	info, err := os.Stat(root)
	if err != nil {
		return prerequisites, fmt.Errorf("inspect the application root: %w", err)
	}
	if !info.IsDir() {
		return prerequisites, fmt.Errorf("%s is not a directory", root)
	}
	if info.Mode().Perm()&0o200 == 0 {
		return prerequisites, fmt.Errorf("the application root %s is not writable", root)
	}
	return prerequisites, nil
}

func toolVersion(ctx context.Context, executor Executor, dir, name string, args ...string) (string, error) {
	output, err := executor.Run(ctx, dir, name, args...)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(output), nil
}

func moduleGoVersion(root string) (string, error) {
	full, err := resolveInside(root, "go.mod")
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(full)
	if err != nil {
		return "", err
	}
	file, err := modfile.Parse("go.mod", data, nil)
	if err != nil {
		return "", fmt.Errorf("parse go.mod: %w", err)
	}
	if file.Go == nil || file.Go.Version == "" {
		return "1.21", nil
	}
	return file.Go.Version, nil
}

func nodeEngine(definition scaffold.Definition) (string, error) {
	files, err := definition.Files()
	if err != nil {
		return "", err
	}
	embedded, ok := files["package.json"]
	if !ok {
		return "", errors.New("the scaffold has no package.json")
	}
	data, err := scaffold.Read(embedded)
	if err != nil {
		return "", err
	}
	var manifest struct {
		Engines struct {
			Node string `json:"node"`
		} `json:"engines"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return "", fmt.Errorf("parse package.json engines: %w", err)
	}
	if manifest.Engines.Node == "" {
		return "", nil
	}
	return manifest.Engines.Node, nil
}

// supportsNode matches the simple semver range the scaffold publishes:
// caret ranges joined with ||, optionally including a >= lower bound.
func supportsNode(version, constraint string) bool {
	version = strings.TrimPrefix(version, "v")
	constraint = strings.TrimSpace(constraint)
	if constraint == "" {
		return true
	}
	for _, alternative := range strings.Split(constraint, "||") {
		if matchesConstraint(version, strings.TrimSpace(alternative)) {
			return true
		}
	}
	return false
}

func matchesConstraint(version, constraint string) bool {
	switch {
	case strings.HasPrefix(constraint, "^"):
		lower := strings.TrimPrefix(constraint, "^")
		parts := numericParts(version)
		base := numericParts(lower)
		if len(parts) < 2 || len(base) < 2 {
			return false
		}
		return compareVersions(version, lower) >= 0 && parts[0] == base[0]
	case strings.HasPrefix(constraint, ">="):
		return compareVersions(version, strings.TrimPrefix(constraint, ">=")) >= 0
	case strings.HasPrefix(constraint, ">"):
		return compareVersions(version, strings.TrimPrefix(constraint, ">")) > 0
	default:
		return compareVersions(version, constraint) == 0
	}
}

func compareVersions(a, b string) int {
	left := numericParts(a)
	right := numericParts(b)
	for index := 0; index < 3; index++ {
		var x, y int
		if index < len(left) {
			x = left[index]
		}
		if index < len(right) {
			y = right[index]
		}
		if x < y {
			return -1
		}
		if x > y {
			return 1
		}
	}
	return 0
}

func numericParts(version string) []int {
	version = strings.TrimPrefix(strings.TrimSpace(version), "v")
	if index := strings.IndexAny(version, "-+"); index >= 0 {
		version = version[:index]
	}
	parts := strings.Split(version, ".")
	numbers := make([]int, 0, len(parts))
	for _, part := range parts {
		number, err := strconv.Atoi(part)
		if err != nil {
			return numbers
		}
		numbers = append(numbers, number)
	}
	return numbers
}

// isAlreadyInstalled returns whether a completed installation marker exists.
func isAlreadyInstalled(root string) (Marker, bool, error) {
	return readMarker(root)
}

// checkPlanPermissions checks existing file destinations and the nearest
// existing parent of destinations that will be created.
func checkPlanPermissions(plan *Plan) error {
	for _, file := range plan.Files {
		if file.Kind != Keep {
			if err := checkMutationPath(plan.Root, file.Path, true); err != nil {
				return err
			}
		}
	}
	for _, removal := range plan.Removals {
		if err := checkMutationPath(plan.Root, removal.Path, false); err != nil {
			return err
		}
	}
	for _, path := range []string{"go.mod", "go.sum", MarkerFile} {
		if err := checkMutationPath(plan.Root, path, true); err != nil {
			return err
		}
	}
	return nil
}

func checkMutationPath(root, relative string, write bool) error {
	full, err := resolveInside(root, relative)
	if err != nil {
		return err
	}
	info, err := os.Lstat(full)
	if err == nil && info.IsDir() && !write {
		err = filepath.WalkDir(full, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.Type()&os.ModeSymlink != 0 {
				return fmt.Errorf("refuses to remove directory containing symlink %s", path)
			}
			if entry.IsDir() {
				info, err := entry.Info()
				if err != nil {
					return err
				}
				if info.Mode().Perm()&0o222 == 0 {
					return fmt.Errorf("directory %s is read-only", path)
				}
			}
			return nil
		})
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if write && info != nil {
		if !info.Mode().IsRegular() || info.Mode().Perm()&0o222 == 0 {
			return fmt.Errorf("installation destination %s is not a writable regular file", relative)
		}
		file, err := os.OpenFile(full, os.O_WRONLY, 0)
		if err != nil {
			return fmt.Errorf("check write access for %s: %w", relative, err)
		}
		if err := file.Close(); err != nil {
			return err
		}
	}
	for parent := filepath.Dir(full); ; parent = filepath.Dir(parent) {
		info, err := os.Stat(parent)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if !info.IsDir() || info.Mode().Perm()&0o222 == 0 {
			return fmt.Errorf("installation destination %s has an unwritable parent %s", relative, parent)
		}
		return nil
	}
}
