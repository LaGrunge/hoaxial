package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"github.com/LaGrunge/hoaxial/internal/game"
)

func start(t *testing.T, cfg Config) (*Server, string) {
	t.Helper()
	s := New(cfg, nil)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); s.Run(ctx) }()
	h := httptest.NewServer(s)
	t.Cleanup(func() { cancel(); <-done; h.Close() })
	return s, h.URL
}

func post(t *testing.T, url string, in any) (int, map[string]string) {
	t.Helper()
	body, _ := json.Marshal(in)
	res, err := http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	out := map[string]string{}
	_ = json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

func newCompany(t *testing.T, url string, players int) (code string, tokens []string) {
	t.Helper()
	_, out := post(t, url+"/api/rooms", nil)
	code = out["code"]
	for i := range players {
		status, out := post(t, url+"/api/rooms/"+code+"/join", map[string]string{"name": fmt.Sprint("Игрок ", i), "avatar": fmt.Sprint("a", i)})
		if status != http.StatusCreated {
			t.Fatalf("join: %d %v", status, out)
		}
		tokens = append(tokens, out["token"])
	}
	return code, tokens
}

type screen struct {
	t    *testing.T
	conn *websocket.Conn
}

type message struct {
	State
	Error string `json:"error"`
	raw   string
}

func dial(t *testing.T, url, code, token string) *screen {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, strings.Replace(url, "http", "ws", 1)+"/api/rooms/"+code+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	conn.SetReadLimit(1 << 20)
	t.Cleanup(func() { _ = conn.CloseNow() })
	s := &screen{t, conn}
	s.send(map[string]string{"token": token})
	return s
}

func (s *screen) send(v any) {
	s.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := wsjson.Write(ctx, s.conn, v); err != nil {
		s.t.Fatal(err)
	}
}

func (s *screen) read() (message, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, raw, err := s.conn.Read(ctx)
	m := message{raw: string(raw)}
	if err == nil {
		err = json.Unmarshal(raw, &m)
	}
	return m, err
}

// until reads messages up to the one that fits.
func (s *screen) until(what string, fits func(message) bool) message {
	s.t.Helper()
	for {
		m, err := s.read()
		if err != nil {
			s.t.Fatalf("waiting for %s: %v", what, err)
		}
		if fits(m) {
			return m
		}
	}
}

func inPhase(p game.Phase) func(message) bool {
	return func(m message) bool {
		return m.Table != nil && m.Table.Phase == p || m.Player != nil && m.Player.Table.Phase == p
	}
}

func TestWholeMatchOverTheNetwork(t *testing.T) {
	_, url := start(t, Config{})
	code, tokens := newCompany(t, url, 6)
	tv := dial(t, url, code, "")
	var phones []*screen
	for _, token := range tokens {
		phones = append(phones, dial(t, url, code, token))
	}
	tv.until("everybody online", func(m message) bool {
		for _, s := range m.Seats {
			if !s.Online {
				return false
			}
		}
		return len(m.Seats) == 6
	})
	phones[0].send(Move{Type: "start"})

	finals := make(chan error, len(phones))
	for i, phone := range phones {
		go func() { finals <- playPhone(phone, i) }()
	}
	last := tv.until("the finale", func(m message) bool {
		if m.You != nil || m.Player != nil || m.Trick || m.Marked != nil {
			t.Errorf("the television got private data: %s", m.raw)
		}
		for _, token := range tokens {
			if strings.Contains(m.raw, token) {
				t.Error("the television got a token")
			}
		}
		return inPhase(game.PhaseOver)(m)
	})
	for range phones {
		if err := <-finals; err != nil {
			t.Fatal(err)
		}
	}
	if last.Table.Final == nil || len(last.Table.Final.Winners) == 0 {
		t.Fatal("no winner")
	}
	phones[0].send(Move{Type: "again"})
	tv.until("the lobby", func(m message) bool { return m.Table == nil && len(m.Seats) == 6 })
}

// playPhone makes one simple move each time the table waits for this player.
func playPhone(s *screen, you int) error {
	acted := ""
	for {
		m, err := s.read()
		if err != nil {
			return err
		}
		if m.Error != "" {
			return fmt.Errorf("player %d: %s", you, m.raw)
		}
		if m.Player == nil {
			continue
		}
		table := m.Player.Table
		if table.Phase == game.PhaseOver {
			return nil
		}
		now := fmt.Sprint(table.Phase, table.Round, table.Step)
		waiting := false
		for _, p := range table.Pending {
			waiting = waiting || p == you
		}
		if !waiting || now == acted {
			continue
		}
		acted = now
		move := map[game.Phase]Move{
			game.PhaseCase:   {Type: "ready"},
			game.PhaseCards:  {Type: "play"}, // the first card is a fact at the start
			game.PhaseSpeech: {Type: "end"},
			game.PhaseVote:   {Type: "vote", Ballot: game.Ballot{Verdict: 2, Speech: 1}},
			game.PhaseClues:  {Type: "clue"},
			game.PhaseGuess:  {Type: "guess", Roles: map[int]string{(you + 1) % 6: "Хиппи"}},
		}[table.Phase]
		if table.Phase == game.PhaseCards && m.Player.Hand[0].Kind != game.Fact {
			move = Move{Type: "pass"}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err = wsjson.Write(ctx, s.conn, move)
		cancel()
		if err != nil {
			return err
		}
	}
}

func TestReconnectKeepsTheSeat(t *testing.T) {
	_, url := start(t, Config{})
	code, tokens := newCompany(t, url, 3)
	tv := dial(t, url, code, "")
	host := dial(t, url, code, tokens[0])
	phone := dial(t, url, code, tokens[1])
	host.send(Move{Type: "start"})
	before := phone.until("the hand", inPhase(game.PhaseCase))
	_ = phone.conn.CloseNow()
	tv.until("the player to go offline", func(m message) bool { return m.Table != nil && !m.Seats[1].Online })
	after := dial(t, url, code, tokens[1]).until("the hand again", inPhase(game.PhaseCase))
	if *after.You != 1 || after.Player.Role.Name != before.Player.Role.Name || fmt.Sprint(after.Player.Hand) != fmt.Sprint(before.Player.Hand) {
		t.Fatal("the seat has changed")
	}
}

func TestUnknownTokenIsRefused(t *testing.T) {
	_, url := start(t, Config{})
	code, _ := newCompany(t, url, 1)
	_, err := dial(t, url, code, "wrong").read()
	if websocket.CloseStatus(err) != websocket.StatusPolicyViolation {
		t.Fatal(err)
	}
}

func TestForeignSiteIsRefused(t *testing.T) {
	_, url := start(t, Config{})
	code, _ := newCompany(t, url, 1)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, res, err := websocket.Dial(ctx, strings.Replace(url, "http", "ws", 1)+"/api/rooms/"+code+"/ws",
		&websocket.DialOptions{HTTPHeader: http.Header{"Origin": {"https://evil.example"}}})
	if err == nil || res == nil || res.StatusCode != http.StatusForbidden {
		t.Fatalf("%v %v", res, err)
	}
}

func TestGuessingCodesIsLimited(t *testing.T) {
	s, url := start(t, Config{TrustProxy: true})
	code := "123456"
	s.mu.Lock()
	s.rooms[code] = newRoom(code, false, DefaultTimings)
	s.mu.Unlock()
	try := func(from, code string) int {
		req, _ := http.NewRequest("POST", url+"/api/rooms/"+code+"/join", strings.NewReader(`{"name":"`+from+`","avatar":"fox"}`))
		req.Header.Set("X-Forwarded-For", "6.6.6.6, "+from) // the first entry is forged by the client
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	for range 10 {
		if got := try("1.1.1.1", "000000"); got != http.StatusNotFound {
			t.Fatal(got)
		}
	}
	if got := try("1.1.1.1", code); got != http.StatusTooManyRequests {
		t.Fatalf("guessing goes on: %d", got)
	}
	if got := try("2.2.2.2", code); got != http.StatusCreated {
		t.Fatalf("another address is blocked: %d", got)
	}
}

func TestParallelGuessesShareOneBudget(t *testing.T) {
	_, url := start(t, Config{})
	results := make(chan int, 60)
	for i := range cap(results) {
		go func() {
			res, err := http.Get(fmt.Sprintf("%s/api/rooms/x%d", url, i))
			if err != nil {
				results <- 0
				return
			}
			res.Body.Close()
			results <- res.StatusCode
		}()
	}
	told := 0
	for range cap(results) {
		if <-results == http.StatusNotFound {
			told++
		}
	}
	if told > 11 { // one more may be restored on a slow machine
		t.Fatalf("%d guesses were answered", told)
	}
}

func TestAddressKey(t *testing.T) {
	for in, want := range map[string]string{
		"1.2.3.4": "1.2.3.4", "::ffff:1.2.3.4": "1.2.3.4",
		"2001:db8:1:2:3::4": "2001:db8:1:2::/64", "2001:db8:1:2:ffff::1": "2001:db8:1:2::/64", "junk": "unknown",
	} {
		if got := addressKey(in); got != want {
			t.Errorf("%s: %s, want %s", in, got, want)
		}
	}
}

func TestOneAddressCannotTakeAllRooms(t *testing.T) {
	s, url := start(t, Config{})
	for i := range maxOwnRooms {
		r := newRoom(fmt.Sprint("own", i), false, DefaultTimings)
		r.owner = "127.0.0.1"
		s.mu.Lock()
		s.rooms[r.code] = r
		s.mu.Unlock()
	}
	if status, _ := post(t, url+"/api/rooms", nil); status != http.StatusTooManyRequests {
		t.Fatal(status)
	}
}

func TestUnusedSeatsAreFreed(t *testing.T) {
	r, tokens := room(t, 3, DefaultTimings)
	_, stop, _ := r.watch(tokens[1])
	defer stop()
	r.freeSeats(time.Hour)
	if s, _ := r.State(""); len(s.Seats) != 3 {
		t.Fatal("freed too early")
	}
	r.freeSeats(0)
	if s, _ := r.State(tokens[1]); len(s.Seats) != 1 || s.You == nil || *s.You != 0 {
		t.Fatalf("%+v", s)
	}
}

func TestOnlyOpenRoomsAreListed(t *testing.T) {
	_, url := start(t, Config{})
	code, tokens := newCompany(t, url, 2)
	list := func() (out []Listing) {
		res, err := http.Get(url + "/api/rooms")
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		_ = json.NewDecoder(res.Body).Decode(&out)
		return out
	}
	host := dial(t, url, code, tokens[0])
	host.until("the lobby", func(m message) bool { return m.You != nil })
	if l := list(); len(l) != 0 {
		t.Fatalf("a private room is listed: %+v", l)
	}
	host.send(Move{Type: "open", On: true})
	host.until("the open room", func(m message) bool { return m.Open })
	if l := list(); len(l) != 1 || l[0].Code != code || l[0].Players != 2 {
		t.Fatalf("%+v", l)
	}
}

// room returns a room with players that is driven without a network.
func room(t *testing.T, players int, timings Timings) (*Room, []string) {
	t.Helper()
	r := newRoom("1", false, timings)
	t.Cleanup(r.close)
	var tokens []string
	for i := range players {
		token, err := r.Join(fmt.Sprint("P", i), fmt.Sprint("a", i))
		if err != nil {
			t.Fatal(err)
		}
		tokens = append(tokens, token)
	}
	return r, tokens
}

func TestRoomKnowsWhatItsTelevisionHasShown(t *testing.T) {
	s, url := start(t, Config{})
	res, err := http.Post(url+"/api/rooms", "application/json", strings.NewReader(`{"seen":["Торт","выдумка","Торт","Капитан"]}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var out struct{ Code string }
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if got := s.rooms[out.Code].seen; !slices.Equal(got, []string{"Торт", "Капитан"}) {
		t.Fatalf("the room remembers %v", got)
	}
}

func TestTelevisionSetsTheTimer(t *testing.T) {
	s, url := start(t, Config{})
	for body, want := range map[string]time.Duration{
		``: 5 * time.Minute, `{}`: 5 * time.Minute, `{"minutes":2}`: 2 * time.Minute,
		`{"minutes":-1}`: 0, `{"minutes":11}`: 0, `{"minutes":"x"}`: 0,
	} {
		res, err := http.Post(url+"/api/rooms", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		var out struct{ Code string }
		_ = json.NewDecoder(res.Body).Decode(&out)
		_ = res.Body.Close()
		if want == 0 {
			if res.StatusCode != http.StatusBadRequest {
				t.Errorf("%s: status %d", body, res.StatusCode)
			}
		} else if r := s.rooms[out.Code]; r == nil || r.t.Move != want || r.t.Grace != DefaultTimings.Grace {
			t.Errorf("%s: %+v", body, r)
		}
	}
}

func TestSoundsAreOptional(t *testing.T) {
	dir := t.TempDir()
	_, url := start(t, Config{Music: filepath.Join(dir, "music"), Voice: filepath.Join(dir, "voice")})
	get := func(path string) (int, string) {
		res, err := http.Get(url + path)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = res.Body.Close() }()
		body, _ := io.ReadAll(res.Body)
		return res.StatusCode, strings.TrimSpace(string(body))
	}
	if code, body := get("/api/music"); code != http.StatusOK || body != "[]" {
		t.Fatal(code, body)
	}
	if code, body := get("/api/voice/ru"); code != http.StatusOK || body != "[]" {
		t.Fatal(code, body)
	}
	for _, name := range []string{"music", "voice/ru"} {
		if err := os.MkdirAll(filepath.Join(dir, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"secret.mp3", "music/theme.mp3", "music/round-1.mp3", "music/notes.txt", "voice/raw.mp3", "voice/ru/time-up-m-01.mp3", "voice/ru/raw.wav"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if _, body := get("/api/music"); body != `["round-1.mp3","theme.mp3"]` {
		t.Fatal(body)
	}
	if code, body := get("/music/theme.mp3"); code != http.StatusOK || body != "music/theme.mp3" {
		t.Fatal(code, body)
	}
	if _, body := get("/api/voice/ru"); body != `["time-up-m-01.mp3"]` {
		t.Fatal(body)
	}
	for _, lang := range []string{"en", "..", "%2e%2e", "..%2fmusic"} {
		if _, body := get("/api/voice/" + lang); strings.Contains(body, "mp3") {
			t.Fatal(lang, body)
		}
	}
	if code, body := get("/voice/ru/time-up-m-01.mp3"); code != http.StatusOK || body != "voice/ru/time-up-m-01.mp3" {
		t.Fatal(code, body)
	}
	for _, path := range []string{"/music/notes.txt", "/music/absent.mp3", "/music/..%2fsecret.mp3", "/voice/ru/raw.wav", "/voice/en/time-up-m-01.mp3", "/voice/%2e%2e/secret.mp3", "/voice/ru/..%2fraw.mp3"} {
		if code, _ := get(path); code != http.StatusNotFound {
			t.Fatal(path, code)
		}
	}
}

func TestJoinRules(t *testing.T) {
	r, tokens := room(t, game.MaxPlayers-1, DefaultTimings)
	for _, c := range []struct {
		name, avatar string
		want         error
	}{
		{"  ", "fox", errName}, {strings.Repeat("Щ", 17), "fox", errName}, {"a\u202eb", "fox", errName},
		{"p1", "fox", errTaken}, {"Новый", "../x", errAvatar}, {"Новый", "a0", errWorn}, {strings.Repeat("Щ", 16), "fox", nil}, {"Лишний", "fox", errFull},
	} {
		if _, err := r.Join(c.name, c.avatar); !errors.Is(err, c.want) {
			t.Errorf("%q: %v, want %v", c.name, err, c.want)
		}
	}
	if err := r.Do(tokens[0], Move{Type: "start"}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Join("Поздний", "fox"); !errors.Is(err, errStarted) {
		t.Fatal(err)
	}
}

func TestHostRights(t *testing.T) {
	r, tokens := room(t, 4, DefaultTimings)
	for _, m := range []string{"start", "open", "kick", "pause", "skip", "again"} {
		if err := r.Do(tokens[1], Move{Type: m}); !errors.Is(err, errHost) {
			t.Errorf("%s: %v", m, err)
		}
	}
	if err := r.Do(tokens[0], Move{Type: "kick", Player: 3}); err != nil {
		t.Fatal(err)
	}
	if _, ok := r.State(tokens[3]); ok {
		t.Fatal("a removed player still sees the room")
	}
	// The host is gone, so the rights pass to the first player online.
	_, stop, _ := r.watch(tokens[2])
	defer stop()
	if err := r.Do(tokens[2], Move{Type: "start"}); err != nil {
		t.Fatal(err)
	}
}

func TestTooFewPlayers(t *testing.T) {
	r, tokens := room(t, 2, DefaultTimings)
	if err := r.Do(tokens[0], Move{Type: "start"}); !errors.Is(err, errPlayers) {
		t.Fatal(err)
	}
}

func phase(r *Room) game.Phase {
	s, _ := r.State("")
	return s.Table.Phase
}

func TestClockFinishesAnAbandonedMatch(t *testing.T) {
	ms := time.Millisecond
	r, tokens := room(t, 6, Timings{ms, ms, ms, ms})
	if err := r.Do(tokens[0], Move{Type: "start"}); err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(10 * time.Second); phase(r) != game.PhaseOver; time.Sleep(5 * ms) {
		if p := phase(r); p == game.PhaseCase || p == game.PhaseCards { // no clock here, the host goes on
			_ = r.Do(tokens[0], Move{Type: "skip"})
		}
		if time.Now().After(end) {
			t.Fatalf("stuck in %s", phase(r))
		}
	}
}

func TestPauseStopsTheClock(t *testing.T) {
	short := 60 * time.Millisecond
	r, tokens := room(t, 3, Timings{Move: short, Speech: short, Reply: short})
	do := func(m Move) error { return r.Do(tokens[0], m) }
	if err := errors.Join(do(Move{Type: "start"}), do(Move{Type: "skip"}), do(Move{Type: "skip"}), do(Move{Type: "pause", On: true})); err != nil {
		t.Fatal(err)
	}
	time.Sleep(3 * short)
	if s, _ := r.State(""); s.Table.Phase != game.PhaseSpeech || s.Table.Step != 0 || !s.Paused || s.TimeLeft <= 0 {
		t.Fatalf("%+v", s)
	}
	if err := do(Move{Type: "end"}); !errors.Is(err, errPhase) {
		t.Fatalf("a move on pause: %v", err)
	}
	if err := do(Move{Type: "pause"}); err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(5 * time.Second); phase(r) == game.PhaseSpeech; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the clock did not go on")
		}
	}
}

func TestReadingAndCardsAreNotHurried(t *testing.T) {
	short := 20 * time.Millisecond
	r, tokens := room(t, 3, Timings{Move: short, Speech: time.Hour, Reply: time.Minute})
	do := func(m Move) error { return r.Do(tokens[0], m) }
	// A pause must not start a clock either.
	if err := errors.Join(do(Move{Type: "start"}), do(Move{Type: "pause", On: true}), do(Move{Type: "pause"})); err != nil {
		t.Fatal(err)
	}
	time.Sleep(5 * short)
	if s, _ := r.State(""); s.Table.Phase != game.PhaseCase || !s.Untimed {
		t.Fatalf("%+v", s)
	}
	if err := do(Move{Type: "skip"}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(5 * short)
	if s, _ := r.State(""); s.Table.Phase != game.PhaseCards || !s.Untimed {
		t.Fatalf("%+v", s)
	}
	for step := range 5 {
		if err := do(Move{Type: "skip"}); err != nil {
			t.Fatal(err)
		}
		s, _ := r.State("")
		want := []time.Duration{time.Hour, time.Hour, time.Minute, time.Minute, short}[step].Milliseconds()
		if s.Untimed || s.TimeLeft > want || step < 4 && s.TimeLeft < want*9/10 {
			t.Errorf("step %d: %d ms left, want %d", step, s.TimeLeft, want)
		}
	}
}

func TestTimeoutKeepsMarkedFacts(t *testing.T) {
	r, tokens := room(t, 3, DefaultTimings)
	for _, token := range []string{tokens[0]} {
		if err := errors.Join(r.Do(token, Move{Type: "start"}), r.Do(token, Move{Type: "skip"}), r.Do(token, Move{Type: "skip"})); err != nil {
			t.Fatal(err)
		}
	}
	marked := false
	for phase(r) == game.PhaseSpeech {
		s, _ := r.State("")
		speaker := *s.Table.Speaker
		for _, c := range s.Table.Cards {
			if c.Kind == game.Fact && c.Side == game.Side(indexOf(s.Table.Debaters, speaker)) {
				if err := r.Do(tokens[speaker], Move{Type: "mark", Facts: []int{c.ID}}); err != nil {
					t.Fatal(err)
				}
				if own, _ := r.State(tokens[speaker]); len(own.Marked) != 1 {
					t.Fatal("the mark is lost")
				}
				marked = true
			}
		}
		if err := r.Do(tokens[0], Move{Type: "skip"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := r.Do(tokens[0], Move{Type: "skip"}); err != nil {
		t.Fatal(err)
	}
	s, _ := r.State("")
	if b := s.Table.Result.Bonus; !marked || b[0]+b[1] != 1 {
		t.Fatalf("marked %v, bonus %v, want one token for the fact of the deck", marked, b)
	}
}

func indexOf(debaters [2]int, p int) int {
	if debaters[0] == p {
		return 0
	}
	return 1
}

func TestAbandonedRoomsAreRemoved(t *testing.T) {
	r, tokens := room(t, 3, DefaultTimings)
	if r.idle(time.Hour, time.Hour) || !r.idle(0, time.Hour) {
		t.Fatal("wrong idea of an empty room")
	}
	_, stopTv, _ := r.watch("")
	defer stopTv()
	if !r.idle(0, time.Hour) {
		t.Fatal("a television alone keeps the room")
	}
	_, stop, _ := r.watch(tokens[0])
	defer stop()
	if r.idle(0, time.Hour) {
		t.Fatal("a room with a player is not empty")
	}
}

func TestStillRoomTellsEveryScreen(t *testing.T) {
	_, url := start(t, Config{})
	for _, still := range []bool{false, true} {
		_, out := post(t, url+"/api/rooms", NewRoom{Still: still})
		code := out["code"]
		_, seat := post(t, url+"/api/rooms/"+code+"/join", map[string]string{"name": "Аня", "avatar": "mug"})
		for _, token := range []string{"", seat["token"]} {
			m, err := dial(t, url, code, token).read()
			if err != nil || m.Still != still {
				t.Errorf("still %v, television %v: got %v, %v", still, token == "", m.Still, err)
			}
		}
	}
}

func TestLobbyWarmsUp(t *testing.T) {
	_, url := start(t, Config{})
	code, tokens := newCompany(t, url, 3)
	tv := dial(t, url, code, "")
	var phones []*screen
	for _, token := range tokens {
		phones = append(phones, dial(t, url, code, token))
	}
	tv.until("everybody is here", func(m message) bool {
		return len(m.Seats) == 3 && !slices.ContainsFunc(m.Seats, func(s Seat) bool { return !s.Online })
	})
	phones[0].send(Move{Type: "warmup", Side: game.Con})
	phones[1].send(Move{Type: "warmup", Side: game.Pro})
	m := tv.until("two votes", func(m message) bool { return slices.Equal(m.Warmup.Votes, []int{1, 0, -1}) })
	if m.Warmup.Done {
		t.Error("the result is shown before the last vote")
	}
	phones[1].send(Move{Type: "warmup", Side: game.Con}) // may think again
	tv.until("the changed vote", func(m message) bool { return slices.Equal(m.Warmup.Votes, []int{1, 1, -1}) })
	phones[2].send(Move{Type: "warmup", Side: 7})
	phones[2].send(Move{Type: "warmup", Side: game.Con})
	tv.until("the result", func(m message) bool { return m.Warmup.Done && slices.Equal(m.Warmup.Votes, []int{1, 1, 1}) })
	phones[0].send(Move{Type: "start"})
	if m := tv.until("the match", func(m message) bool { return m.Table != nil }); m.Warmup != nil {
		t.Error("the warm-up goes on in the match")
	}
}

func TestLeavingAfterTheFinale(t *testing.T) {
	ms := time.Millisecond
	r, tokens := room(t, 4, Timings{ms, ms, ms, ms})
	do := func(p int, m string) error { return r.Do(tokens[p], Move{Type: m}) }
	if err := do(0, "start"); err != nil {
		t.Fatal(err)
	}
	if err := do(1, "leave"); !errors.Is(err, errPhase) {
		t.Fatalf("left in the middle of the match: %v", err)
	}
	for end := time.Now().Add(10 * time.Second); phase(r) != game.PhaseOver; time.Sleep(ms) {
		if p := phase(r); p == game.PhaseCase || p == game.PhaseCards {
			_ = do(0, "skip")
		}
		if time.Now().After(end) {
			t.Fatalf("stuck in %s", phase(r))
		}
	}
	if err := do(1, "leave"); err != nil {
		t.Fatal(err)
	}
	if s, _ := r.State(""); len(s.Seats) != 4 || s.Table.Final == nil {
		t.Fatal("the finale has lost a player")
	}
	if _, ok := r.State(tokens[1]); ok {
		t.Fatal("still has a seat")
	}
	if err := do(0, "again"); err != nil {
		t.Fatal(err)
	}
	if s, _ := r.State(""); len(s.Seats) != 3 {
		t.Fatalf("%d seats in the new lobby", len(s.Seats))
	}
}
