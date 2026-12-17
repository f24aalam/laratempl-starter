package installer

import (
	"bytes"
	"embed"
	"io/fs"
	"path"
)

//go:embed testdata/defaults testdata/defaults-v0.3
var defaults embed.FS

// defaultFile returns the known Laravel Go default content for a file relative
// to the application root. The installer uses it to distinguish untouched
// framework files from developer-owned changes.
func defaultFile(relative string) ([]byte, bool) {
	data, err := fs.ReadFile(defaults, path.Join("testdata/defaults", relative))
	if err != nil {
		return nil, false
	}
	return data, true
}

// matchesDefault also accepts v0.3 skeleton files that survived a framework upgrade.
func matchesDefault(relative string, current []byte) bool {
	current = normalizeManifest(relative, current)
	for _, directory := range []string{"testdata/defaults", "testdata/defaults-v0.3"} {
		known, err := fs.ReadFile(defaults, path.Join(directory, relative))
		if err == nil && bytes.Equal(current, normalizeManifest(relative, known)) {
			return true
		}
	}
	return false
}
