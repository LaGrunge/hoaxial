package server

import (
	"net/http"
	"os"
	"path/filepath"
	"regexp"
)

var trackName = regexp.MustCompile(`^[a-z0-9-]+\.mp3$`)

// tracks lists the background music. The folder may be missing: the game has a tune of its own.
func (s *Server) tracks(w http.ResponseWriter, _ *http.Request) {
	names := []string{}
	files, _ := os.ReadDir(s.cfg.Music) // sorted by name
	for _, f := range files {
		if f.Type().IsRegular() && trackName.MatchString(f.Name()) {
			names = append(names, f.Name())
		}
	}
	reply(w, http.StatusOK, names)
}

func (s *Server) track(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if s.cfg.Music == "" || !trackName.MatchString(name) {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Header().Set("Content-Type", "audio/mpeg")
	http.ServeFile(w, r, filepath.Join(s.cfg.Music, name))
}
