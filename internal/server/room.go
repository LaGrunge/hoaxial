package server

import (
	"crypto/rand"
	"encoding/binary"
	"errors"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/LaGrunge/hoaxial/internal/game"
)

// Timings is how long the table waits. Cards have no clock: debaters prepare meanwhile.
type Timings struct {
	Move   time.Duration // for votes, clues and guesses
	Speech time.Duration // for the first speech of a debater
	Reply  time.Duration // for the second one
	// Grace passes between the zero on the clock and the neutral move, so that a
	// debater can still mark facts and a late vote is not lost on the way.
	Grace time.Duration
}

// DefaultTimings follow docs/rules.md.
var DefaultTimings = Timings{Move: 5 * time.Minute, Speech: 2 * time.Minute, Reply: time.Minute, Grace: 10 * time.Second}

// maxMinutes is the longest move a television may ask for.
const maxMinutes = 10

const maxName = 16

var (
	errFull    = errors.New("room_full")
	errStarted = errors.New("already_started")
	errName    = errors.New("bad_name")
	errTaken   = errors.New("name_taken")
	errAvatar  = errors.New("bad_avatar")
	errWorn    = errors.New("avatar_taken")
	errHost    = errors.New("host_only")
	errPlayers = errors.New("wrong_player_count")
	errMove    = errors.New("invalid")
	errPhase   = errors.New("not_now")

	avatarID = regexp.MustCompile(`^[a-z0-9-]{1,24}$`)
)

type member struct {
	token, name, avatar string
	online              int       // open connections
	left                time.Time // when the last one closed, or the time of joining
	facts               []int
	trick               bool
	warm                *game.Side // vote in the warm-up of the lobby
	gone                bool       // left after the finale, the seat goes with the next lobby
}

// warmShow is how long the lobby reads the result of a warm-up vote.
const warmShow = 8 * time.Second

// Room is one company: a lobby and the match it plays.
type Room struct {
	code  string
	owner string // address that created the room
	still bool   // no animations on any screen of the room
	t     Timings

	mu       sync.Mutex
	open     bool
	closed   bool
	members  []*member
	game     *game.Game
	seen     []string // cases this company has played, oldest first
	timer    *time.Timer
	turn     int // grows with every timer, so that a stale one does nothing
	deadline time.Time
	left     time.Duration // time left on a paused clock
	paused   bool
	warmTurn int  // which joke case the lobby votes on
	warmDone bool // everybody has voted, the result is on the screen
	watchers map[chan struct{}]bool
	lastUsed time.Time // by a player; a television alone does not keep a room
}

func newRoom(code string, open bool, t Timings) *Room {
	return &Room{code: code, open: open, t: t, watchers: map[chan struct{}]bool{}, lastUsed: time.Now()}
}

// Seat is a player as everybody sees them.
type Seat struct {
	Name   string `json:"name"`
	Avatar string `json:"avatar"`
	Online bool   `json:"online"`
}

// Warmup is a joke vote in the lobby. It gives no points and hides nothing.
type Warmup struct {
	Turn  int   `json:"turn"`  // number of the case, the screens know the texts
	Votes []int `json:"votes"` // by seat: 0 for, 1 against, -1 not yet
	Done  bool  `json:"done"`
}

// State is the full picture for one screen. Every change sends a new one, so a
// screen that lost its connection needs nothing but the latest state.
type State struct {
	Type     string           `json:"type"`
	Code     string           `json:"code"`
	Open     bool             `json:"open"`
	Seats    []Seat           `json:"seats"`
	Host     int              `json:"host"`
	You      *int             `json:"you,omitempty"`
	Table    *game.TableView  `json:"table,omitempty"`  // for a television
	Player   *game.PlayerView `json:"player,omitempty"` // for a phone
	Marked   []int            `json:"marked,omitempty"` // facts the speaker has marked so far
	Trick    bool             `json:"trickMarked,omitempty"`
	Warmup   *Warmup          `json:"warmup,omitempty"` // in the lobby only
	Paused   bool             `json:"paused"`
	Still    bool             `json:"still"`    // no animations on any screen
	Untimed  bool             `json:"untimed"`  // nobody is hurried now
	TimeLeft int64            `json:"timeLeft"` // milliseconds
}

// Move is a message from a phone. Type selects which fields matter.
type Move struct {
	Type   string         `json:"type"`
	Card   int            `json:"card"`
	Side   game.Side      `json:"side"`
	Facts  []int          `json:"facts"`
	Trick  bool           `json:"trick"`
	Ballot game.Ballot    `json:"ballot"`
	Clue   game.Clue      `json:"clue"`
	Roles  map[int]string `json:"roles"`
	Player int            `json:"player"`
	On     bool           `json:"on"`
	Avatar string         `json:"avatar"`
}

func cleanName(s string) (string, error) {
	s = strings.Join(strings.Fields(s), " ")
	if s == "" || utf8.RuneCountInString(s) > maxName || strings.ContainsFunc(s, func(r rune) bool { return !unicode.IsPrint(r) }) {
		return "", errName
	}
	return s, nil
}

// Join seats a new player and returns the secret token of the seat.
func (r *Room) Join(name, avatar string) (string, error) {
	name, err := cleanName(name)
	if err != nil {
		return "", err
	}
	if !avatarID.MatchString(avatar) {
		return "", errAvatar
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	switch {
	case r.closed || r.game != nil:
		return "", errStarted
	case len(r.members) == game.MaxPlayers:
		return "", errFull
	case slices.ContainsFunc(r.members, func(m *member) bool { return strings.EqualFold(m.name, name) }):
		return "", errTaken
	case r.worn(avatar):
		return "", errWorn
	}
	m := &member{token: rand.Text(), name: name, avatar: avatar, left: time.Now()}
	r.members = append(r.members, m)
	r.lastUsed = time.Now()
	r.changed()
	return m.token, nil
}

func (r *Room) worn(avatar string) bool {
	return slices.ContainsFunc(r.members, func(m *member) bool { return m.avatar == avatar })
}

func (r *Room) index(token string) int {
	return slices.IndexFunc(r.members, func(m *member) bool { return token != "" && m.token == token && !m.gone })
}

// host is the first player who is online.
func (r *Room) host() int {
	return max(0, slices.IndexFunc(r.members, func(m *member) bool { return m.online > 0 && !m.gone }))
}

// watch subscribes a screen. An empty token is a television; ok is false if the
// token is unknown, for example after the player was removed.
func (r *Room) watch(token string) (changes chan struct{}, stop func(), ok bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return nil, nil, false
	}
	var m *member
	if token != "" {
		i := r.index(token)
		if i < 0 {
			return nil, nil, false
		}
		m = r.members[i]
		m.online++
		r.lastUsed = time.Now()
	}
	ch := make(chan struct{}, 1)
	r.watchers[ch] = true
	r.changed()
	return ch, func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		delete(r.watchers, ch)
		if m != nil {
			m.online--
			m.left = time.Now()
			r.lastUsed = m.left
		}
		r.changed()
	}, true
}

// changed wakes every screen. A screen that is behind gets one wake-up, not a queue.
func (r *Room) changed() {
	r.settleWarmup()
	for ch := range r.watchers {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

// settleWarmup shows the result once everybody who is online has voted, and brings the
// next case a little later.
func (r *Room) settleWarmup() {
	if r.game != nil || r.closed || r.warmDone {
		return
	}
	votes := 0
	for _, m := range r.members {
		if m.warm != nil {
			votes++
		} else if m.online > 0 {
			return
		}
	}
	if votes < 2 {
		return
	}
	r.warmDone = true
	turn := r.warmTurn
	time.AfterFunc(warmShow, func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.warmTurn == turn {
			r.nextWarmup()
			r.changed()
		}
	})
}

func (r *Room) nextWarmup() {
	r.warmTurn++
	r.warmDone = false
	for _, m := range r.members {
		m.warm = nil
	}
}

func (r *Room) warmup() *Warmup {
	w := &Warmup{Turn: r.warmTurn, Votes: []int{}, Done: r.warmDone}
	for _, m := range r.members {
		v := -1
		if m.warm != nil {
			v = int(*m.warm)
		}
		w.Votes = append(w.Votes, v)
	}
	return w
}

// State returns what the owner of the token may see; ok is false if there is no such seat.
func (r *Room) State(token string) (s State, ok bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return s, false
	}
	s = State{Type: "state", Code: r.code, Open: r.open, Host: r.host(), Seats: []Seat{}, Paused: r.paused, Still: r.still}
	for _, m := range r.members {
		s.Seats = append(s.Seats, Seat{m.name, m.avatar, m.online > 0})
	}
	if r.game == nil {
		s.Warmup = r.warmup()
	}
	s.Untimed = r.untimed()
	if r.paused {
		s.TimeLeft = r.left.Milliseconds()
	} else if r.game != nil {
		s.TimeLeft = max(0, time.Until(r.deadline).Milliseconds())
	}
	if token == "" {
		if r.game != nil {
			v := r.game.Table()
			s.Table = &v
		}
		return s, true
	}
	i := r.index(token)
	if i < 0 {
		return s, false
	}
	s.You = &i
	if r.game != nil {
		v := r.game.Player(i)
		s.Player = &v
		s.Marked, s.Trick = slices.Clone(r.members[i].facts), r.members[i].trick
	}
	return s, true
}

// Do applies a move of the player with this token.
func (r *Room) Do(token string, m Move) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.index(token)
	if r.closed || p < 0 {
		return errMove
	}
	r.lastUsed = time.Now()
	err := r.apply(p, m)
	switch {
	case errors.Is(err, game.ErrPhase), errors.Is(err, game.ErrPlayer):
		return errPhase
	case errors.Is(err, game.ErrInvalid):
		return errMove
	case err != nil:
		return err
	}
	r.changed()
	return nil
}

func (r *Room) apply(p int, m Move) error {
	switch m.Type {
	case "start", "open", "kick", "pause", "skip", "again":
		if p != r.host() {
			return errHost
		}
		return r.manage(m)
	case "leave":
		if r.game == nil {
			r.members = slices.Delete(r.members, p, p+1)
			return nil
		}
		if r.game.Phase() != game.PhaseOver {
			return errPhase
		}
		r.members[p].gone = true // the finale still shows everybody
		return nil
	case "warmup":
		if r.game != nil || r.warmDone {
			return errPhase
		}
		if m.Side != game.Pro && m.Side != game.Con {
			return errMove
		}
		r.members[p].warm = &m.Side
		return nil
	case "avatar":
		if r.game != nil {
			return errPhase
		}
		if !avatarID.MatchString(m.Avatar) {
			return errAvatar
		}
		if r.worn(m.Avatar) {
			return errWorn
		}
		r.members[p].avatar = m.Avatar
		return nil
	}
	if r.game == nil || r.paused {
		return errPhase
	}
	before := r.moment()
	if err := r.play(p, m); err != nil {
		return err
	}
	if r.moment() != before {
		r.startClock()
	}
	return nil
}

func (r *Room) play(p int, m Move) error {
	g := r.game
	switch m.Type {
	case "ready":
		return g.Ready(p)
	case "play":
		return g.PlayCard(p, m.Card, m.Side)
	case "pass":
		return g.Pass(p)
	case "reveal":
		return g.Reveal(p)
	case "mark":
		if g.Phase() != game.PhaseSpeech || !slices.Contains(g.Pending(), p) {
			return errPhase
		}
		if len(m.Facts) > len(g.Table().Cards) {
			return errMove
		}
		r.members[p].facts, r.members[p].trick = m.Facts, m.Trick
		return nil
	case "end":
		return g.EndSpeech(p, m.Facts, m.Trick)
	case "vote":
		return g.Vote(p, m.Ballot)
	case "clue":
		return g.UseClue(p, m.Clue)
	case "guess":
		return g.Guess(p, m.Roles)
	}
	return errMove
}

func (r *Room) manage(m Move) error {
	playing := r.game != nil && r.game.Phase() != game.PhaseOver
	switch m.Type {
	case "open":
		r.open = m.On
	case "start":
		if r.game != nil {
			return errPhase
		}
		if len(r.members) < game.MinPlayers {
			return errPlayers
		}
		var names []string
		for _, p := range r.members {
			names = append(names, p.name)
		}
		g, err := game.New(names, seed(), r.seen...)
		if err != nil {
			return err
		}
		r.game = g
		r.seen = append(r.seen, g.Cases()...)
		r.startClock()
	case "kick":
		if r.game != nil {
			return errPhase
		}
		if m.Player < 0 || m.Player >= len(r.members) || m.Player == r.host() {
			return errMove
		}
		r.members = slices.Delete(r.members, m.Player, m.Player+1)
	case "pause":
		if !playing || m.On == r.paused {
			return errPhase
		}
		r.paused = m.On
		if m.On {
			r.left = max(0, time.Until(r.deadline))
			r.stopClock()
		} else if !r.untimed() {
			r.runClock(r.left)
		}
	case "skip":
		if !playing || r.paused {
			return errPhase
		}
		r.timeout()
	case "again":
		if r.game == nil || playing {
			return errPhase
		}
		r.stopClock()
		r.game = nil
		r.members = slices.DeleteFunc(r.members, func(m *member) bool { return m.gone })
		r.nextWarmup()
	}
	return nil
}

func seed() uint64 {
	var b [8]byte
	_, _ = rand.Read(b[:]) // never fails since Go 1.24
	return binary.LittleEndian.Uint64(b[:])
}

type moment struct {
	phase       game.Phase
	round, step int
}

func (r *Room) moment() moment {
	t := r.game.Table()
	return moment{t.Phase, t.Round, t.Step}
}

func (r *Room) stopClock() {
	r.turn++
	if r.timer != nil {
		r.timer.Stop()
	}
}

// startClock starts the time of a new phase or speech.
func (r *Room) startClock() {
	for _, m := range r.members {
		m.facts, m.trick = nil, false
	}
	if r.untimed() {
		r.stopClock()
		r.deadline = time.Time{}
		return
	}
	d := r.t.Move
	if t := r.game.Table(); t.Phase == game.PhaseSpeech {
		d = r.t.Speech
		if t.Step >= 2 {
			d = r.t.Reply
		}
	}
	r.runClock(d)
}

// untimed reports whether the table waits as long as it takes. The host can still skip.
func (r *Room) untimed() bool {
	if r.game == nil {
		return true
	}
	switch r.game.Phase() {
	case game.PhaseCase, game.PhaseCards, game.PhaseOver:
		return true
	}
	return false
}

func (r *Room) runClock(d time.Duration) {
	r.stopClock()
	r.deadline = time.Now().Add(d)
	turn := r.turn
	r.timer = time.AfterFunc(d+r.t.Grace, func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		if turn == r.turn && !r.closed {
			r.timeout()
			r.changed()
		}
	})
}

// timeout moves the table on. A speaker keeps what they have marked.
func (r *Room) timeout() {
	if r.game.Phase() == game.PhaseSpeech {
		p := r.game.Pending()[0]
		if r.game.EndSpeech(p, r.members[p].facts, r.members[p].trick) == nil {
			r.startClock()
			return
		}
	}
	r.game.Timeout()
	r.startClock()
}

// idle reports whether nobody has used the room for the given time.
func (r *Room) idle(empty, silent time.Duration) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	quiet := time.Since(r.lastUsed)
	online := slices.ContainsFunc(r.members, func(m *member) bool { return m.online > 0 })
	return !online && quiet > empty || quiet > silent
}

// freeSeats removes players who left the lobby or never opened it.
func (r *Room) freeSeats(unused time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.game != nil {
		return
	}
	before := len(r.members)
	r.members = slices.DeleteFunc(r.members, func(m *member) bool { return m.online == 0 && time.Since(m.left) > unused })
	if len(r.members) != before {
		r.changed()
	}
}

func (r *Room) close() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.stopClock()
	r.closed = true
	r.changed()
}

// Listing is an open room on the join screen.
type Listing struct {
	Code    string `json:"code"`
	Host    string `json:"host"`
	Players int    `json:"players"`
	Max     int    `json:"max"`
}

// listing returns the room if strangers may join it now.
func (r *Room) listing() (Listing, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.open || r.closed || r.game != nil || len(r.members) == 0 || len(r.members) == game.MaxPlayers || len(r.watchers) == 0 {
		return Listing{}, false
	}
	return Listing{r.code, r.members[r.host()].name, len(r.members), game.MaxPlayers}, true
}

func (r *Room) info() RoomInfo {
	r.mu.Lock()
	defer r.mu.Unlock()
	info := RoomInfo{r.code, r.game != nil, len(r.members) == game.MaxPlayers, []string{}}
	for _, m := range r.members {
		info.Avatars = append(info.Avatars, m.avatar)
	}
	return info
}
