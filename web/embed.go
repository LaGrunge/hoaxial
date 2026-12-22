// Package web embeds the built screens. Run "npm run build" here before "go build".
package web

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

//go:generate go run github.com/gzuidhof/tygo@v0.2.21 generate

//go:embed all:dist
var files embed.FS

// Handler serves the screens. Unknown paths get index.html: the page routes itself.
func Handler() http.Handler {
	dist, err := fs.Sub(files, "dist")
	if err != nil {
		panic(err)
	}
	static := http.FileServerFS(dist)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			static.ServeHTTP(w, r)
			return
		}
		page, err := fs.ReadFile(dist, "index.html")
		if err != nil {
			http.Error(w, "The screens are not built: run npm run build in web/", http.StatusNotFound)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(page)
	})
}
