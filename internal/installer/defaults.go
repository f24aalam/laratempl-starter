package installer

import (
	"embed"
	"io/fs"
	"path"
)

//go:embed testdata/defaults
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
