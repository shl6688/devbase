package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func testAssets() fstest.MapFS {
	return fstest.MapFS{
		"index.html":                  &fstest.MapFile{Data: []byte(`<!doctype html><html><head><title>test</title></head><body><div id="root"></div><script type="module" src="/assets/app.js"></script></body></html>`)},
		"assets/app.js":               &fstest.MapFile{Data: []byte("console.log(1)")},
		"plugins.json":                &fstest.MapFile{Data: []byte(`{"plugins":[]}`)},
		"plugins/foundation/index.js": &fstest.MapFile{Data: []byte("export default 1")},
		"favicon.ico":                 &fstest.MapFile{Data: []byte("icon")},
	}
}

func testHandler(t *testing.T, api http.Handler) http.Handler {
	t.Helper()

	if api == nil {
		api = http.NotFoundHandler()
	}

	return newHandler(api, testAssets(), Options{
		AppName:     "test-app",
		AppVersion:  "0.0.1",
		Environment: "test",
	})
}

func do(t *testing.T, handler http.Handler, method string, target string) *httptest.ResponseRecorder {
	t.Helper()

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(method, target, nil)
	handler.ServeHTTP(recorder, request)

	return recorder
}

func TestHealthAndAPIPassThrough(t *testing.T) {
	called := make([]string, 0, 2)

	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = append(called, r.URL.Path)
		w.WriteHeader(http.StatusTeapot)
	})

	handler := testHandler(t, api)

	if got := do(t, handler, http.MethodGet, "/health").Code; got != http.StatusTeapot {
		t.Fatalf("/health status = %d, want %d", got, http.StatusTeapot)
	}

	if got := do(t, handler, http.MethodGet, "/api/plugins").Code; got != http.StatusTeapot {
		t.Fatalf("/api/plugins status = %d, want %d", got, http.StatusTeapot)
	}

	if len(called) != 2 || called[0] != "/health" || called[1] != "/api/plugins" {
		t.Fatalf("api handler paths = %v", called)
	}
}

func TestIndexInjectsRuntimeConfig(t *testing.T) {
	response := do(t, testHandler(t, nil), http.MethodGet, "/")

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}

	if cache := response.Header().Get("cache-control"); cache != cacheNone {
		t.Fatalf("cache-control = %q, want %q", cache, cacheNone)
	}

	body := response.Body.String()
	if !strings.Contains(body, `id="devbase-runtime"`) {
		t.Fatalf("runtime element missing: %s", body)
	}

	if !strings.Contains(body, `"app.name":"test-app"`) {
		t.Fatalf("runtime config missing app name: %s", body)
	}

	runtimeIndex := strings.Index(body, `id="devbase-runtime"`)
	moduleIndex := strings.Index(body, `<script type="module"`)
	if runtimeIndex < 0 || moduleIndex < 0 || runtimeIndex > moduleIndex {
		t.Fatalf("runtime element must precede the module script")
	}

	if strings.Contains(strings.ToLower(body), "secret") || strings.Contains(body, "password") {
		t.Fatalf("index must not contain secrets: %s", body)
	}
}

func TestIndexInjectionFallsBackToHead(t *testing.T) {
	assets := fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte(`<html><head><title>t</title></head><body></body></html>`)},
	}

	handler := newHandler(nil, assets, Options{AppName: "a"})
	response := do(t, handler, http.MethodGet, "/")

	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `id="devbase-runtime"`) {
		t.Fatalf("runtime element missing when no module script exists: %d %s", response.Code, response.Body.String())
	}
}

func TestAssetsAreImmutable(t *testing.T) {
	response := do(t, testHandler(t, nil), http.MethodGet, "/assets/app.js")

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}

	if cache := response.Header().Get("cache-control"); cache != cacheImmutable {
		t.Fatalf("cache-control = %q, want %q", cache, cacheImmutable)
	}

	if body := response.Body.String(); body != "console.log(1)" {
		t.Fatalf("body = %q", body)
	}
}

func TestManifestAndPluginChunksAreNoCache(t *testing.T) {
	handler := testHandler(t, nil)

	for _, target := range []string{"/plugins.json", "/plugins/foundation/index.js"} {
		response := do(t, handler, http.MethodGet, target)

		if response.Code != http.StatusOK {
			t.Fatalf("%s status = %d, want 200", target, response.Code)
		}

		if cache := response.Header().Get("cache-control"); cache != cacheNone {
			t.Fatalf("%s cache-control = %q, want %q", target, cache, cacheNone)
		}
	}
}

func TestManifestFallsBackToEmptyList(t *testing.T) {
	assets := fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte(`<html></html>`)},
	}

	response := do(t, newHandler(nil, assets, Options{}), http.MethodGet, "/plugins.json")

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}

	if body := response.Body.String(); body != `{"version":1,"plugins":[]}` {
		t.Fatalf("body = %q", body)
	}
}

func TestSPAFallbackOnlyForDocuments(t *testing.T) {
	handler := testHandler(t, nil)

	if got := do(t, handler, http.MethodGet, "/deep/link").Code; got != http.StatusOK {
		t.Fatalf("document fallback status = %d, want 200", got)
	}

	if got := do(t, handler, http.MethodGet, "/missing.js").Code; got != http.StatusNotFound {
		t.Fatalf("missing asset status = %d, want 404", got)
	}

	if got := do(t, handler, http.MethodPost, "/deep/link").Code; got != http.StatusNotFound {
		t.Fatalf("POST fallback status = %d, want 404", got)
	}
}

func TestTraversalAndDirectoriesAreRejected(t *testing.T) {
	handler := testHandler(t, nil)

	for _, target := range []string{"/assets/../index.html", "/assets/%2e%2e/index.html", "/plugins/../index.html"} {
		if got := do(t, handler, http.MethodGet, target).Code; got != http.StatusNotFound {
			t.Fatalf("%s status = %d, want 404", target, got)
		}
	}

	if got := do(t, handler, http.MethodGet, "/assets/").Code; got != http.StatusNotFound {
		t.Fatalf("directory listing status = %d, want 404", got)
	}
}

func TestExactRootFileIsServed(t *testing.T) {
	response := do(t, testHandler(t, nil), http.MethodGet, "/favicon.ico")

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}

	if cache := response.Header().Get("cache-control"); cache != cacheNone {
		t.Fatalf("cache-control = %q, want %q", cache, cacheNone)
	}
}
