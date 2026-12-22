package main

import (
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestGitChangesPage(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s (%v)", args, out, err)
		}
	}
	write := func(name, content string) {
		t.Helper()
		if err := root.WriteFile(name, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	run("init", "-q")
	write("tracked", "one\nstaged\n")
	write("binary", "\x00data")
	run("add", "tracked", "binary")
	write("tracked", "one\n<script>\n")
	write("new", "untracked")
	a := app{root: root, host: "127.0.0.1:7331"}
	for name, fragments := range map[string][]string{
		"tracked": {`class="diff-addition"><td></td><td>2</td><td>&#43;staged`, `class="diff-deletion"><td>2</td><td></td><td>-staged`, `<td>1</td><td>1</td>`, "&lt;script&gt;"},
		"binary":  {"Binary file changed."},
		"new":     {"Untracked file."},
	} {
		w := httptest.NewRecorder()
		a.ServeHTTP(w, httptest.NewRequest("GET", "http://"+a.host+"/git/"+name, nil))
		for _, fragment := range fragments {
			if w.Code != 200 || !strings.Contains(w.Body.String(), fragment) {
				t.Fatalf("%s: missing %q in %s", name, fragment, w.Body.String())
			}
		}
	}
}
