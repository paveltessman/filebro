package main

import (
	"context"
	"net/http"
	"os/exec"
	"path"
	"strings"
	"time"
)

func (a *app) git(w http.ResponseWriter, r *http.Request, name string) {
	info, e := a.root.Stat(name)
	if e != nil || !info.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	run := func(args ...string) (string, error) {
		cmd := exec.CommandContext(ctx, "git", append([]string{"--no-optional-locks", "--literal-pathspecs", "-c", "core.fsmonitor=false", "-C", a.root.Name()}, args...)...)
		out, e := cmd.Output()
		return string(out), e
	}
	p := page{Name: path.Base(name), Path: name, Parent: path.Dir(name), Kind: "git"}
	status, e := run("status", "--short", "--", name)
	if e != nil {
		p.Status = "Git unavailable or outside a working tree."
	} else {
		p.Status = strings.TrimRight(status, "\n")
		if p.Status == "" {
			p.Status = "No changes reported."
		}
		diff := func(extra ...string) string {
			args := append([]string{"diff", "--no-ext-diff", "--no-textconv", "--no-color"}, extra...)
			out, e := run(append(args, "--", name)...)
			if e != nil {
				return "Unable to read diff."
			}
			if out == "" {
				return "No changes."
			}
			return out
		}
		p.Staged = diff("--cached")
		p.Unstaged = diff()
	}
	a.render(w, p)
}
