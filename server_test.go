package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFileWorkflow(t *testing.T) {
	dir := t.TempDir()
	root, e := os.OpenRoot(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer root.Close()
	a := app{root: root, host: "127.0.0.1:7331"}
	for name, content := range map[string]string{"read me.md": "# Example", "api.yaml": "openapi: 3.1.0", "other.yaml": "other: true", "a.drawio": "old"} {
		if e := root.WriteFile(name, []byte(content), 0640); e != nil {
			t.Fatal(e)
		}
	}
	req := func(method, path, body, rev string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "http://"+a.host+path, strings.NewReader(body))
		r.Header.Set("Origin", "http://"+a.host)
		r.Header.Set("If-Match", rev)
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		return w
	}
	for path, fragment := range map[string]string{"/files/": "read%20me.md", "/files/read%20me.md": "<h1>Example</h1>", "/files/api.yaml": "swagger-ui-bundle.js", "/files/other.yaml": "other: true"} {
		w := req("GET", path, "", "")
		if w.Code != 200 || !strings.Contains(w.Body.String(), fragment) {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body.String())
		}
	}
	rev := req("GET", "/raw/a.drawio", "", "").Header().Get("ETag")
	if rev == "" || req("PUT", "/raw/a.drawio", "new", rev).Code != 204 {
		t.Fatal("save failed")
	}
	if req("PUT", "/raw/a.drawio", "stale", rev).Code != 412 {
		t.Fatal("stale save accepted")
	}
	content, _ := root.ReadFile("a.drawio")
	if string(content) != "new" {
		t.Fatal("saved contents lost")
	}
	if e := root.Symlink(filepath.Join(t.TempDir(), "outside"), "escape"); e != nil {
		t.Fatal(e)
	}
	if req("GET", "/raw/escape", "", "").Code == 200 {
		t.Fatal("external symlink served")
	}
}
