package installer

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type originalFile struct {
	existed bool
	data    []byte
	mode    fs.FileMode
}

// journal records reversible file changes. External effects such as Go module
// downloads, npm caches, and installed node_modules are reported but cannot be
// undone by a file journal.
type journal struct {
	root      string
	originals map[string]originalFile
	dirs      map[string]bool
	before    map[string]bool
}

func newJournal(root string) *journal {
	return &journal{
		root:      root,
		originals: map[string]originalFile{},
		dirs:      map[string]bool{},
	}
}

func (j *journal) preserve(abs string) error {
	if _, ok := j.originals[abs]; ok {
		return nil
	}
	info, err := os.Lstat(abs)
	if errors.Is(err, fs.ErrNotExist) {
		j.originals[abs] = originalFile{existed: false}
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refuses to modify the symlink %s", abs)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s is not a regular file", abs)
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return err
	}
	j.originals[abs] = originalFile{existed: true, data: data, mode: info.Mode().Perm()}
	return nil
}

func (j *journal) ensureDir(abs string) error {
	if info, err := os.Stat(abs); err == nil {
		if !info.IsDir() {
			return fmt.Errorf("%s is not a directory", abs)
		}
		return nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := j.ensureDir(filepath.Dir(abs)); err != nil {
		return err
	}
	if err := os.Mkdir(abs, 0o755); err != nil {
		return err
	}
	j.dirs[abs] = true
	return nil
}

func (j *journal) write(abs string, content []byte) error {
	if err := j.preserve(abs); err != nil {
		return err
	}
	if err := j.ensureDir(filepath.Dir(abs)); err != nil {
		return err
	}
	original, existed := j.originals[abs]
	mode := fs.FileMode(0o644)
	if existed && original.existed && original.mode != 0 {
		mode = original.mode
	}
	if err := os.WriteFile(abs, content, mode); err != nil {
		return err
	}
	return nil
}

func (j *journal) remove(abs string) error {
	if err := j.preserve(abs); err != nil {
		return err
	}
	return os.Remove(abs)
}

func (j *journal) removeTree(abs string) error {
	return filepath.WalkDir(abs, func(current string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if entry.Type()&os.ModeSymlink != 0 {
				return fmt.Errorf("refuses to follow the symlink %s", current)
			}
			return nil
		}
		return j.preserve(current)
	})
}

// removeTreeFiles records and deletes the files under a generated directory.
func (j *journal) removeTreeFiles(abs string) error {
	if err := j.removeTree(abs); err != nil {
		return err
	}
	return os.RemoveAll(abs)
}

// visitGenerated visits only files owned by the installer’s generators.
func (j *journal) visitGenerated(visit func(string) error) error {
	roots := []string{"resources/views", "public/assets/js", "public/build"}
	for _, relative := range roots {
		root, err := resolveInside(j.root, relative)
		if err != nil {
			return err
		}
		err = filepath.WalkDir(root, func(current string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.Type()&os.ModeSymlink != 0 {
				return fmt.Errorf("refuses to traverse generated output symlink %s", current)
			}
			if entry.IsDir() {
				return nil
			}
			name := entry.Name()
			if relative == "public/build" ||
				relative == "resources/views" && (strings.HasSuffix(name, "_templ.go") || name == "scripts_bundle.go") ||
				relative == "public/assets/js" && strings.HasPrefix(name, "shadcn-templ-") && strings.HasSuffix(name, ".js") {
				return visit(current)
			}
			return nil
		})
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return nil
}

func (j *journal) snapshot() error {
	j.before = map[string]bool{}
	return j.visitGenerated(func(path string) error {
		j.before[path] = true
		return j.preserve(path)
	})
}

func (j *journal) rollback() error {
	var problems []error
	if err := j.visitGenerated(func(path string) error {
		if !j.before[path] {
			if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
				problems = append(problems, err)
			}
		}
		return nil
	}); err != nil {
		problems = append(problems, err)
	}

	paths := make([]string, 0, len(j.originals))
	for path := range j.originals {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	for _, path := range paths {
		relative, err := filepath.Rel(j.root, path)
		if err == nil {
			_, err = resolveInside(j.root, relative)
		}
		if err != nil {
			problems = append(problems, err)
			continue
		}
		original := j.originals[path]
		if !original.existed {
			if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
				problems = append(problems, err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			problems = append(problems, err)
			continue
		}
		mode := original.mode
		if mode == 0 {
			mode = 0o644
		}
		if err := os.WriteFile(path, original.data, mode); err != nil {
			problems = append(problems, err)
		}
	}

	directories := make([]string, 0, len(j.dirs))
	for dir := range j.dirs {
		directories = append(directories, dir)
	}
	slices.SortFunc(directories, func(a, b string) int { return len(b) - len(a) })
	for _, dir := range directories {
		if err := os.Remove(dir); err != nil && !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, fs.ErrInvalid) {
			// Non-empty directories belong to other operations and stay.
			continue
		}
	}
	return errors.Join(problems...)
}
