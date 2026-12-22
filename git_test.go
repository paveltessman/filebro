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
	if err := root.Mkdir("git", 0700); err != nil {
		t.Fatal(err)
	}
	write("git/notes", "project notes")
	a := app{root: root, host: "127.0.0.1:7331"}
	for name, fragments := range map[string][]string{
		"/?view=git":          {`href="/git/notes?view=git"`, `href="/tracked?view=git"`, "Modified", "Added", `href="/new?view=git"`, "Untracked"},
		"/git":                {`href="/git/notes"`},
		"/git/notes":          {"<code>project notes</code>"},
		"/git/notes?view=git": {"Untracked file."},
		"/tracked?view=git":   {`class="diff-addition"><td></td><td>2</td><td>&#43;staged`, `class="diff-deletion"><td>2</td><td></td><td>-staged`, `<td>1</td><td>1</td>`, "&lt;script&gt;"},
		"/binary?view=git":    {"Binary file changed."},
		"/new?view=git":       {"Untracked file."},
	} {
		w := httptest.NewRecorder()
		a.ServeHTTP(w, httptest.NewRequest("GET", "http://"+a.host+name, nil))
		for _, fragment := range fragments {
			if w.Code != 200 || !strings.Contains(w.Body.String(), fragment) {
				t.Fatalf("%s: missing %q in %s", name, fragment, w.Body.String())
			}
		}
	}
}

func TestWorkspaceGitStatus(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	for _, project := range []string{"one", "two"} {
		if out, err := exec.Command("git", "-C", root.Name(), "init", "-q", project).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		if err := root.Mkdir(project+"/src", 0700); err != nil {
			t.Fatal(err)
		}
		if err := root.WriteFile(project+"/notes", []byte(project+" notes"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	a := app{root: root, host: "localhost"}
	for _, project := range []string{"one", "two"} {
		for url, fragment := range map[string]string{
			"/" + project + "/src":            "href=\"/" + project + "/src?view=git\"",
			"/" + project + "/src?view=git":   "href=\"/" + project + "/notes?view=git\"",
			"/" + project + "/notes?view=git": "&#43;" + project + " notes",
		} {
			w := httptest.NewRecorder()
			a.ServeHTTP(w, httptest.NewRequest("GET", "http://localhost"+url, nil))
			if w.Code != 200 || !strings.Contains(w.Body.String(), fragment) {
				t.Fatalf("%s: missing %q in %s", url, fragment, w.Body.String())
			}
		}
	}
}
