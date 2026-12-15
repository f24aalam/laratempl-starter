package installer

import (
	"bytes"
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// manifest reports whether a scaffold file is an npm manifest whose package
// name depends on the application rather than the scaffold.
func manifest(relative string) bool {
	switch path.Base(relative) {
	case "package.json", "package-lock.json":
		return true
	default:
		return false
	}
}

// normalizeManifest drops the package name so a generated manifest can be
// compared with the known Laravel Go default regardless of the directory name.
func normalizeManifest(relative string, content []byte) []byte {
	if !manifest(relative) {
		return content
	}
	var document map[string]any
	if err := json.Unmarshal(content, &document); err != nil {
		return content
	}
	delete(document, "name")
	if packages, ok := document["packages"].(map[string]any); ok {
		if root, ok := packages[""].(map[string]any); ok {
			delete(root, "name")
		}
	}
	normalized, err := json.Marshal(document)
	if err != nil {
		return content
	}
	return normalized
}

// setManifestName rewrites the top-level package name without reformatting the
// manifest.
func setManifestName(relative string, content []byte, name string) []byte {
	if !manifest(relative) || name == "" {
		return content
	}
	var document map[string]any
	if err := json.Unmarshal(content, &document); err != nil {
		return content
	}
	current, _ := document["name"].(string)
	if current == "" {
		if path.Base(relative) != "package.json" {
			return content
		}
		return insertManifestName(content, name)
	}
	if current == name {
		return content
	}
	pattern := regexp.MustCompile(`("name"\s*:\s*)` + regexp.QuoteMeta(strconv.Quote(current)))
	return pattern.ReplaceAll(content, []byte(`${1}`+strconv.Quote(name)))
}

// insertManifestName adds a name field after the opening brace of package.json.
func insertManifestName(content []byte, name string) []byte {
	index := bytes.IndexByte(content, '{')
	if index < 0 {
		return content
	}
	rest := content[index+1:]
	consumed := 0
	for consumed < len(rest) {
		switch rest[consumed] {
		case ' ', '\t', '\r', '\n':
			consumed++
			continue
		}
		break
	}
	indent := "  "
	if consumed > 0 {
		if position := bytes.LastIndexByte(rest[:consumed], '\n'); position >= 0 {
			indent = string(rest[position+1 : consumed])
		}
		insertion := []byte(strconv.Quote("name") + ": " + strconv.Quote(name) + ",\n" + indent)
		output := make([]byte, 0, len(content)+len(insertion))
		output = append(output, content[:index+1]...)
		output = append(output, rest[:consumed]...)
		output = append(output, insertion...)
		output = append(output, rest[consumed:]...)
		return output
	}
	insertion := []byte(strconv.Quote("name") + ": " + strconv.Quote(name) + ",")
	output := make([]byte, 0, len(content)+len(insertion))
	output = append(output, content[:index+1]...)
	output = append(output, insertion...)
	output = append(output, rest...)
	return output
}

// applicationPackageName returns the npm package name for the application. It
// preserves the name a fresh Laravel Go application already declares.
func applicationPackageName(root string) string {
	full := filepath.Join(root, "package.json")
	if data, err := os.ReadFile(full); err == nil {
		var document struct {
			Name string `json:"name"`
		}
		if err := json.Unmarshal(data, &document); err == nil && document.Name != "" {
			return sanitizePackageName(document.Name)
		}
	}
	return sanitizePackageName(filepath.Base(root))
}

// sanitizePackageName keeps only characters npm accepts in a package name.
func sanitizePackageName(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	var builder strings.Builder
	for _, character := range name {
		switch {
		case character >= 'a' && character <= 'z', character >= '0' && character <= '9':
			builder.WriteRune(character)
		case character == '-', character == '_', character == '.':
			builder.WriteRune(character)
		default:
			builder.WriteByte('-')
		}
	}
	sanitized := strings.Trim(builder.String(), ".-_")
	if sanitized == "" {
		return "laravel-app"
	}
	return sanitized
}
