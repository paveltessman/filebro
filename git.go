package main

import (
	"context"
	"net/http"
	"os/exec"
	"path"
	"regexp"
	"strconv"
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
	status, e := run("status", "--short", "--untracked-files=all", "--", name)
	if e != nil {
		p.Status = "Git unavailable or outside a working tree."
	} else {
		p.Status = strings.TrimRight(status, "\n")
		if p.Status == "" {
			p.Status = "No changes reported."
		}
		diff := func(extra ...string) *fileDiff {
			args := append([]string{"diff", "--no-ext-diff", "--no-textconv", "--no-color", "--no-relative", "--output-indicator-new=+", "--output-indicator-old=-", "--output-indicator-context= "}, extra...)
			out, e := run(append(args, "--", name)...)
			if e != nil {
				return &fileDiff{Message: "Unable to read diff."}
			}
			if out == "" {
				return &fileDiff{Message: "No changes."}
			}
			return parseDiff(out)
		}
		if strings.HasPrefix(status, "?? ") {
			p.Status = "Untracked file. Stage it to see its diff."
		} else {
			p.Staged = diff("--cached")
			p.Unstaged = diff()
		}
	}
	a.render(w, p)
}

type fileDiff struct {
	Message string
	Rows    []diffRow
}

type diffRow struct {
	Kind, Text string
	Old, New   int
}

var hunkHeader = regexp.MustCompile("^@@ -([0-9]+)(,[0-9]+)? \\+([0-9]+)(,[0-9]+)? @@")

func parseDiff(patch string) *fileDiff {
	d := &fileDiff{}
	var old, next int
	inHunk := false
	for line := range strings.SplitSeq(strings.TrimSuffix(patch, "\n"), "\n") {
		row := diffRow{Kind: "meta", Text: line}
		if m := hunkHeader.FindStringSubmatch(line); m != nil {
			old, _ = strconv.Atoi(m[1])
			next, _ = strconv.Atoi(m[3])
			inHunk = true
			row.Kind = "hunk"
		} else if inHunk && len(line) > 0 {
			switch line[0] {
			case ' ':
				row.Kind, row.Old, row.New = "context", old, next
				old++
				next++
			case '-':
				row.Kind, row.Old = "deletion", old
				old++
			case '+':
				row.Kind, row.New = "addition", next
				next++
			}
		} else if strings.HasPrefix(line, "Binary files ") && strings.HasSuffix(line, " differ") {
			d.Message = "Binary file changed. No text diff is available."
			return d
		}
		d.Rows = append(d.Rows, row)
	}
	return d
}
