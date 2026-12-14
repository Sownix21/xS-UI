package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
)

func testFrontend(t *testing.T, base, bundle string, signedIn bool) http.Handler {
	t.Helper()
	engine := gin.New()
	engine.Use(gzip.Gzip(gzip.DefaultCompression))
	files := fstest.MapFS{
		"html/index.html":                  {Data: []byte(`<script src="{{ .BASE_URL }}assets/build/` + bundle + `"></script>`)},
		"html/assets/build/" + bundle:      {Data: []byte("console.log(1)")},
		"html/assets/manifest.webmanifest": {Data: []byte(`{"name":"xS-UI"}`)},
	}
	if err := mountFrontend(engine, files, base, func(*gin.Context) bool { return signedIn }); err != nil {
		t.Fatal(err)
	}
	return engine
}

func fetchPanel(h http.Handler, path, tag, encoding string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodGet, path, nil)
	r.Header.Set("If-None-Match", tag)
	r.Header.Set("Accept-Encoding", encoding)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestPanelRevalidation(t *testing.T) {
	first := testFrontend(t, "/admin/", "first.js", true)
	page := fetchPanel(first, "/admin/clients", "", "")
	tag := page.Header().Get("ETag")
	if page.Code != 200 || tag == "" || page.Header().Get("Cache-Control") != "private, no-cache" {
		t.Fatalf("initial response %d %v", page.Code, page.Header())
	}
	for _, enc := range []string{"", "gzip"} {
		repeat := fetchPanel(first, "/admin/clients", tag, enc)
		if repeat.Code != 304 || repeat.Body.Len() != 0 || repeat.Header().Get("ETag") != tag {
			t.Fatalf("unchanged (%s) %d %v, %d bytes", enc, repeat.Code, repeat.Header(), repeat.Body.Len())
		}
	}
	updated := testFrontend(t, "/admin/", "second.js", true)
	next := fetchPanel(updated, "/admin/clients", tag, "")
	if next.Code != 200 || next.Header().Get("ETag") == tag || !strings.Contains(next.Body.String(), "/admin/assets/build/second.js") {
		t.Fatalf("upgrade %d %v %s", next.Code, next.Header(), next.Body)
	}
	moved := fetchPanel(testFrontend(t, "/", "first.js", true), "/", tag, "")
	if moved.Code != 200 || moved.Header().Get("ETag") == tag {
		t.Fatal("changing the panel base path must invalidate the document")
	}
	signedOut := testFrontend(t, "/admin/", "first.js", false)
	redirect := fetchPanel(signedOut, "/admin/clients", tag, "")
	if redirect.Code != 307 || redirect.Header().Get("Location") != "/admin/login" {
		t.Fatal("cached page bypassed the login redirect")
	}
	if login := fetchPanel(signedOut, "/admin/login", "", ""); login.Header().Get("Cache-Control") != "private, no-cache" {
		t.Fatal("login must revalidate too")
	}
}

func TestPanelAssetCaching(t *testing.T) {
	h := testFrontend(t, "/panel/", "hash.js", true)
	bundle := fetchPanel(h, "/panel/assets/build/hash.js?v=1", "", "")
	if bundle.Code != 200 || bundle.Header().Get("Cache-Control") != "public, max-age=31536000, immutable" {
		t.Fatalf("bundle %d %v", bundle.Code, bundle.Header())
	}
	manifest := "/panel/assets/manifest.webmanifest"
	first := fetchPanel(h, manifest, "", "")
	tag := first.Header().Get("ETag")
	if first.Code != 200 || tag == "" || first.Header().Get("Cache-Control") != "public, no-cache" {
		t.Fatalf("manifest %d %v", first.Code, first.Header())
	}
	if same := fetchPanel(h, manifest, tag, ""); same.Code != 304 || same.Body.Len() != 0 {
		t.Fatalf("unchanged manifest %d", same.Code)
	}
	missing := fetchPanel(h, "/panel/assets/build/gone.js", "", "")
	if missing.Code != 404 || strings.Contains(missing.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("missing asset %d %v", missing.Code, missing.Header())
	}
}
