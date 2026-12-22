// Package server runs rooms over HTTP and WebSocket. A room is created by a
// television; phones join by code and get a secret token that keeps their seat.
package server

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"golang.org/x/time/rate"

	"github.com/LaGrunge/hoaxial/internal/game"
)

const (
	maxRooms     = 500
	maxScreens   = 40 // connections per address: a whole company shares one
	maxMessage   = 8 << 10
	maxOwnRooms  = 20 // live rooms created from one address
	roomEmpty    = 30 * time.Minute
	seatUnused   = 10 * time.Minute
	roomSilent   = 3 * time.Hour
	pingInterval = 20 * time.Second
	writeTimeout = 10 * time.Second
)

// Config changes how the server runs; the zero value is ready to use.
type Config struct {
	Timings    Timings
	TrustProxy bool   // take the client address from the last X-Forwarded-For entry
	Music      string // folder with background music, may be missing
	Voice      string // folder with a folder of announcer lines for each language, may be missing
}

// Server is an http.Handler with all the rooms.
type Server struct {
	cfg   Config
	mux   *http.ServeMux
	limit limiter

	mu    sync.Mutex
	rooms map[string]*Room
}

// New returns a server. Static files are served from ui, which may be nil.
func New(cfg Config, ui http.Handler) *Server {
	if cfg.Timings == (Timings{}) {
		cfg.Timings = DefaultTimings
	}
	s := &Server{cfg: cfg, mux: http.NewServeMux(), rooms: map[string]*Room{}, limit: limiter{seen: map[string]*client{}}}
	s.mux.HandleFunc("POST /api/rooms", s.create)
	s.mux.HandleFunc("GET /api/rooms", s.list)
	s.mux.HandleFunc("GET /api/rooms/{code}", s.look)
	s.mux.HandleFunc("GET /api/cards", s.cards)
	s.mux.HandleFunc("POST /api/rooms/{code}/join", s.join)
	s.mux.HandleFunc("GET /api/rooms/{code}/ws", s.socket)
	s.mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprintln(w, "ok") })
	s.mux.HandleFunc("GET /api/music", s.tracks)
	s.mux.HandleFunc("GET /music/{name}", s.track)
	s.mux.HandleFunc("GET /api/voice/{lang}", s.lines)
	s.mux.HandleFunc("GET /voice/{lang}/{name}", s.line)
	if ui != nil {
		s.mux.Handle("GET /", ui)
	}
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "same-origin")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'none'")
	r.Body = http.MaxBytesReader(w, r.Body, maxMessage)
	s.mux.ServeHTTP(w, r)
}

// addressKey groups addresses that one person gets for free: an IPv6 host owns a whole /64.
func addressKey(host string) string {
	a, err := netip.ParseAddr(host)
	if err != nil {
		return "unknown"
	}
	a = a.Unmap().WithZone("")
	if a.Is6() {
		return netip.PrefixFrom(a, 64).Masked().String()
	}
	return a.String()
}

// Run removes abandoned rooms until the context ends, then closes the rest.
func (s *Server) Run(ctx context.Context) {
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			s.sweep(func(*Room) bool { return true })
			return
		case <-tick.C:
			s.sweep(func(r *Room) bool { return r.idle(roomEmpty, roomSilent) })
			for _, r := range s.all() {
				r.freeSeats(seatUnused)
			}
			s.limit.sweep()
		}
	}
}

func (s *Server) sweep(old func(*Room) bool) {
	for _, r := range s.all() {
		if old(r) {
			s.mu.Lock()
			delete(s.rooms, r.code)
			s.mu.Unlock()
			r.close()
		}
	}
}

func (s *Server) all() []*Room {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]*Room, 0, len(s.rooms))
	for _, r := range s.rooms {
		out = append(out, r)
	}
	return out
}

func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, status int, code string) {
	reply(w, status, map[string]string{"error": code})
}

func (s *Server) address(r *http.Request) string {
	if s.cfg.TrustProxy {
		if f := r.Header.Values("X-Forwarded-For"); len(f) > 0 {
			hops := strings.Split(f[len(f)-1], ",")
			return addressKey(strings.TrimSpace(hops[len(hops)-1]))
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return addressKey(r.RemoteAddr)
	}
	return addressKey(host)
}

// NewRoom is what a television sends to open a room.
type NewRoom struct {
	Seen    []string `json:"seen"`    // cases already played at this television, oldest first
	Minutes int      `json:"minutes"` // for votes, clues and guesses, 0 means the default
	Still   bool     `json:"still"`   // switch all animations off
}

func (s *Server) create(w http.ResponseWriter, r *http.Request) {
	owner := s.address(r)
	if !s.limit.get(owner).create.Allow() {
		fail(w, http.StatusTooManyRequests, "too_many_requests")
		return
	}
	var in NewRoom
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil && !errors.Is(err, io.EOF) {
		fail(w, http.StatusBadRequest, errMove.Error())
		return
	}
	timings := s.cfg.Timings
	if in.Minutes < 0 || in.Minutes > maxMinutes {
		fail(w, http.StatusBadRequest, errMove.Error())
		return
	}
	if in.Minutes > 0 {
		timings.Move = time.Duration(in.Minutes) * time.Minute
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	own := 0
	for _, room := range s.rooms {
		if room.owner == owner {
			own++
		}
	}
	if own >= maxOwnRooms {
		fail(w, http.StatusTooManyRequests, "too_many_requests")
		return
	}
	if len(s.rooms) >= maxRooms {
		fail(w, http.StatusServiceUnavailable, "server_full")
		return
	}
	code := newCode()
	for s.rooms[code] != nil {
		code = newCode()
	}
	room := newRoom(code, false, timings)
	room.owner = owner
	room.still = in.Still
	room.seen = game.Known(in.Seen)
	s.rooms[code] = room
	reply(w, http.StatusCreated, map[string]string{"code": code})
}

// newCode returns six digits: they are typed the same way on any keyboard.
func newCode() string {
	n, _ := rand.Int(rand.Reader, big.NewInt(1_000_000)) // never fails since Go 1.24
	return fmt.Sprintf("%06d", n)
}

func (s *Server) list(w http.ResponseWriter, _ *http.Request) {
	out := []Listing{}
	for _, r := range s.all() {
		if l, ok := r.listing(); ok {
			out = append(out, l)
		}
	}
	slices.SortFunc(out, func(a, b Listing) int { return strings.Compare(a.Code, b.Code) })
	reply(w, http.StatusOK, out)
}

// find looks a room up; wrong codes from one address are limited to stop guessing.
func (s *Server) find(w http.ResponseWriter, r *http.Request) *Room {
	miss := s.limit.get(s.address(r)).miss
	// One lock for the lookup and the budget: parallel guesses must not outrun it.
	s.mu.Lock()
	room := s.rooms[r.PathValue("code")]
	allowed := miss.Tokens() >= 1
	if room == nil {
		allowed = miss.Allow()
	}
	s.mu.Unlock()
	if !allowed {
		fail(w, http.StatusTooManyRequests, "too_many_requests")
		return nil
	}
	if room == nil {
		fail(w, http.StatusNotFound, "no_such_room")
	}
	return room
}

// RoomInfo tells a phone whether it can join.
type RoomInfo struct {
	Code    string   `json:"code"`
	Started bool     `json:"started"`
	Full    bool     `json:"full"`
	Avatars []string `json:"avatars"` // already taken
}

func (s *Server) look(w http.ResponseWriter, r *http.Request) {
	if room := s.find(w, r); room != nil {
		reply(w, http.StatusOK, room.info())
	}
}

// CardInfo is what the box says openly: every role and every fallacy.
type CardInfo struct {
	Roles  []game.Role           `json:"roles"`
	Tricks map[string]game.Trick `json:"tricks" tstype:"{ [key: string]: game.Trick }"`
}

func (s *Server) cards(w http.ResponseWriter, _ *http.Request) {
	reply(w, http.StatusOK, CardInfo{game.Roles(), game.Tricks()})
}

func (s *Server) join(w http.ResponseWriter, r *http.Request) {
	room := s.find(w, r)
	if room == nil {
		return
	}
	if !s.limit.get(s.address(r)).join.Allow() {
		fail(w, http.StatusTooManyRequests, "too_many_requests")
		return
	}
	var in struct{ Name, Avatar string }
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		fail(w, http.StatusBadRequest, errMove.Error())
		return
	}
	token, err := room.Join(in.Name, in.Avatar)
	if err != nil {
		fail(w, http.StatusConflict, err.Error())
		return
	}
	reply(w, http.StatusCreated, map[string]string{"token": token})
}

// socket serves one screen. The first message is {"token": "..."}; a television
// sends an empty token. The token is not in the URL, so it never gets into logs.
func (s *Server) socket(w http.ResponseWriter, r *http.Request) {
	room := s.find(w, r)
	if room == nil {
		return
	}
	who := s.limit.get(s.address(r))
	if who.screens.Add(1) > maxScreens {
		who.screens.Add(-1)
		fail(w, http.StatusTooManyRequests, "too_many_requests")
		return
	}
	defer who.screens.Add(-1)
	conn, err := websocket.Accept(w, r, nil) // refuses other origins
	if err != nil {
		return
	}
	defer func() { _ = conn.CloseNow() }()
	conn.SetReadLimit(maxMessage)
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	var hello struct{ Token string }
	first, stopHello := context.WithTimeout(ctx, writeTimeout)
	err = wsjson.Read(first, conn, &hello)
	stopHello()
	if err != nil {
		return
	}
	changes, stop, ok := room.watch(hello.Token)
	if !ok {
		_ = conn.Close(websocket.StatusPolicyViolation, "no_such_seat")
		return
	}
	defer stop()
	go func() {
		defer cancel()
		s.push(ctx, conn, room, hello.Token, changes)
	}()

	moves := rate.NewLimiter(10, 30)
	for {
		var m Move
		if err := wsjson.Read(ctx, conn, &m); err != nil {
			return
		}
		if err := moves.Wait(ctx); err != nil {
			return
		}
		if hello.Token == "" {
			continue // a television only watches
		}
		if err := room.Do(hello.Token, m); err != nil {
			if s.write(ctx, conn, map[string]string{"type": "error", "error": err.Error(), "move": m.Type}) != nil {
				return
			}
		}
	}
}

// push sends the state after every change and pings to notice dead phones.
func (s *Server) push(ctx context.Context, conn *websocket.Conn, room *Room, token string, changes <-chan struct{}) {
	ping := time.NewTicker(pingInterval)
	defer ping.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-changes:
			state, ok := room.State(token)
			if !ok {
				_ = conn.Close(websocket.StatusPolicyViolation, "no_such_seat")
				return
			}
			if s.write(ctx, conn, state) != nil {
				return
			}
		case <-ping.C:
			c, stop := context.WithTimeout(ctx, writeTimeout)
			err := conn.Ping(c)
			stop()
			if err != nil {
				return
			}
		}
	}
}

func (s *Server) write(ctx context.Context, conn *websocket.Conn, v any) error {
	ctx, stop := context.WithTimeout(ctx, writeTimeout)
	defer stop()
	return wsjson.Write(ctx, conn, v)
}
