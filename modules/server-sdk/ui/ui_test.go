package ui

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, name, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		t.Fatalf("MkdirAll(%q) error = %v", name, err)
	}
	if err := os.WriteFile(name, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile(%q) error = %v", name, err)
	}
}

func testBuild(t *testing.T) string {
	t.Helper()

	root := t.TempDir()
	writeFile(t, filepath.Join(root, "index.html"), "<html>app</html>")
	writeFile(t, filepath.Join(root, "assets", "app-abc.js"), "console.log(1)")
	writeFile(t, filepath.Join(root, "r", "button.json"), `{"name":"button"}`)

	return root
}

func get(t *testing.T, handler http.Handler, method, target string) *httptest.ResponseRecorder {
	t.Helper()

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), method, target, nil))
	return recorder
}

func TestHandlerServesIndex(t *testing.T) {
	recorder := get(t, Handler(testBuild(t)), http.MethodGet, "/")

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	if body := recorder.Body.String(); body != "<html>app</html>" {
		t.Fatalf("body = %q, want the index page", body)
	}
	if contentType := recorder.Header().Get("Content-Type"); !strings.HasPrefix(contentType, "text/html") {
		t.Fatalf("Content-Type = %q, want text/html", contentType)
	}
	if cacheControl := recorder.Header().Get("Cache-Control"); cacheControl != "no-cache" {
		t.Fatalf("Cache-Control = %q, want no-cache", cacheControl)
	}
}

func TestHandlerCachesFingerprintedAssetsImmutably(t *testing.T) {
	recorder := get(t, Handler(testBuild(t)), http.MethodGet, "/assets/app-abc.js")

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	if cacheControl := recorder.Header().Get("Cache-Control"); cacheControl != "public, max-age=31536000, immutable" {
		t.Fatalf("Cache-Control = %q, want immutable", cacheControl)
	}
}

func TestHandlerRevalidatesOtherFiles(t *testing.T) {
	recorder := get(t, Handler(testBuild(t)), http.MethodGet, "/r/button.json")

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	if cacheControl := recorder.Header().Get("Cache-Control"); cacheControl != "no-cache" {
		t.Fatalf("Cache-Control = %q, want no-cache", cacheControl)
	}
}

func TestHandlerFallsBackForClientRoutes(t *testing.T) {
	recorder := get(t, Handler(testBuild(t)), http.MethodGet, "/auth/login")

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	if body := recorder.Body.String(); body != "<html>app</html>" {
		t.Fatalf("body = %q, want the index page", body)
	}
}

func TestHandlerDoesNotFallBackForMissingAssets(t *testing.T) {
	recorder := get(t, Handler(testBuild(t)), http.MethodGet, "/assets/missing.js")

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", recorder.Code)
	}
}

func TestHandlerRejectsWriteMethods(t *testing.T) {
	recorder := get(t, Handler(testBuild(t)), http.MethodPost, "/auth/login")

	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", recorder.Code)
	}
	if allow := recorder.Header().Get("Allow"); allow != "GET, HEAD" {
		t.Fatalf("Allow = %q, want %q", allow, "GET, HEAD")
	}
}

func TestResolveExplicitDir(t *testing.T) {
	root := testBuild(t)

	dir, ok, err := Resolve(root)
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if !ok || dir != root {
		t.Fatalf("Resolve() = (%q, %v), want (%q, true)", dir, ok, root)
	}
}

func TestResolveRejectsExplicitDirWithoutIndex(t *testing.T) {
	root := t.TempDir()

	if _, _, err := Resolve(root); err == nil {
		t.Fatal("Resolve() error = nil, want a missing index.html error")
	}
}

func TestResolveFindsPackagedLayout(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "ui", "index.html"), "<html>app</html>")

	workdir := filepath.Join(root, "bin")
	if err := os.MkdirAll(workdir, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	t.Chdir(workdir)

	dir, ok, err := Resolve("")
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if !ok {
		t.Fatal("Resolve() did not find the packaged layout")
	}
	if want := filepath.Join(root, "ui"); dir != want {
		t.Fatalf("Resolve() = %q, want %q", dir, want)
	}
}

func TestResolveFindsDevelopmentLayout(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "ui", "ui-example", "dist", "index.html"), "<html>app</html>")

	workdir := filepath.Join(root, "modules", "server-example")
	if err := os.MkdirAll(workdir, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	t.Chdir(workdir)

	dir, ok, err := Resolve("")
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if !ok {
		t.Fatal("Resolve() did not find the development layout")
	}
	if want := filepath.Join(root, "ui", "ui-example", "dist"); dir != want {
		t.Fatalf("Resolve() = %q, want %q", dir, want)
	}
}

func TestResolveReportsNothingBuilt(t *testing.T) {
	t.Chdir(t.TempDir())

	dir, ok, err := Resolve("")
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if ok {
		t.Fatalf("Resolve() = %q, want not found", dir)
	}
}

func TestResolveFindsCustomLayouts(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "ui", "ui-example", "dist", "index.html"), "<html>preview</html>")
	writeFile(t, filepath.Join(root, "solutions", "uba", "web", "dist", "index.html"), "<html>uba</html>")
	t.Chdir(root)

	dir, ok, err := Resolve("", filepath.Join("solutions", "uba", "web", "dist", "index.html"))
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if !ok {
		t.Fatal("Resolve() did not find the custom layout")
	}
	if want := filepath.Join(root, "solutions", "uba", "web", "dist"); dir != want {
		t.Fatalf("Resolve() = %q, want %q", dir, want)
	}
}

func TestFindWalksUpWorkingDirectory(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "ui", "ui-example", "dist", "index.html")
	writeFile(t, target, "ok")

	deep := filepath.Join(root, "modules", "server-example")
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	t.Chdir(deep)

	found, ok := find(filepath.Join("ui", "ui-example", "dist", "index.html"))
	if !ok {
		t.Fatal("find() did not locate the file in an ancestor directory")
	}
	if found != target {
		t.Fatalf("find() = %q, want %q", found, target)
	}
}

func TestFindAcceptsAbsolutePath(t *testing.T) {
	target := filepath.Join(t.TempDir(), "index.html")
	writeFile(t, target, "ok")

	found, ok := find(target)
	if !ok {
		t.Fatal("find() did not accept an absolute existing path")
	}
	if found != target {
		t.Fatalf("find() = %q, want %q", found, target)
	}
}

func TestFindReportsMissing(t *testing.T) {
	t.Chdir(t.TempDir())

	if found, ok := find("does/not/exist"); ok {
		t.Fatalf("find() = %q, want not found", found)
	}
}
