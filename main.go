package main

import (
	"embed"
	"flag"
	"fmt"
	"html/template"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

//go:embed web
var web embed.FS
var pages = template.Must(template.New("page.html").Funcs(template.FuncMap{"link": link, "lineNumber": func(index int) int { return index + 1 }}).ParseFS(web, "web/page.html"))

func link(prefix, name string) string {
	return (&url.URL{Path: path.Join("/", prefix, name)}).EscapedPath()
}

type app struct {
	root   *os.Root
	editor string
	host   string
	saveMu sync.Mutex
}

func main() {
	port := flag.Int("port", 7331, "loopback TCP port (0 selects an available port)")
	editor := flag.String("drawio", os.Getenv("FILEBRO_DRAWIO_URL"), "self-hosted draw.io editor URL")
	flag.Usage = func() { fmt.Fprintln(os.Stderr, "Usage: filebro [flags] [directory]"); flag.PrintDefaults() }
	flag.Parse()
	if flag.NArg() > 1 {
		flag.Usage()
		os.Exit(2)
	}
	if *editor != "" {
		u, e := url.Parse(*editor)
		if e != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
			log.Fatal("invalid draw.io URL")
		}
	}
	dir := flag.Arg(0)
	if dir == "" {
		dir = "."
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		log.Fatal(err)
	}
	root, err := os.OpenRoot(abs)
	if err != nil {
		log.Fatal(err)
	}
	defer root.Close()
	ln, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		log.Fatal(err)
	}
	a := &app{root: root, editor: *editor, host: ln.Addr().String()}
	fmt.Printf("Serving %s at http://%s/\n", abs, a.host)
	server := http.Server{Handler: a, ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.Serve(ln))
}

func (a *app) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Host != a.host {
		http.Error(w, "Invalid host", 403)
		return
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-src http: https:; object-src 'none'; frame-ancestors 'none'; base-uri 'none'")
	requested := strings.TrimPrefix(r.URL.Path, "/")
	route, name, _ := strings.Cut(requested, "/")
	switch route {
	case "assets", "raw":
	default:
		name = requested
	}
	if name == "" {
		name = "."
	}
	if !filepath.IsLocal(name) || path.Clean(name) != name {
		http.Error(w, "Invalid path", 400)
		return
	}
	if r.Method == "PUT" && route == "raw" {
		a.save(w, r, name)
		return
	}
	if r.Method != "GET" && r.Method != "HEAD" {
		http.Error(w, "Unsupported method", 405)
		return
	}
	switch route {
	case "assets":
		if name == "drawdb/editor.html" {
			w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self' data:; object-src 'none'; frame-ancestors 'self'; base-uri 'none'")
		}
		http.StripPrefix("/assets/", http.FileServerFS(assetFS())).ServeHTTP(w, r)
	case "raw":
		a.file(w, r, name, true)
	default:
		if r.URL.Query().Get("view") == "git" {
			a.git(w, r, name)
			return
		}
		a.file(w, r, name, false)
	}
}
