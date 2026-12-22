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
	for name, content := range map[string]string{"files": "ordinary file", "read me.md": "# Example", "Makefile": "first\r\n\t<script>\r\n", "empty": "", "binary": "a\x00b", "api.yaml": "openapi: 3.1.0", "other.yaml": "other: true", "a.drawio": "old", "schema.DBML": "// old"} {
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
	for path, fragment := range map[string]string{"/": `href="/read%20me.md"`, "/files": "<code>ordinary file</code>", "/Makefile": "1\n2\n</div><code>first\n\t&lt;script&gt;\n</code>", "/empty": "Empty file.", "/binary": "a\x00b", "/read%20me.md?view=source": "<code># Example</code>", "/raw/Makefile": "first\r\n\t<script>", "/schema.DBML": "drawDB schema editor", "/read%20me.md": "<h1>Example</h1>", "/api.yaml": "swagger-ui-bundle.js", "/other.yaml": "other: true"} {
		w := req("GET", path, "", "")
		if w.Code != 200 || !strings.Contains(w.Body.String(), fragment) {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body.String())
		}
	}
	for _, name := range []string{"a.drawio", "schema.DBML"} {
		rev := req("GET", "/raw/"+name, "", "").Header().Get("ETag")
		if rev == "" || req("PUT", "/raw/"+name, "new", rev).Code != 204 {
			t.Fatal("save failed")
		}
		if req("PUT", "/raw/"+name, "stale", rev).Code != 412 {
			t.Fatal("stale save accepted")
		}
		content, _ := root.ReadFile(name)
		if string(content) != "new" {
			t.Fatal("saved contents lost")
		}
	}
	if e := root.Symlink(filepath.Join(t.TempDir(), "outside"), "escape"); e != nil {
		t.Fatal(e)
	}
	if req("GET", "/raw/escape", "", "").Code == 200 {
		t.Fatal("external symlink served")
	}
}
