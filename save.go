package main

import (
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"strings"
)

func version(b []byte) string { return fmt.Sprintf("\"%x\"", sha256.Sum256(b)) }
func editableDiagram(name string) bool {
	switch strings.ToLower(path.Ext(name)) {
	case ".drawio", ".dbml":
		return true
	}
	return false
}

func (a *app) save(w http.ResponseWriter, r *http.Request, name string) {
	if r.Header.Get("Origin") != "http://"+a.host || !editableDiagram(name) {
		http.Error(w, "Save forbidden", 403)
		return
	}
	data, e := io.ReadAll(http.MaxBytesReader(w, r.Body, maxFile))
	if e != nil {
		http.Error(w, "Cannot read diagram (32 MiB limit)", 413)
		return
	}
	a.saveMu.Lock()
	defer a.saveMu.Unlock()
	info, e := a.root.Lstat(name)
	if e != nil || !info.Mode().IsRegular() {
		http.Error(w, "Save requires a regular diagram file", 409)
		return
	}
	source, e := a.root.OpenFile(name, os.O_RDWR, 0)
	if e != nil {
		http.Error(w, "File is not writable", 403)
		return
	}
	current, e := readLimited(source)
	source.Close()
	if e != nil || version(current) != r.Header.Get("If-Match") {
		http.Error(w, "File changed on disk. Save a copy from the editor before reloading.", 412)
		return
	}
	tmp := path.Join(path.Dir(name), ".filebro-"+rand.Text())
	f, e := a.root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		http.Error(w, "Cannot create temporary file", 500)
		return
	}
	defer a.root.Remove(tmp)
	if _, e = f.Write(data); e == nil {
		e = f.Chmod(info.Mode().Perm())
	}
	if e == nil {
		e = f.Sync()
	}
	closeErr := f.Close()
	if e != nil || closeErr != nil || a.root.Rename(tmp, name) != nil {
		http.Error(w, "Cannot replace file", 500)
		return
	}
	w.Header().Set("ETag", version(data))
	w.WriteHeader(204)
}
