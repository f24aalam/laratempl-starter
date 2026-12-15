package installer

import (
	"strings"
	"testing"
)

func TestSetManifestName(t *testing.T) {
	lock := []byte(`{
  "name": "playground",
  "lockfileVersion": 3,
  "packages": {
    "": {
      "name": "playground",
      "dependencies": {}
    }
  }
}
`)
	got := setManifestName("package-lock.json", lock, "my-app")
	if strings.Contains(string(got), "playground") {
		t.Fatalf("package name was not replaced:\n%s", got)
	}
	if strings.Count(string(got), `"name": "my-app"`) != 2 {
		t.Fatalf("expected both names to change:\n%s", got)
	}
}

func TestInsertManifestName(t *testing.T) {
	manifest := []byte("{\n    \"private\": true,\n    \"type\": \"module\"\n}\n")
	got := setManifestName("package.json", manifest, "my-app")
	want := "{\n    \"name\": \"my-app\",\n    \"private\": true,\n    \"type\": \"module\"\n}\n"
	if string(got) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestNormalizeManifestIgnoresName(t *testing.T) {
	a := []byte(`{"name":"first","private":true,"packages":{"":{"name":"first","version":"1.0.0"}}}`)
	b := []byte(`{"name":"second","private":true,"packages":{"":{"name":"second","version":"1.0.0"}}}`)
	if string(normalizeManifest("package-lock.json", a)) != string(normalizeManifest("package-lock.json", b)) {
		t.Fatal("normalized manifests should be equal")
	}
}

func TestSanitizePackageName(t *testing.T) {
	for input, want := range map[string]string{
		"My Cool App!": "my-cool-app",
		"install1":     "install1",
		"..":           "laravel-app",
		"ACME_Web.App": "acme_web.app",
	} {
		if got := sanitizePackageName(input); got != want {
			t.Errorf("sanitizePackageName(%q) = %q, want %q", input, got, want)
		}
	}
}
