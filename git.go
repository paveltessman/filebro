package main

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

func (a *app) git(w http.ResponseWriter, r *http.Request, name string) {
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	info, statErr := a.root.Lstat(name)
	if statErr != nil && !errors.Is(statErr, fs.ErrNotExist) {
		http.NotFound(w, r)
		return
	}
	dir := path.Dir(name)
	isDirectory := info != nil && info.IsDir()
	if info != nil && info.Mode()&fs.ModeSymlink != 0 {
		target, err := a.root.Stat(name)
		isDirectory = err == nil && target.IsDir()
	}
	if isDirectory {
		dir = name
	}
	// A tracked deletion can remove the file's parent directories as well.
	for {
		if _, err := a.root.Stat(dir); err == nil {
			break
		} else if dir == "." || !errors.Is(err, fs.ErrNotExist) {
			http.NotFound(w, r)
			return
		}
		dir = path.Dir(dir)
	}
	workingDir := filepath.Join(a.root.Name(), filepath.FromSlash(dir))
	run := func(args ...string) (string, error) {
		cmd := exec.CommandContext(ctx, "git", append([]string{"--no-optional-locks", "--literal-pathspecs", "-c", "core.fsmonitor=false", "-C", workingDir}, args...)...)
		out, e := cmd.Output()
		return string(out), e
	}
	if isDirectory {
		p := page{Name: "Git status", Path: name, Parent: name, Kind: "status"}
		top, err := run("rev-parse", "--show-toplevel")
		rootDir, rootErr := filepath.EvalSymlinks(a.root.Name())
		repoPath, relErr := filepath.Rel(rootDir, strings.TrimSuffix(top, "\n"))
		if err != nil || rootErr != nil || relErr != nil {
			p.Status = "Git unavailable or outside a working tree."
			a.render(w, p)
			return
		}
		// If serving only part of a repository, limit status to the served subtree.
		if !filepath.IsLocal(repoPath) {
			repoPath = "."
		}
		workingDir = filepath.Join(rootDir, repoPath)
		prefix, prefixErr := run("rev-parse", "--show-prefix")
		status, statusErr := run("status", "--porcelain=v1", "-z", "--no-renames", "--untracked-files=all", "--", ".")
		if prefixErr != nil || statusErr != nil {
			p.Status = "Git unavailable or outside a working tree."
		} else {
			prefix = strings.TrimSuffix(prefix, "\n")
			for record := range strings.SplitSeq(status, "\x00") {
				if len(record) < 4 {
					continue
				}
				file, ok := strings.CutPrefix(record[3:], prefix)
				if ok {
					staged := changeLabel(record[0])
					if record[0] == '?' {
						staged = "—"
					}
					p.Changes = append(p.Changes, gitChange{path.Join(filepath.ToSlash(repoPath), file), staged, changeLabel(record[1])})
				}
			}
			if len(p.Changes) == 0 {
				p.Status = "No changes reported."
			}
		}
		a.render(w, p)
		return
	}
	file := strings.TrimPrefix(name, dir+"/")
	p := page{Name: path.Base(name), Path: name, Parent: path.Dir(name), Kind: "git"}
	status, e := run("status", "--short", "--untracked-files=all", "--", file)
	if statErr != nil && (e != nil || status == "") {
		http.NotFound(w, r)
		return
	}
	if e != nil {
		p.Status = "Git unavailable or outside a working tree."
	} else {
		p.Status = strings.TrimRight(status, "\n")
		if p.Status == "" {
			p.Status = "No changes reported."
		}
		diff := func(extra ...string) *fileDiff {
			args := append([]string{"diff", "--no-ext-diff", "--no-textconv", "--no-color", "--no-relative", "--output-indicator-new=+", "--output-indicator-old=-", "--output-indicator-context= "}, extra...)
			out, e := run(append(args, "--", file)...)
			if e != nil {
				return &fileDiff{Message: "Unable to read diff."}
			}
			if out == "" {
				return &fileDiff{Message: "No changes."}
			}
			return parseDiff(out)
		}
		if strings.HasPrefix(status, "?? ") {
			p.Status = "Untracked file."
			if info != nil && info.Mode().IsRegular() {
				p.Unstaged = a.untrackedDiff(name)
			}
		} else {
			p.Staged = diff("--cached")
			p.Unstaged = diff()
		}
	}
	a.render(w, p)
}

type gitChange struct{ Path, Staged, Unstaged string }

func changeLabel(code byte) string {
	switch code {
	case ' ':
		return "—"
	case '?':
		return "Untracked"
	case 'M':
		return "Modified"
	case 'A':
		return "Added"
	case 'D':
		return "Deleted"
	case 'T':
		return "Type changed"
	case 'U':
		return "Unmerged"
	}
	return string(code)
}

func (a *app) untrackedDiff(name string) *fileDiff {
	f, err := a.root.Open(name)
	if err != nil {
		return &fileDiff{Message: "Unable to read file."}
	}
	defer f.Close()
	data, err := readLimited(f)
	if err != nil {
		return &fileDiff{Message: err.Error()}
	}
	content := string(data)
	if !utf8.Valid(data) || strings.ContainsRune(content, 0) {
		return &fileDiff{Message: "Binary file. No text diff is available."}
	}
	if content == "" {
		return &fileDiff{Message: "Empty file."}
	}
	d := &fileDiff{}
	for line := range strings.SplitSeq(strings.TrimSuffix(content, "\n"), "\n") {
		d.Rows = append(d.Rows, diffRow{Kind: "addition", New: len(d.Rows) + 1, Text: "+" + line})
	}
	return d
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
