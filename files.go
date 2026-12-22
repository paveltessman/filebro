package main

import (
	"bytes"
	"fmt"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"gopkg.in/yaml.v3"
	"html/template"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

const maxFile = 32 << 20

var markdown = goldmark.New(goldmark.WithExtensions(extension.GFM))

type format struct {
	id, extensions string
	detect         func([]byte) bool
}

var formats = []format{
	{"markdown", ".md .markdown", nil},
	{"drawio", ".drawio", nil},
	{"dbml", ".dbml", nil},
	{"openapi", ".yaml .yml .json", func(data []byte) bool {
		var spec struct {
			Version string `yaml:"openapi"`
		}
		return yaml.Unmarshal(data, &spec) == nil && spec.Version != ""
	}},
}

func candidate(name string) *format {
	ext := strings.ToLower(path.Ext(name))
	for i, f := range formats {
		for _, suffix := range strings.Fields(f.extensions) {
			if ext == suffix {
				return &formats[i]
			}
		}
	}
	return nil
}
func assetFS() fs.FS { f, _ := fs.Sub(web, "web/assets"); return f }

type entry struct {
	Name, Path, Kind string
	Modified         time.Time
	Size             int64
	Dir              bool
}

func (a *app) entryKind(name string, info fs.FileInfo) string {
	if info.IsDir() {
		return "Directory"
	}
	if !info.Mode().IsRegular() {
		return "Binary file"
	}
	f, err := a.root.Open(name)
	if err != nil {
		return "Binary file"
	}
	defer f.Close()
	var sample [512]byte
	n, err := io.ReadFull(f, sample[:])
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return "Binary file"
	}
	data := sample[:n]
	for len(data) > 0 {
		if info.Size() > int64(n) && !utf8.FullRune(data) {
			break // The sample ends partway through a character.
		}
		r, size := utf8.DecodeRune(data)
		if r == 0 || (r == utf8.RuneError && size == 1) {
			return "Binary file"
		}
		data = data[size:]
	}
	return "Text file"
}

func (e entry) DisplaySize() string {
	size := e.Size
	if size < 1024 {
		return fmt.Sprintf("%d", size)
	}
	divisor := int64(1024)
	for _, unit := range []string{"K", "M", "G", "T", "P", "E"} {
		whole, remainder := size/divisor, size%divisor
		if whole < 10 {
			// Reduce 10/divisor before multiplying to keep EiB values in int64.
			half := divisor / 2
			tenths := whole*10 + (remainder*5+half-1)/half
			if tenths < 100 {
				return fmt.Sprintf("%d.%d%s", tenths/10, tenths%10, unit)
			}
		}
		if remainder != 0 {
			whole++
		}
		if whole < 1024 {
			return fmt.Sprintf("%d%s", whole, unit)
		}
		divisor *= 1024
	}
	panic("file size exceeds int64 range")
}

type page struct {
	RootName, Name, Path, Parent, Kind, Editor, Status string
	Staged, Unstaged                                   *fileDiff
	Source                                             string
	LineCount                                          int
	Preview                                            bool
	Changes                                            []gitChange
	Entries                                            []entry
	HTML                                               template.HTML
}

type breadcrumb struct {
	Name, Path string
}

func (p page) Ancestors() []breadcrumb {
	if p.Parent == "." {
		return nil
	}
	var crumbs []breadcrumb
	var prefix string
	for _, name := range strings.Split(p.Parent, "/") {
		prefix = path.Join(prefix, name)
		crumbs = append(crumbs, breadcrumb{Name: name, Path: prefix})
	}
	return crumbs
}

func (a *app) render(w http.ResponseWriter, p page) {
	p.RootName = filepath.Base(a.root.Name())
	if p.Path == "." && p.Kind == "directory" {
		p.Name = p.RootName
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := pages.Execute(w, p); err != nil {
		return
	}
}
func readLimited(r io.Reader) ([]byte, error) {
	data, e := io.ReadAll(io.LimitReader(r, maxFile+1))
	if len(data) > maxFile {
		return nil, fmt.Errorf("file exceeds 32 MiB viewer limit")
	}
	return data, e
}
func (a *app) file(w http.ResponseWriter, r *http.Request, name string, raw bool) {
	info, e := a.root.Stat(name)
	if e != nil {
		http.NotFound(w, r)
		return
	}
	p := page{Name: path.Base(name), Path: name, Parent: path.Dir(name), Editor: a.editor}
	if info.IsDir() && !raw {
		entries, e := fs.ReadDir(a.root.FS(), name)
		if e != nil {
			http.Error(w, "Cannot read directory", 403)
			return
		}
		p.Kind = "directory"
		for _, d := range entries {
			n := path.Join(name, d.Name())
			info, err := a.root.Stat(n)
			if err != nil {
				continue
			}
			dir := info.IsDir()
			p.Entries = append(p.Entries, entry{
				Name: d.Name(), Path: n, Kind: a.entryKind(n, info), Dir: dir,
				Modified: info.ModTime().UTC(), Size: info.Size(),
			})
		}
		sort.SliceStable(p.Entries, func(i, j int) bool { return p.Entries[i].Dir && !p.Entries[j].Dir })
		a.render(w, p)
		return
	}
	if !info.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	f, e := a.root.Open(name)
	if e != nil {
		http.Error(w, "Cannot open file", 403)
		return
	}
	defer f.Close()
	format := candidate(name)
	if raw || (format == nil && info.Size() > maxFile) {
		serveRaw(w, r, f, info)
		return
	}
	data, e := readLimited(f)
	if e != nil {
		http.Error(w, e.Error(), 413)
		return
	}
	hasPreview := format != nil && (format.detect == nil || format.detect(data))
	if !hasPreview || r.URL.Query().Get("view") == "source" {
		if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
			f.Seek(0, 0)
			serveRaw(w, r, f, info)
			return
		}
		p.Kind = "source"
		p.Preview = hasPreview
		p.Source = strings.ReplaceAll(strings.ReplaceAll(string(data), "\r\n", "\n"), "\r", "\n")
		p.LineCount = strings.Count(p.Source, "\n")
		if len(p.Source) > 0 && !strings.HasSuffix(p.Source, "\n") {
			p.LineCount++
		}
		a.render(w, p)
		return
	}
	p.Kind = format.id
	if p.Kind == "markdown" {
		var b bytes.Buffer
		if e := markdown.Convert(data, &b); e != nil {
			http.Error(w, "Markdown rendering failed", 500)
			return
		}
		p.HTML = template.HTML(b.String())
	}
	a.render(w, p)
}
func serveRaw(w http.ResponseWriter, r *http.Request, f *os.File, info fs.FileInfo) {
	// Workspace content is data, including HTML, SVG and scripts.
	w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'")
	typ := mime.TypeByExtension(strings.ToLower(path.Ext(info.Name())))
	switch strings.Split(typ, ";")[0] {
	case "image/png", "image/jpeg", "image/gif", "image/webp", "image/svg+xml", "application/json":
	default:
		typ = "text/plain; charset=utf-8"
	}
	w.Header().Set("Content-Type", typ)
	if editableDiagram(info.Name()) {
		b, e := readLimited(f)
		if e != nil {
			http.Error(w, e.Error(), 413)
			return
		}
		w.Header().Set("ETag", version(b))
		w.Write(b)
		return
	}
	http.ServeContent(w, r, info.Name(), info.ModTime(), f)
}
