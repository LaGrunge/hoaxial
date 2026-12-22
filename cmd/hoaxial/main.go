// Command hoaxial serves the game.
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/crypto/acme/autocert"

	"github.com/LaGrunge/hoaxial/internal/server"
	"github.com/LaGrunge/hoaxial/web"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "address to listen on")
	proxy := flag.Bool("trust-proxy", false, "take client addresses from X-Forwarded-For; only behind your own proxy")
	domain := flag.String("domain", "", "serve this domain on ports 80 and 443 with a Let's Encrypt certificate")
	certs := flag.String("certs", "certs", "folder for certificates")
	music := flag.String("music", "music", "folder with background music for the TV: theme.mp3 and tracks for the rounds; without it a built-in tune plays")
	voice := flag.String("voice", "voice", "folder with the announcer of the TV: ru/*.mp3 and so on, named as in voice/LINES.md; without it nobody speaks")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	s := server.New(server.Config{TrustProxy: *proxy, Music: *music, Voice: *voice}, web.Handler())
	swept := make(chan struct{})
	go func() { defer close(swept); s.Run(ctx) }()

	h := &http.Server{Addr: *addr, Handler: s, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 2 * time.Minute, MaxHeaderBytes: 16 << 10}
	go func() {
		<-ctx.Done()
		<-swept
		c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = h.Shutdown(c)
	}()
	if err := serve(h, *domain, *certs); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

// serve listens on plain HTTP, or on ports 80 and 443 with a free certificate if
// there is a domain. Port 80 only proves the ownership and redirects to HTTPS.
func serve(h *http.Server, domain, certs string) error {
	if domain == "" {
		log.Printf("listening on http://%s", h.Addr)
		return h.ListenAndServe()
	}
	m := &autocert.Manager{Prompt: autocert.AcceptTOS, HostPolicy: autocert.HostWhitelist(domain), Cache: autocert.DirCache(certs)}
	plain := &http.Server{Addr: ":80", Handler: m.HTTPHandler(nil), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: time.Minute}
	go func() { log.Fatal(plain.ListenAndServe()) }()
	h.Addr, h.TLSConfig = ":443", m.TLSConfig()
	log.Printf("listening on https://%s", domain)
	return h.ListenAndServeTLS("", "")
}
