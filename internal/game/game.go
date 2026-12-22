// Package game holds the rules of Hoaxial. It knows nothing about the network,
// screens or clocks: the caller applies moves and calls Timeout when time is up.
package game

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
)

// Side is a side of the debate.
type Side int

const (
	Pro Side = iota
	Con
)

// Other returns the opposite side.
func (s Side) Other() Side { return 1 - s }

func (s Side) valid() bool { return s == Pro || s == Con }

// Phase tells what the table is waiting for.
type Phase string

const (
	PhaseCase   Phase = "case"   // everybody reads the case
	PhaseCards  Phase = "cards"  // everybody plays one card or passes
	PhaseSpeech Phase = "speech" // one debater talks
	PhaseVote   Phase = "vote"   // judges vote, everybody may name a fallacy
	PhaseClues  Phase = "clues"  // the verdict is shown, everybody may spend a clue
	PhaseGuess  Phase = "guess"  // everybody guesses roles
	PhaseOver   Phase = "over"
)

const (
	MinPlayers = 3
	MaxPlayers = 8

	voteTokens   = 3 // per judge and ballot
	maxFactBonus = 2 // verdict tokens a side can get for its facts
	fromDeck     = -1
)

// speechOrder is who talks in each of the four steps of a debate.
var speechOrder = [4]Side{Pro, Con, Con, Pro}

var (
	ErrPhase   = errors.New("not now")
	ErrPlayer  = errors.New("not your move")
	ErrInvalid = errors.New("invalid move")
)

// Score is the hidden progress on the three paths to victory.
type Score struct {
	Orator    int `json:"orator"`
	Ideologue int `json:"ideologue"`
	Detective int `json:"detective"`
}

// Thresholds returns the score each path has to beat.
func Thresholds(players int) Score {
	if circles(players) == 2 {
		return Score{7, 2, 3}
	}
	switch players {
	case 5:
		return Score{4, 3, 4}
	case 6: // more roles to guess, so the Detective needs more
		return Score{4, 2, 6}
	}
	return Score{4, 2, 7}
}

// tableCard is a card played this round.
type tableCard struct {
	Card
	side   Side
	author int // fromDeck for the card added by the deck
	inPlay bool
	used   bool // a fact its debater mentioned
}

// Call names the fallacy a debater used.
type Call struct {
	Side  Side   `json:"side"`
	Trick string `json:"trick"`
}

// Ballot is what a listener sends after the debate. Debaters may only fill Call.
type Ballot struct {
	Verdict int    `json:"verdict"` // tokens for Pro, the rest goes to Con
	Speech  int    `json:"speech"`  // likewise
	Call    *Call  `json:"call,omitempty"`
	Setup   *Side  `json:"setup,omitempty"` // bets that this debater wants to lose
	Broken  []Side `json:"broken,omitempty"`
	abstain bool
}

// Clue asks for the author of a table card or for the verdict votes of a player.
type Clue struct {
	Card  *int `json:"card,omitempty"`
	Voter *int `json:"voter,omitempty"`
}

// Vote is one verdict ballot shown by a clue.
type Vote struct {
	Round  int       `json:"round"`
	Values [2]string `json:"values"`
	Tokens [2]int    `json:"tokens"`
}

// Finding is the private answer to a clue.
type Finding struct {
	Round  int    `json:"round"`
	Card   *Card  `json:"card,omitempty"`
	Author *int   `json:"author,omitempty"`
	Voter  *int   `json:"voter,omitempty"`
	Votes  []Vote `json:"votes,omitempty"`
}

type setupBet struct {
	player, round, about int
	right                bool
}

// Path is a way to win.
type Path string

const (
	Orator    Path = "orator"
	Ideologue Path = "ideologue"
	Detective Path = "detective"
)

// Gain is one change of a score, kept for the finale.
type Gain struct {
	Round  int    `json:"round"`
	Path   Path   `json:"path"`
	Why    string `json:"why"` // speech, trick, debate, judge, call, setup or guess
	Points int    `json:"points"`
	Value  string `json:"value,omitempty"` // the raised value
	About  *int   `json:"about,omitempty"` // the player whose fallacy, wish or role was named
}

// PlayedCard is a card with its author, no longer a secret in the finale.
type PlayedCard struct {
	Card   `tstype:",extends"`
	Side   Side `json:"side"`
	Author int  `json:"author"`
}

// Story is a round retold in the finale.
type Story struct {
	Resolved string       `json:"resolved"`
	Debaters [2]int       `json:"debaters"`
	Cards    []PlayedCard `json:"cards"`
	winner   Side
}

// Game is one match. It is not safe for concurrent use.
type Game struct {
	rng      *rand.Rand
	names    []string
	roles    []Role
	rounds   []slot
	hands    [][]Card
	decks    map[Kind]*deck
	scores   []Score
	gains    [][]Gain // why the scores are what they are, by player
	stories  []Story
	history  []Past
	tallies  []tally
	clues    []int
	findings [][]Finding
	votes    [][]Vote // verdict ballots by player
	bets     []setupBet
	guesses  []map[int]string

	phase phaseState
	round int

	table      []tableCard
	returned   [][]Card // cards that lost the lot this round, by author
	tricks     [2]string
	dealt      [][]string // fallacies a player has already had
	step       int
	revealed   [2]bool
	trickUsed  [2]bool
	ballots    []*Ballot
	result     *Result
	cluesSpent int // after the latest verdict

	agreed, compared int // verdicts that match the real ones, of those that can be compared
}

type phaseState struct {
	name    Phase
	pending []bool
}

// New deals a match without the cases already seen, oldest first, while enough fresh
// ones are left. The same arguments always deal the same match.
func New(names []string, seed uint64, seen ...string) (*Game, error) {
	n := len(names)
	if n < MinPlayers || n > MaxPlayers {
		return nil, fmt.Errorf("%w: %d players", ErrInvalid, n)
	}
	g := &Game{
		rng:      rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15)),
		names:    slices.Clone(names),
		decks:    map[Kind]*deck{},
		hands:    make([][]Card, n),
		scores:   make([]Score, n),
		gains:    make([][]Gain, n),
		tallies:  make([]tally, n),
		clues:    make([]int, n),
		findings: make([][]Finding, n),
		votes:    make([][]Vote, n),
		guesses:  make([]map[int]string, n),
	}
	g.roles, g.rounds = deal(g.rng, n, seen)
	for _, k := range []Kind{Fact, Complication, Modifier} {
		pile := slices.Clone(set.cards[k])
		g.rng.Shuffle(len(pile), func(i, j int) { pile[i], pile[j] = pile[j], pile[i] })
		g.decks[k] = &deck{pile: pile}
	}
	for p := range n {
		for _, k := range []Kind{Fact, Complication, Modifier, Modifier} {
			g.hands[p] = append(g.hands[p], g.decks[k].draw(g.rng))
		}
		g.clues[p] = 2 + circles(n)
	}
	g.startRound()
	return g, nil
}

// Phase is the current phase.
func (g *Game) Phase() Phase { return g.phase.name }

// Pending lists the players the table is waiting for.
func (g *Game) Pending() []int {
	var out []int
	for p, waiting := range g.phase.pending {
		if waiting {
			out = append(out, p)
		}
	}
	return out
}

func (g *Game) enter(name Phase, players ...int) {
	g.phase = phaseState{name, make([]bool, len(g.names))}
	for _, p := range players {
		g.phase.pending[p] = true
	}
}

func (g *Game) everybody() []int {
	all := make([]int, len(g.names))
	for p := range all {
		all[p] = p
	}
	return all
}

func (g *Game) check(p int, phase Phase) error {
	switch {
	case g.phase.name != phase:
		return ErrPhase
	case p < 0 || p >= len(g.names) || !g.phase.pending[p]:
		return ErrPlayer
	}
	return nil
}

// done marks the move as made and reports whether everybody has moved.
func (g *Game) done(p int) bool {
	g.phase.pending[p] = false
	return !slices.Contains(g.phase.pending, true)
}

func (g *Game) slot() slot { return g.rounds[g.round] }

// sideOf returns the side of a debater; ok is false for judges.
func (g *Game) sideOf(p int) (side Side, ok bool) {
	debaters := g.slot().debaters
	i := slices.Index(debaters[:], p)
	return Side(max(i, 0)), i >= 0
}

func (g *Game) startRound() {
	g.table, g.returned = nil, make([][]Card, len(g.names))
	if g.dealt == nil {
		g.dealt = make([][]string, len(g.names))
	}
	g.step, g.revealed, g.trickUsed, g.result = 0, [2]bool{}, [2]bool{}, nil
	g.ballots = make([]*Ballot, len(g.names))
	for s := range g.tricks {
		p := g.slot().debaters[s]
		fresh := slices.DeleteFunc(slices.Clone(set.trickNames), func(t string) bool { return slices.Contains(g.dealt[p], t) })
		g.tricks[s] = fresh[g.rng.IntN(len(fresh))]
		g.dealt[p] = append(g.dealt[p], g.tricks[s])
	}
	g.enter(PhaseCase, g.everybody()...)
}

// Ready says that a player has read the case. Cards are played after the last one.
func (g *Game) Ready(p int) error {
	if err := g.check(p, PhaseCase); err != nil {
		return err
	}
	if g.done(p) {
		g.enter(PhaseCards, g.everybody()...)
	}
	return nil
}

// preparing reports whether the debate has not begun: the cards of the round are secret.
func (g *Game) preparing() bool { return g.phase.name == PhaseCase || g.phase.name == PhaseCards }

// PlayCard plays a card from the hand on a side.
func (g *Game) PlayCard(p, card int, side Side) error {
	if err := g.check(p, PhaseCards); err != nil {
		return err
	}
	if card < 0 || card >= len(g.hands[p]) || !side.valid() {
		return ErrInvalid
	}
	c := g.hands[p][card]
	if c.Kind == Modifier && c.Value == g.slot().thesis.Values[side] {
		return fmt.Errorf("%w: this side already raises %s", ErrInvalid, c.Value)
	}
	g.hands[p] = slices.Delete(g.hands[p], card, card+1)
	g.table = append(g.table, tableCard{Card: c, side: side, author: p})
	if g.done(p) {
		g.openTable()
	}
	return nil
}

// Pass plays no card.
func (g *Game) Pass(p int) error {
	if err := g.check(p, PhaseCards); err != nil {
		return err
	}
	g.tallies[p].passes++
	if g.done(p) {
		g.openTable()
	}
	return nil
}

// openTable draws lots, adds the fact of the deck and starts the debate.
func (g *Game) openTable() {
	// Shuffled, so that the order of cards does not give their authors away.
	g.rng.Shuffle(len(g.table), func(i, j int) { g.table[i], g.table[j] = g.table[j], g.table[i] })
	var taken [2]map[Kind]*tableCard
	for s := range taken {
		taken[s] = map[Kind]*tableCard{}
	}
	for i := range g.table {
		c := &g.table[i]
		if c.Kind == Fact {
			c.inPlay = true
		} else if taken[c.side][c.Kind] == nil {
			c.inPlay = true
			taken[c.side][c.Kind] = c
		}
	}
	g.table = slices.DeleteFunc(g.table, func(c tableCard) bool {
		if !c.inPlay {
			g.hands[c.author] = append(g.hands[c.author], c.Card)
			g.returned[c.author] = append(g.returned[c.author], c.Card)
		}
		return !c.inPlay
	})
	extra := tableCard{Card: g.decks[Fact].draw(g.rng), side: Side(g.rng.IntN(2)), author: fromDeck, inPlay: true}
	g.table = slices.Insert(g.table, g.rng.IntN(len(g.table)+1), extra)
	g.enter(PhaseSpeech, g.slot().debaters[speechOrder[0]])
}

// Cases names the cases of the match.
func (g *Game) Cases() []string {
	var out []string
	for _, r := range g.rounds {
		out = append(out, r.thesis.Case)
	}
	return out
}

// find returns the only card of the kind on a side, if any.
func (g *Game) find(kind Kind, side Side) *Card {
	for i := range g.table {
		if c := &g.table[i]; c.Kind == kind && c.side == side {
			return &c.Card
		}
	}
	return nil
}

// Reveal announces the hidden modifier of the debater who is talking.
func (g *Game) Reveal(p int) error {
	if err := g.check(p, PhaseSpeech); err != nil {
		return err
	}
	side := speechOrder[g.step]
	if g.find(Modifier, side) == nil || g.revealed[side] {
		return ErrInvalid
	}
	g.revealed[side] = true
	return nil
}

// EndSpeech finishes a speech. Facts are the table cards the debater mentioned in it.
func (g *Game) EndSpeech(p int, facts []int, trick bool) error {
	if err := g.check(p, PhaseSpeech); err != nil {
		return err
	}
	side := speechOrder[g.step]
	for _, i := range facts {
		if i < 0 || i >= len(g.table) || g.table[i].Kind != Fact || g.table[i].side != side {
			return ErrInvalid
		}
	}
	for _, i := range facts {
		g.table[i].used = true
	}
	g.trickUsed[side] = g.trickUsed[side] || trick
	// The first speech must voice the modifier, so it surfaces even if forgotten.
	g.revealed[side] = g.find(Modifier, side) != nil
	g.step++
	if g.step < len(speechOrder) {
		g.enter(PhaseSpeech, g.slot().debaters[speechOrder[g.step]])
	} else {
		g.enter(PhaseVote, g.everybody()...)
	}
	return nil
}

// Vote sends the ballot of a listener.
func (g *Game) Vote(p int, b Ballot) error {
	if err := g.check(p, PhaseVote); err != nil {
		return err
	}
	own, debater := g.sideOf(p)
	if b.Call != nil {
		if _, known := set.tricks[b.Call.Trick]; !known || !b.Call.Side.valid() || debater && b.Call.Side == own {
			return ErrInvalid
		}
	}
	if debater {
		b = Ballot{Call: b.Call, abstain: true}
	} else if b.Verdict < 0 || b.Verdict > voteTokens || b.Speech < 0 || b.Speech > voteTokens || b.Setup != nil && !b.Setup.valid() {
		return ErrInvalid
	}
	seen := [2]bool{}
	for _, s := range b.Broken {
		if !s.valid() || seen[s] || g.find(Complication, s) == nil {
			return ErrInvalid
		}
		seen[s] = true
	}
	g.ballots[p] = &b
	if g.done(p) {
		g.finishRound()
	}
	return nil
}

// UseClue spends a clue; an empty clue keeps it.
func (g *Game) UseClue(p int, c Clue) error {
	if err := g.check(p, PhaseClues); err != nil {
		return err
	}
	if c.Card != nil || c.Voter != nil {
		if c.Card != nil && c.Voter != nil || g.clues[p] == 0 {
			return ErrInvalid
		}
		f := Finding{Round: g.round}
		if c.Card != nil {
			i := *c.Card
			if i < 0 || i >= len(g.table) || g.table[i].author == p || g.table[i].author == fromDeck {
				return ErrInvalid
			}
			c := g.table[i] // a copy: the finding outlives the round
			f.Card, f.Author = &c.Card, &c.author
		} else {
			v := *c.Voter
			if g.openVotes() || v < 0 || v >= len(g.names) || v == p || len(g.votes[v]) == 0 {
				return ErrInvalid
			}
			f.Voter, f.Votes = &v, slices.Clone(g.votes[v])
		}
		g.clues[p]--
		g.cluesSpent++
		g.findings[p] = append(g.findings[p], f)
	}
	if g.done(p) {
		g.nextRound()
	}
	return nil
}

// openVotes reports whether the only judge votes in the open: the tokens of the verdict
// are on the television, so a clue about them would tell nothing.
func (g *Game) openVotes() bool { return len(g.names) == MinPlayers }

func (g *Game) nextRound() {
	for _, c := range g.table {
		g.decks[c.Kind].discard = append(g.decks[c.Kind].discard, c.Card)
	}
	if g.round+1 == len(g.rounds) {
		g.enter(PhaseGuess, g.everybody()...)
		return
	}
	for _, c := range g.table {
		if c.author != fromDeck {
			g.hands[c.author] = append(g.hands[c.author], g.decks[c.Kind].draw(g.rng))
		}
	}
	g.round++
	g.startRound()
}

// Guess names the roles of other players; players left out cost nothing.
func (g *Game) Guess(p int, roles map[int]string) error {
	if err := g.check(p, PhaseGuess); err != nil {
		return err
	}
	for q, name := range roles {
		if q < 0 || q >= len(g.names) || q == p || !slices.ContainsFunc(set.roles, func(r Role) bool { return r.Name == name }) {
			return ErrInvalid
		}
	}
	g.guesses[p] = map[int]string{}
	for q, name := range roles {
		g.guesses[p][q] = name
	}
	if g.done(p) {
		g.finish()
	}
	return nil
}

// Timeout makes a neutral move for everybody the table is still waiting for.
func (g *Game) Timeout() {
	phase := g.phase.name
	for _, p := range g.Pending() {
		switch phase {
		case PhaseCase:
			_ = g.Ready(p)
		case PhaseCards:
			_ = g.Pass(p)
		case PhaseSpeech:
			_ = g.EndSpeech(p, nil, false)
		case PhaseVote:
			_ = g.Vote(p, Ballot{abstain: true})
		case PhaseClues:
			_ = g.UseClue(p, Clue{})
		case PhaseGuess:
			_ = g.Guess(p, nil)
		}
	}
}
