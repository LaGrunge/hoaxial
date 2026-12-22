package server

import (
	"net/http"
	"os"
	"path/filepath"
	"regexp"
)

var (
	soundName = regexp.MustCompile(`^[a-z0-9-]+\.mp3$`)
	voiceLang = regexp.MustCompile(`^[a-z]{2}$`)
)

// Sounds live in folders next to the server, not in the program: the tracks are licensed
// and the voices belong to people. A folder may be missing: the game has a tune of its own
// and does without the announcer.

func (s *Server) tracks(w http.ResponseWriter, _ *http.Request) { listSounds(w, s.cfg.Music) }

func (s *Server) track(w http.ResponseWriter, r *http.Request) {
	serveSound(w, r, s.cfg.Music)
}

func (s *Server) lines(w http.ResponseWriter, r *http.Request) { listSounds(w, s.voice(r)) }

func (s *Server) line(w http.ResponseWriter, r *http.Request) { serveSound(w, r, s.voice(r)) }

// voice is the folder with the announcer in the language of the request.
func (s *Server) voice(r *http.Request) string {
	if lang := r.PathValue("lang"); s.cfg.Voice != "" && voiceLang.MatchString(lang) {
		return filepath.Join(s.cfg.Voice, lang)
	}
	return ""
}

func listSounds(w http.ResponseWriter, dir string) {
	names := []string{}
	if dir != "" {
		files, _ := os.ReadDir(dir) // sorted by name
		for _, f := range files {
			if f.Type().IsRegular() && soundName.MatchString(f.Name()) {
				names = append(names, f.Name())
			}
		}
	}
	reply(w, http.StatusOK, names)
}

func serveSound(w http.ResponseWriter, r *http.Request, dir string) {
	name := r.PathValue("name")
	if dir == "" || !soundName.MatchString(name) {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Header().Set("Content-Type", "audio/mpeg")
	http.ServeFile(w, r, filepath.Join(dir, name))
}
