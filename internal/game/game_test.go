package game

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func names(n int) []string { return []string{"A", "B", "C", "D", "E", "F", "G", "H"}[:n] }

func newGame(t *testing.T, players int, seed uint64) *Game {
	t.Helper()
	g, err := New(names(players), seed)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func ptr[T any](v T) *T { return &v }

// randomMove plays a random, not always legal move for a pending player.
func randomMove(g *Game, rng *rand.Rand, p int) error {
	switch g.Phase() {
	case PhaseCase:
		return g.Ready(p)
	case PhaseCards:
		if rng.IntN(6) == 0 {
			return g.Pass(p)
		}
		return g.PlayCard(p, rng.IntN(4), Side(rng.IntN(2)))
	case PhaseSpeech:
		var facts []int
		for i, c := range g.table {
			if c.Kind == Fact && c.side == speechOrder[g.step] && rng.IntN(2) == 0 {
				facts = append(facts, i)
			}
		}
		return g.EndSpeech(p, facts, rng.IntN(2) == 0)
	case PhaseVote:
		b := Ballot{Verdict: rng.IntN(4), Speech: rng.IntN(4)}
		if rng.IntN(2) == 0 {
			s := Side(rng.IntN(2))
			b.Call = &Call{s, g.tricks[s]}
		}
		if rng.IntN(3) == 0 {
			b.Setup = ptr(Side(rng.IntN(2)))
		}
		for _, s := range []Side{Pro, Con} {
			if g.find(Complication, s) != nil && rng.IntN(2) == 0 {
				b.Broken = append(b.Broken, s)
			}
		}
		return g.Vote(p, b)
	case PhaseClues:
		switch rng.IntN(3) {
		case 0:
			return g.UseClue(p, Clue{Card: ptr(rng.IntN(len(g.table)))})
		case 1:
			return g.UseClue(p, Clue{Voter: ptr(rng.IntN(len(g.names)))})
		}
		return g.UseClue(p, Clue{})
	}
	return g.Guess(p, map[int]string{(p + 1) % len(g.names): set.roles[rng.IntN(len(set.roles))].Name})
}

// playRandom plays a whole match and calls look after every move.
func playRandom(t *testing.T, players int, seed uint64, look func(*Game)) *Game {
	t.Helper()
	g, rng := newGame(t, players, seed), rand.New(rand.NewPCG(seed, 1))
	for moves := 0; g.Phase() != PhaseOver; moves++ {
		if moves > 5000 {
			t.Fatalf("stuck in %s", g.Phase())
		}
		pending := g.Pending()
		if err := randomMove(g, rng, pending[rng.IntN(len(pending))]); err != nil && !errors.Is(err, ErrInvalid) {
			t.Fatal(err)
		}
		look(g)
	}
	return g
}

func eachMatch(t *testing.T, seeds int, f func(t *testing.T, players int, seed uint64)) {
	for n := MinPlayers; n <= MaxPlayers; n++ {
		t.Run(fmt.Sprint(n, " players"), func(t *testing.T) {
			t.Parallel()
			for seed := range uint64(seeds) {
				f(t, n, seed)
			}
		})
	}
}

func TestBigTablesShareValuesEvenly(t *testing.T) {
	for n := 7; n <= MaxPlayers; n++ {
		for seed := range uint64(300) {
			g := newGame(t, n, seed)
			loved, stake, acquits := map[string]int{}, map[string]int{}, 0
			for _, r := range g.roles {
				loved[r.Loves[0]]++
				loved[r.Loves[1]]++
			}
			for _, s := range g.rounds {
				stake[s.thesis.Values[Pro]]++
				stake[s.thesis.Values[Con]]++
				if s.thesis.acquits {
					acquits++
				}
			}
			for v := range set.opposite {
				if loved[v] < 2 || loved[v] > 3 || stake[v] < 2 || stake[v] > 3 {
					t.Fatalf("%d players, seed %d: %s loved %d, at stake %d", n, seed, v, loved[v], stake[v])
				}
			}
			if acquits < n/2 || acquits > (n+1)/2 {
				t.Fatalf("%d players, seed %d: the hero gains in %d", n, seed, acquits)
			}
		}
	}
}

func TestDealIsFair(t *testing.T) {
	eachMatch(t, 300, func(t *testing.T, n int, seed uint64) {
		g := newGame(t, n, seed)
		if want := n * circles(n); len(g.rounds) != want {
			t.Fatalf("%d rounds, want %d", len(g.rounds), want)
		}
		roles, cases := map[string]bool{}, map[string]bool{}
		for _, r := range g.roles {
			roles[r.Name] = true
		}
		for c := range circles(n) {
			wants := make([][]bool, n)
			count := make([][2]int, n)
			for _, s := range g.rounds[c*n : (c+1)*n] {
				cases[s.thesis.Case] = true
				for side, p := range s.debaters {
					d := g.roles[p].Attitude(s.thesis.Values[side]) - g.roles[p].Attitude(s.thesis.Values[1-side])
					if d == 0 {
						t.Fatal("a debater does not care")
					}
					wants[p] = append(wants[p], d > 0)
					count[p][side]++
				}
			}
			for p := range n {
				if count[p] != [2]int{1, 1} || wants[p][0] == wants[p][1] {
					t.Fatalf("seed %d player %d: sides %v wants %v", seed, p, count[p], wants[p])
				}
			}
		}
		if len(roles) != n || len(cases) != len(g.rounds) {
			t.Fatal("a role or a case repeats")
		}
		for i := 1; n >= 5 && i < len(g.rounds); i++ {
			for _, p := range g.rounds[i].debaters {
				if slices.Contains(g.rounds[i-1].debaters[:], p) {
					t.Fatalf("round %d: player %d debates twice in a row", i, p)
				}
			}
		}
	})
}

func TestSixPlayersGetBalancedTheses(t *testing.T) {
	for seed := range uint64(200) {
		var side [2]map[string]int
		side[Pro], side[Con] = map[string]int{}, map[string]int{}
		for _, s := range newGame(t, 6, seed).rounds {
			side[Pro][s.thesis.Values[Pro]]++
			side[Con][s.thesis.Values[Con]]++
		}
		if len(side[Pro]) != 6 || len(side[Con]) != 6 {
			t.Fatalf("seed %d: %v", seed, side)
		}
	}
}

func TestSameSeedSameMatch(t *testing.T) {
	last := func(seed uint64) TableView { return playRandom(t, 6, seed, func(*Game) {}).Table() }
	if !reflect.DeepEqual(last(7), last(7)) {
		t.Fatal("the same seed gave different matches")
	}
}

// Every card exists exactly once: in a pile, a hand or on the table.
func TestCardsAreNeverLostOrCopied(t *testing.T) {
	eachMatch(t, 40, func(t *testing.T, n int, seed uint64) {
		playRandom(t, n, seed, func(g *Game) {
			seen := map[string]int{}
			for _, d := range g.decks {
				for _, c := range slices.Concat(d.pile, d.discard) {
					seen[c.Text]++
				}
			}
			for _, h := range g.hands {
				for _, c := range h {
					seen[c.Text]++
				}
			}
			if g.Phase() != PhaseGuess && g.Phase() != PhaseOver { // the last table is in the discard too
				for _, c := range g.table {
					seen[c.Text]++
				}
			}
			total := 0
			for _, cards := range set.cards {
				total += len(cards)
			}
			if len(seen) != total {
				t.Fatalf("%s: %d cards, want %d", g.Phase(), len(seen), total)
			}
			for text, k := range seen {
				if k != 1 {
					t.Fatalf("%s: %d copies of %q", g.Phase(), k, text)
				}
			}
		})
	})
}

func TestViewsKeepSecrets(t *testing.T) {
	eachMatch(t, 25, func(t *testing.T, n int, seed uint64) {
		playRandom(t, n, seed, func(g *Game) {
			if g.Phase() == PhaseOver {
				return
			}
			raw, err := json.Marshal(g.Table())
			must(t, err)
			table := string(raw)
			for _, r := range set.roles {
				if strings.Contains(table, `"`+r.Name+`"`) {
					t.Fatalf("%s: the table shows the role %s", g.Phase(), r.Name)
				}
			}
			for _, h := range g.hands {
				for _, c := range h {
					if strings.Contains(table, c.Text) {
						t.Fatalf("%s: the table shows a card from a hand: %s", g.Phase(), c.Text)
					}
				}
			}
			before := g.Phase() == PhaseCards || g.Phase() == PhaseSpeech || g.Phase() == PhaseVote
			if before && strings.Contains(table, `"result"`) {
				t.Fatal("the result is visible before the verdict")
			}
			for _, c := range g.table {
				hidden := g.Phase() == PhaseCards || c.Kind == Modifier && !g.revealed[c.side]
				if hidden && strings.Contains(table, c.Text) {
					t.Fatalf("%s: hidden card is visible: %s", g.Phase(), c.Text)
				}
				if c.Kind != Modifier || !hidden || g.Phase() == PhaseCards {
					continue
				}
				for p := range g.names {
					v := g.Player(p)
					// The deck comes round at a big table: a card found in an earlier round may return.
					v.Findings = slices.DeleteFunc(slices.Clone(v.Findings), func(f Finding) bool { return f.Round < g.round })
					raw, err := json.Marshal(v)
					must(t, err)
					if owner := g.slot().debaters[c.side] == p; owner != strings.Contains(string(raw), c.Text) {
						t.Fatalf("player %d, owner %v: wrong view of the hidden modifier", p, owner)
					}
				}
			}
		})
	})
}

func TestTimeoutAlwaysFinishesTheMatch(t *testing.T) {
	for n := MinPlayers; n <= MaxPlayers; n++ {
		g := newGame(t, n, 3)
		for i := 0; g.Phase() != PhaseOver; i++ {
			if i > 200 {
				t.Fatalf("stuck in %s", g.Phase())
			}
			g.Timeout()
		}
	}
}

func TestMovesOutOfTurn(t *testing.T) {
	g := newGame(t, 4, 1)
	if err := g.Pass(0); !errors.Is(err, ErrPhase) {
		t.Fatal("a card before the case is read", err)
	}
	must(t, g.Ready(0))
	if err := g.Ready(0); !errors.Is(err, ErrPlayer) || g.Phase() != PhaseCase {
		t.Fatal(err)
	}
	g.Timeout()
	if err := g.Vote(0, Ballot{}); !errors.Is(err, ErrPhase) {
		t.Fatal(err)
	}
	must(t, g.Pass(0))
	if err := g.Pass(0); !errors.Is(err, ErrPlayer) {
		t.Fatal(err)
	}
	if err := g.Pass(9); !errors.Is(err, ErrPlayer) {
		t.Fatal(err)
	}
	g.Timeout()
	if err := g.EndSpeech(g.slot().debaters[Con], nil, false); !errors.Is(err, ErrPlayer) {
		t.Fatal(err)
	}
}

// fixed builds a six-player round at the start of the debate with a chosen table.
func fixed(t *testing.T, roles [6]string, values [2]string, table ...tableCard) *Game {
	t.Helper()
	g := newGame(t, 6, 1)
	for p, name := range roles {
		i := slices.IndexFunc(set.roles, func(r Role) bool { return r.Name == name })
		if i < 0 {
			t.Fatalf("no role %s", name)
		}
		g.roles[p] = set.roles[i]
	}
	g.rounds[0].thesis.Values, g.rounds[0].debaters = values, [2]int{0, 1}
	g.tricks = [2]string{"Сам такой", "Ложная дилемма"}
	g.table = table
	g.enter(PhaseSpeech, 0)
	return g
}

func debate(t *testing.T, g *Game, facts [2][]int, trick [2]bool) {
	t.Helper()
	for step, s := range speechOrder {
		var f []int
		if step >= 2 {
			f = facts[s]
		}
		must(t, g.EndSpeech(g.slot().debaters[s], f, trick[s] && step >= 2))
	}
}

var table6 = [6]string{"Хиппи", "Шовинист", "Вахтёр", "Феминистка", "Яжемать", "Либертарианец"}

func fact(s Side, author int) tableCard {
	return tableCard{Card: Card{Kind: Fact, Text: fmt.Sprint("fact ", s, author)}, side: s, author: author, inPlay: true}
}

func TestScoring(t *testing.T) {
	mod := tableCard{Card: Card{Modifier, "", "mod", "Равенство"}, side: Pro, author: 0, inPlay: true}
	g := fixed(t, table6, [2]string{"Милосердие", "Традиция"}, fact(Con, fromDeck), mod)
	debate(t, g, [2][]int{}, [2]bool{true, true})
	call := func(s Side, name string) *Call { return &Call{s, name} }
	must(t, g.Vote(0, Ballot{Call: call(Con, "Ложная дилемма")}))
	must(t, g.Vote(1, Ballot{Call: call(Pro, "Довод к толпе")}))
	must(t, g.Vote(2, Ballot{Verdict: 3, Speech: 1, Call: call(Con, "Ложная дилемма")}))
	must(t, g.Vote(3, Ballot{Verdict: 3, Speech: 1, Call: call(Con, "Ложная дилемма"), Setup: ptr(Con)}))
	must(t, g.Vote(4, Ballot{Verdict: 1, Speech: 1}))
	must(t, g.Vote(5, Ballot{Verdict: 1, Speech: 1}))

	r := g.result
	if r.Winner != Pro || r.Votes != [2]int{8, 4} || r.Speech != [2]int{4, 8} {
		t.Fatalf("%+v", r)
	}
	if !r.Tricks[Pro].Success || r.Tricks[Con].Success || r.Tricks[Con].Hits != 3 {
		t.Fatalf("tricks: %+v", r.Tricks)
	}
	want := []Score{
		{Orator: 2, Ideologue: 4, Detective: 1},   // hippie: a third of the tokens, unseen trick, both values loved
		{Orator: 2, Ideologue: -2, Detective: -1}, // chauvinist: best speech, caught, hates equality
		{Ideologue: -1, Detective: 1},             // janitor: hates mercy
		{Ideologue: 1, Detective: 1},              // feminist: loves equality, the bet is paid in the finale
		{Ideologue: 1},                            // mother: loves mercy
		{Ideologue: -1},                           // libertarian: hates mercy
	}
	if !reflect.DeepEqual(g.scores, want) {
		t.Fatalf("got  %+v\nwant %+v", g.scores, want)
	}
	if len(g.bets) != 1 || g.bets[0].right {
		t.Fatalf("the chauvinist wanted to win, bets: %+v", g.bets)
	}
}

func judgesVote(t *testing.T, g *Game, verdict, speech int, broken ...Side) {
	t.Helper()
	for p := range 6 {
		must(t, g.Vote(p, Ballot{Verdict: verdict, Speech: speech, Broken: broken}))
	}
}

func TestLosingBadlyBurnsOnlyThePluses(t *testing.T) {
	g := fixed(t, table6, [2]string{"Равенство", "Традиция"}, fact(Con, fromDeck))
	debate(t, g, [2][]int{}, [2]bool{})
	judgesVote(t, g, 3, 0) // hippie wins the verdict without a single speech token
	if s := g.scores[0]; s.Ideologue != 0 || s.Orator != 0 {
		t.Fatalf("hippie: %+v", s)
	}
	if s := g.scores[1]; s.Ideologue != -2 || s.Orator != 2 {
		t.Fatalf("chauvinist: %+v", s)
	}
}

func TestFactTokens(t *testing.T) {
	facts := []tableCard{fact(Pro, 2), fact(Pro, 3), fact(Pro, 4), fact(Con, 5), fact(Con, fromDeck)}
	values := [2]string{"Милосердие", "Традиция"}
	speech := 1
	vote := func(g *Game, verdicts ...int) {
		t.Helper()
		for p := range 6 {
			b := Ballot{Speech: speech}
			if speech < 0 {
				b.Speech = 1 + p%2 // equal in the end
			}
			if p > 1 {
				b.Verdict = verdicts[p-2]
			}
			must(t, g.Vote(p, b))
		}
	}
	t.Run("capped", func(t *testing.T) {
		g := fixed(t, table6, values, slices.Clone(facts)...)
		debate(t, g, [2][]int{{0, 1, 2}, {3}}, [2]bool{})
		vote(g, 1, 1, 2, 1) // 5:7, facts 2:1
		if g.result.Bonus != [2]int{2, 1} || g.result.Winner != Con || g.result.Tie != "" {
			t.Fatalf("%+v", g.result)
		}
	})
	t.Run("tie goes to more used facts", func(t *testing.T) {
		g := fixed(t, table6, values, slices.Clone(facts)...)
		debate(t, g, [2][]int{{0, 1, 2}, {3, 4}}, [2]bool{})
		vote(g, 1, 1, 2, 2)
		if g.result.Bonus != [2]int{2, 2} || g.result.Winner != Pro || g.result.Tie != "facts" {
			t.Fatalf("%+v", g.result)
		}
	})
	t.Run("then to the better speeches", func(t *testing.T) {
		speech = 2
		g := fixed(t, table6, values, slices.Clone(facts)...)
		debate(t, g, [2][]int{}, [2]bool{})
		vote(g, 1, 1, 2, 2)
		if g.result.Winner != Pro || g.result.Tie != "speech" {
			t.Fatalf("%+v", g.result)
		}
	})
	t.Run("then to the side of the deck", func(t *testing.T) {
		speech = -1
		g := fixed(t, table6, values, slices.Clone(facts)...)
		debate(t, g, [2][]int{}, [2]bool{})
		vote(g, 1, 1, 2, 2)
		if g.result.Winner != Con || g.result.Tie != "deck" {
			t.Fatalf("%+v", g.result)
		}
	})
	t.Run("foreign fact", func(t *testing.T) {
		g := fixed(t, table6, values, slices.Clone(facts)...)
		if err := g.EndSpeech(0, []int{3}, false); !errors.Is(err, ErrInvalid) {
			t.Fatal(err)
		}
	})
}

func TestBrokenComplicationPaysTheOpponent(t *testing.T) {
	c := tableCard{Card: Card{Kind: Complication, Text: "ban"}, side: Pro, author: 2, inPlay: true}
	for judges, want := range map[int][2]int{2: {0, 0}, 3: {0, 1}} {
		g := fixed(t, table6, [2]string{"Милосердие", "Традиция"}, fact(Pro, fromDeck), c)
		debate(t, g, [2][]int{}, [2]bool{})
		for p := range 6 {
			var b Ballot
			if p >= 2 && p < 2+judges {
				b.Broken = []Side{Pro}
			}
			must(t, g.Vote(p, b))
		}
		if g.result.Bonus != want {
			t.Fatalf("%d judges: bonus %v, want %v", judges, g.result.Bonus, want)
		}
	}
}

func TestModifierRules(t *testing.T) {
	g := newGame(t, 6, 1)
	g.Timeout() // the case is read
	v := g.slot().thesis.Values
	g.hands[0] = []Card{{Modifier, "", "same", v[Pro]}}
	if err := g.PlayCard(0, 0, Pro); !errors.Is(err, ErrInvalid) {
		t.Fatal("a modifier repeats the value of its side")
	}
}

func TestSeenCasesComeBackLast(t *testing.T) {
	eachMatch(t, 30, func(t *testing.T, n int, seed uint64) {
		first := newGame(t, n, seed).Cases()
		second, err := New(names(n), seed+1, first...)
		must(t, err)
		for _, c := range second.Cases() {
			if slices.Contains(first, c) {
				t.Fatalf("seed %d: %q repeats in the next match", seed, c)
			}
		}
		var all []string
		for _, c := range set.cases {
			all = append(all, c.Name)
		}
		if _, err := New(names(n), seed, all...); err != nil {
			t.Fatal(err)
		}
	})
}

func TestEveryCaseIsDealt(t *testing.T) {
	eachMatch(t, 1, func(t *testing.T, n int, _ uint64) {
		dealt := map[string]int{}
		for seed := range uint64(500) {
			for _, c := range newGame(t, n, seed).Cases() {
				dealt[c]++
			}
		}
		mean := 500 * n * circles(n) / len(set.cases)
		for _, c := range set.cases {
			if k := dealt[c.Name]; k < mean/2 || k > mean*2 {
				t.Errorf("%q dealt %d times, the average is %d", c.Name, k, mean)
			}
		}
	})
}

func TestClues(t *testing.T) {
	g := fixed(t, table6, [2]string{"Милосердие", "Традиция"}, fact(Pro, 2), fact(Con, fromDeck))
	debate(t, g, [2][]int{}, [2]bool{})
	judgesVote(t, g, 3, 2)
	for name, c := range map[string]Clue{
		"deck card":     {Card: ptr(1)},
		"no such card":  {Card: ptr(7)},
		"never a judge": {Voter: ptr(1)},
		"both":          {Card: ptr(0), Voter: ptr(3)},
	} {
		if err := g.UseClue(0, c); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := g.UseClue(2, Clue{Card: ptr(0)}); !errors.Is(err, ErrInvalid) {
		t.Error("own card")
	}
	if v := g.Player(2); v.Mine == nil || *v.Mine != 0 || !slices.Equal(v.Voters, []int{3, 4, 5}) || g.Player(0).Mine != nil {
		t.Errorf("mine %v, voters %v", v.Mine, v.Voters)
	}
	must(t, g.UseClue(0, Clue{Card: ptr(0)}))
	must(t, g.UseClue(1, Clue{Voter: ptr(3)}))
	if f := g.Player(0).Findings; len(f) != 1 || *f[0].Author != 2 {
		t.Fatalf("%+v", f)
	}
	if f := g.Player(1).Findings; len(f) != 1 || f[0].Votes[0].Tokens != [2]int{3, 0} {
		t.Fatalf("%+v", f)
	}
	if g.clues[0] != 2 || len(g.Player(2).Findings) != 0 {
		t.Fatal("a clue must be paid for and stay private")
	}
	g.Timeout()
	if v := g.Table(); v.Phase != PhaseCase {
		t.Fatalf("phase %s", v.Phase)
	}
}

func TestFinale(t *testing.T) {
	g := fixed(t, table6, [2]string{"Милосердие", "Традиция"})
	g.scores = make([]Score, 6)
	g.scores[0].Orator = 3 // the closest to a threshold
	g.bets = []setupBet{{0, 0, 1, true}, {1, 0, 0, false}}
	g.enter(PhaseGuess, g.everybody()...)
	must(t, g.Guess(0, map[int]string{1: "Шовинист", 2: "Хиппи", 3: "Феминистка"}))
	if err := g.Guess(1, map[int]string{1: "Шовинист"}); !errors.Is(err, ErrInvalid) {
		t.Fatal("guessed own role")
	}
	g.Timeout()
	if g.scores[0].Detective != 2 || g.scores[1].Detective != -1 {
		t.Fatalf("%+v", g.scores)
	}
	if f := g.Table().Final; f == nil || !slices.Equal(f.Winners, []int{0}) {
		t.Fatalf("%+v", f)
	}
}

func TestFinaleExplainsEveryPoint(t *testing.T) {
	eachMatch(t, 25, func(t *testing.T, n int, seed uint64) {
		played, rounds := 0, 0
		g := playRandom(t, n, seed, func(g *Game) {
			if g.Phase() == PhaseClues && len(g.stories) > rounds {
				rounds++
				for _, c := range g.table {
					if c.author != fromDeck {
						played++
					}
				}
			}
		})
		f := g.Table().Final
		for p, gains := range f.Gains {
			var sum Score
			for _, x := range gains {
				switch x.Path {
				case Orator:
					sum.Orator += x.Points
				case Ideologue:
					sum.Ideologue += x.Points
				case Detective:
					sum.Detective += x.Points
				}
			}
			if sum != f.Scores[p] {
				t.Fatalf("player %d: explained %+v, scored %+v", p, sum, f.Scores[p])
			}
		}
		told := 0
		for _, s := range f.Stories {
			told += len(s.Cards)
		}
		if len(f.Stories) != len(g.rounds) || told != played {
			t.Fatalf("%d stories, %d cards told, %d played", len(f.Stories), told, played)
		}
	})
}

func TestEverybodyGetsAnAward(t *testing.T) {
	eachMatch(t, 25, func(t *testing.T, n int, seed uint64) {
		g := playRandom(t, n, seed, func(*Game) {})
		seen := map[string]bool{}
		for p, a := range g.Table().Final.Awards {
			if a.Code == "" || seen[a.Code] || a.About != nil && *a.About == p {
				t.Fatalf("player %d: %+v", p, a)
			}
			seen[a.Code] = true
		}
	})
	g := newGame(t, 8, 1) // nobody does anything
	for g.Phase() != PhaseOver {
		g.Timeout()
	}
	if a := g.Table().Final.Awards; len(a) != 8 || a[7].Code == "" {
		t.Fatalf("%+v", a)
	}
}

func TestVerdictIsComparedWithTheCourt(t *testing.T) {
	for _, c := range set.cases {
		for _, condemn := range []bool{false, true} {
			th := c.thesis(condemn)
			if c.Court == "" {
				if th.court != nil {
					t.Fatalf("%s: there was no decision", c.Name)
				}
				continue
			}
			want := map[string]string{"acquit": c.Acquit[0], "condemn": c.Condemn[0]}[c.Court]
			if got := []string{th.Text, th.Against}[*th.court]; got != want {
				t.Fatalf("%s: got %q, want %q", c.Name, got, want)
			}
		}
	}
	g := playRandom(t, 6, 2, func(*Game) {})
	if v := g.Table(); v.Agreed > v.Compared || v.Compared > len(g.rounds) || v.Compared < len(g.rounds)-1 {
		t.Fatalf("%d of %d", v.Agreed, v.Compared)
	}
}

func TestWinnersCompareTheSecondPath(t *testing.T) {
	limit := Score{4, 4, 5}
	a, b := Score{5, 2, 7}, Score{4, 0, 7} // the real finale of test match 4
	if w := Winners([]Score{b, a}, limit); !slices.Equal(w, []int{1}) {
		t.Fatal(w)
	}
	if w := Winners([]Score{a, b, a}, limit); !slices.Equal(w, []int{0, 2}) {
		t.Fatal(w)
	}
}

func TestHistoryRepeatsTheVerdicts(t *testing.T) {
	g := playRandom(t, 4, 11, func(*Game) {})
	v := g.Table()
	if len(v.History) != v.Rounds {
		t.Fatalf("%d rounds remembered, played %d", len(v.History), v.Rounds)
	}
	for i, h := range v.History {
		if s := v.Final.Stories[i]; h.Resolved != s.Resolved || h.Debaters != s.Debaters || len(h.Raised) == 0 {
			t.Errorf("round %d: %+v is not %+v", i, h, s)
		}
	}
}

func TestOnlyJudgeHasNoVoteClue(t *testing.T) {
	for _, players := range []int{3, 4} {
		offered := false
		playRandom(t, players, 5, func(g *Game) {
			for p := range players {
				offered = offered || len(g.Player(p).Voters) > 0
				if players == 3 && g.phase.name == PhaseClues && g.phase.pending[p] {
					if err := g.UseClue(p, Clue{Voter: ptr((p + 1) % 3)}); !errors.Is(err, ErrInvalid) {
						t.Fatalf("a clue about an open vote: %v", err)
					}
				}
			}
		})
		if offered != (players > 3) {
			t.Errorf("%d players: vote clues offered: %v", players, offered)
		}
	}
}

func TestTricksDoNotRepeatForAPlayer(t *testing.T) {
	for players := MinPlayers; players <= MaxPlayers; players++ {
		for seed := range uint64(30) {
			had, last := map[int][]string{}, -1
			playRandom(t, players, seed, func(g *Game) {
				if g.round == last {
					return
				}
				last = g.round
				for s, p := range g.slot().debaters {
					if slices.Contains(had[p], g.tricks[s]) {
						t.Fatalf("%d players, seed %d, round %d: %q again", players, seed, g.round, g.tricks[s])
					}
					had[p] = append(had[p], g.tricks[s])
				}
			})
		}
	}
}

func TestThresholds(t *testing.T) {
	want := map[int]Score{3: {7, 2, 3}, 4: {7, 2, 3}, 5: {4, 3, 4}, 6: {4, 2, 6}, 7: {4, 2, 7}, 8: {4, 2, 7}}
	for players, w := range want {
		if got := Thresholds(players); got != w {
			t.Errorf("%d players: %v, want %v", players, got, w)
		}
	}
}

func TestAuthorLearnsWhetherTheFactWasUsed(t *testing.T) {
	g := fixed(t, table6, [2]string{"Милосердие", "Традиция"}, fact(Pro, 2), fact(Pro, 3), fact(Pro, 0), fact(Con, fromDeck))
	debate(t, g, [2][]int{{0, 2}, {}}, [2]bool{})
	if g.Player(2).Heard != nil {
		t.Fatal("told before the verdict")
	}
	judgesVote(t, g, 1, 1)
	if h := g.Player(2).Heard; h == nil || !*h {
		t.Fatal("used fact")
	}
	if h := g.Player(3).Heard; h == nil || *h {
		t.Fatal("unused fact")
	}
	if g.Player(0).Heard != nil || g.Player(4).Heard != nil {
		t.Fatal("told somebody else")
	}
}
