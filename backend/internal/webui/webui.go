//go:build ui

package webui

import (
	"embed"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strconv"
	"strings"

	"backend/lib"
)

//go:embed dist
var Dist embed.FS

type uiHandler struct {
	api   http.Handler
	fsys  fs.FS
	index []byte
}

func NewUIHandler(api http.Handler, fsys fs.FS) http.Handler {
	b, err := fs.ReadFile(fsys, "dist/index.html")
	if err != nil {
		return &uiHandler{api: api, fsys: fsys}
	}
	return &uiHandler{api: api, fsys: fsys, index: b}
}

func (h *uiHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if lib.IsAPIPath(r.URL.Path) {
		h.api.ServeHTTP(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}
	if h.index == nil {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = io.WriteString(w, "webui: dist/index.html missing in embedded ui")
		return
	}
	h.serveStaticOrIndex(w, r)
}

func (h *uiHandler) serveStaticOrIndex(w http.ResponseWriter, r *http.Request) {
	fp := path.Clean(r.URL.Path)
	if fp == "/" || fp == "." {
		h.serveIndex(w, r)
		return
	}
	fp = strings.TrimPrefix(fp, "/")
	if strings.Contains(fp, "..") || strings.Contains(fp, "\\") {
		h.serveIndex(w, r)
		return
	}
	ff, err := h.fsys.Open("dist/" + fp)
	if err != nil {
		h.serveIndex(w, r)
		return
	}
	defer ff.Close()
	fi, err := ff.Stat()
	if err != nil || fi.IsDir() {
		h.serveIndex(w, r)
		return
	}
	h.serveFile(w, r, ff, fi, fp)
}

func (h *uiHandler) serveFile(w http.ResponseWriter, r *http.Request, f fs.File, fi fs.FileInfo, fp string) {
	w.Header().Set("Content-Type", mimeType(path.Ext(fp)))
	if strings.HasPrefix(fp, "assets/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		w.Header().Set("Vary", "Accept-Encoding")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}
	w.Header().Set("Content-Length", strconv.FormatInt(fi.Size(), 10))
	if r.Method == http.MethodHead {
		w.WriteHeader(http.StatusOK)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, f)
}

func (h *uiHandler) serveIndex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Content-Length", strconv.Itoa(len(h.index)))
	if r.Method == http.MethodHead {
		w.WriteHeader(http.StatusOK)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(h.index)
}

func mimeType(ext string) string {
	switch ext {
	case ".html":
		return "text/html; charset=utf-8"
	case ".js":
		return "text/javascript; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".json":
		return "application/json; charset=utf-8"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".webp":
		return "image/webp"
	case ".ico":
		return "image/x-icon"
	case ".avif":
		return "image/avif"
	default:
		return "application/octet-stream"
	}
}
