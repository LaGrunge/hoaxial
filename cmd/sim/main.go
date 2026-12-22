// Command sim plays many matches with simple bots to tune the victory thresholds.
// The bots copy rates seen in test matches and play for their role: a debater may throw
// a debate, a judge without an interest listens. They do not argue, so the result says
// which path is easier to climb, not whether the game is fun.
package main

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"runtime"
	"slices"
	"sync"

	"github.com/LaGrunge/hoaxial/internal/game"
)

var (
	matches = flag.Int("n", 20000, "matches per table size")
	bias    = flag.Float64("bias", 0.86, "how often a judge votes for the verdict their role likes")
	useful  = flag.Float64("trick", 0.95, "how often a debater uses the fallacy")
	spot    = flag.Float64("spot", 0.5, "how often a listener names the fallacy right")
	miss    = flag.Float64("miss", 0.12, "how often a listener names a wrong one")
	guess   = flag.Float64("guess", 0.13, "how often a role is guessed right")
	wrong   = flag.Float64("wrong", 0.28, "how often a role is guessed wrong")
	sink    = flag.Float64("sink", 0.75, "how often a debater throws a debate their role wants to lose")
	bet     = flag.Float64("bet", 0.25, "how often a judge bets that a debater wants to lose")
	sharp   = flag.Float64("sharp", 0.6, "how often such a bet follows a real hint")
	try     = flag.String("try", "", "thresholds to compare with, for example 4,2,3")
)

func main() {
	flag.Parse()
	for n := game.MinPlayers; n <= game.MaxPlayers; n++ {
		report(n, run(n))
	}
}

func run(players int) []game.Final {
	out := make([]game.Final, *matches)
	var wg sync.WaitGroup
	workers := max(1, runtime.NumCPU()/2)
	for w := range workers {
		wg.Go(func() {
			for i := w; i < len(out); i += workers {
				out[i] = play(players, uint64(i))
			}
		})
	}
	wg.Wait()
	return out
}

func play(players int, seed uint64) game.Final {
	rng := rand.New(rand.NewPCG(seed, 42))
	g, err := game.New(make([]string, players), seed)
	if err != nil {
		panic(err)
	}
	skill := make([]float64, players)
	for p := range skill {
		skill[p] = rng.NormFloat64() * 0.5
	}
	tricks := []string{}
	for t := range game.Tricks() {
		tricks = append(tricks, t)
	}
	slices.Sort(tricks)
	secret := [2]string{}
	var form, wish [2]float64 // how well each side talks this round and whether it wants to win
	for g.Phase() != game.PhaseOver {
		for _, p := range g.Pending() {
			v := g.Player(p)
			switch g.Phase() {
			case game.PhaseCase:
				must(g.Ready(p))
			case game.PhaseCards:
				playCard(g, rng, p, v)
			case game.PhaseSpeech:
				side := game.Side(slices.Index(v.Table.Debaters[:], p))
				own := 1 - 2*int(side) // the wish seen from this side
				wish[side] = float64(v.Wish * own)
				if v.Table.Step < 2 {
					form[side] = skill[p] + rng.NormFloat64()*0.6
					if wish[side] < 0 && rng.Float64() < *sink {
						form[side] -= 0.8 // no facts, weak arguments, but not a caricature: that burns the points
						wish[side] = -2
					}
				} else if form[side] < skill[p]-0.8 && wish[side] < 0 {
					wish[side] = -2
				}
				secret[side] = ""
				if rng.Float64() < *useful {
					secret[side] = v.Trick
				}
				var facts []int
				for _, c := range v.Table.Cards {
					if c.Kind == game.Fact && c.Side == side && wish[side] > -2 && rng.Float64() < 0.8 {
						facts = append(facts, c.ID)
					}
				}
				must(g.EndSpeech(p, facts, secret[side] != ""))
			case game.PhaseVote:
				must(g.Vote(p, ballot(rng, p, v, form, wish, secret, tricks)))
			case game.PhaseClues:
				must(g.UseClue(p, game.Clue{}))
			case game.PhaseGuess:
				must(g.Guess(p, nil))
			}
		}
	}
	f := *g.Table().Final
	// Guesses need the true roles, so they are drawn after the match.
	for p := range f.Scores {
		for range players - 1 {
			if x := rng.Float64(); x < *guess {
				f.Scores[p].Detective++
			} else if x < *guess+*wrong {
				f.Scores[p].Detective--
			}
		}
	}
	return f
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

// playCard mostly helps the side the role likes, with a loved modifier if there is one.
func playCard(g *game.Game, rng *rand.Rand, p int, v game.PlayerView) {
	side := game.Side(rng.IntN(2))
	if v.Wish > 0 {
		side = game.Pro
	} else if v.Wish < 0 {
		side = game.Con
	}
	for i, c := range v.Hand {
		if c.Kind == game.Modifier && v.Role.Attitude(c.Value) > 0 && rng.Float64() < 0.7 && g.PlayCard(p, i, side) == nil {
			return
		}
	}
	for range 10 {
		i := rng.IntN(len(v.Hand))
		s := side
		if v.Hand[i].Kind != game.Fact {
			s = game.Side(rng.IntN(2))
		}
		if g.PlayCard(p, i, s) == nil {
			return
		}
	}
	must(g.Pass(p))
}

func ballot(rng *rand.Rand, p int, v game.PlayerView, form, wish [2]float64, secret [2]string, tricks []string) game.Ballot {
	var b game.Ballot
	tokens := func(pro bool) int {
		t := 2 + rng.IntN(2)
		if !pro {
			t = 3 - t
		}
		return t
	}
	better := form[game.Pro]-form[game.Con]+rng.NormFloat64()*0.7 > 0
	pro := better
	if v.Wish != 0 && rng.Float64() < *bias {
		pro = v.Wish > 0
	}
	b.Verdict = tokens(pro)
	b.Speech = tokens(better)
	side := game.Side(rng.IntN(2))
	if rng.Float64() < *bet {
		s := side
		if wish[s] >= 0 && rng.Float64() < *sharp {
			s = s.Other()
		}
		b.Setup = &s
	}
	if i := slices.Index(v.Table.Debaters[:], p); i >= 0 {
		side = game.Side(i).Other()
	}
	switch x := rng.Float64(); {
	case x < *spot && secret[side] != "":
		b.Call = &game.Call{Side: side, Trick: secret[side]}
	case x > 1-*miss:
		t := tricks[rng.IntN(len(tricks))]
		b.Call = &game.Call{Side: side, Trick: t}
	}
	return b
}

func report(players int, finals []game.Final) {
	paths := []struct {
		name string
		of   func(game.Score) int
	}{
		{"orator", func(s game.Score) int { return s.Orator }},
		{"ideologue", func(s game.Score) int { return s.Ideologue }},
		{"detective", func(s game.Score) int { return s.Detective }},
	}
	total := float64(len(finals) * players)
	fmt.Printf("%d players, share of players reaching each score\n", players)
	for _, path := range paths {
		fmt.Printf("  %-10s", path.name)
		for limit := 2; limit <= 10; limit++ {
			k := 0
			for _, f := range finals {
				for _, s := range f.Scores {
					if path.of(s) >= limit {
						k++
					}
				}
			}
			fmt.Printf(" %2d:%3.0f%%", limit, 100*float64(k)/total)
		}
		fmt.Println()
	}
	best := game.Score{}
	low := 2.0
	var bestShare [3]float64
	for o := 2; o <= 10; o++ {
		for i := 2; i <= 10; i++ {
			for d := 2; d <= 10; d++ {
				t := game.Score{Orator: o, Ideologue: i, Detective: d}
				if s := shares(finals, t); spread(s) < low {
					best, low, bestShare = t, spread(s), s
				}
			}
		}
	}
	now := game.Thresholds(players)
	fmt.Printf("  now  %v wins by path %s\n", now, percent(shares(finals, now)))
	if t := (game.Score{}); *try != "" {
		if _, err := fmt.Sscanf(*try, "%d,%d,%d", &t.Orator, &t.Ideologue, &t.Detective); err != nil {
			panic(err)
		}
		fmt.Printf("  try  %v wins by path %s\n", t, percent(shares(finals, t)))
	}
	fmt.Printf("  best %v wins by path %s\n", best, percent(bestShare))
}

// shares tells which path carried the winners.
func shares(finals []game.Final, t game.Score) [3]float64 {
	var out [3]float64
	step := max(1, len(finals)/4000)
	total := 0.0
	for k := 0; k < len(finals); k += step {
		for _, p := range game.Winners(finals[k].Scores, t) {
			s := finals[k].Scores[p]
			m := [3]int{s.Orator - t.Orator, s.Ideologue - t.Ideologue, s.Detective - t.Detective}
			top := max(m[0], m[1], m[2])
			n := 0.0
			for _, x := range m {
				if x == top {
					n++
				}
			}
			for i, x := range m {
				if x == top {
					out[i] += 1 / n
				}
			}
			total++
		}
	}
	for i := range out {
		out[i] /= total
	}
	return out
}

func spread(s [3]float64) float64 { return max(s[0], s[1], s[2]) - min(s[0], s[1], s[2]) }

func percent(s [3]float64) string {
	return fmt.Sprintf("orator %.0f%%, ideologue %.0f%%, detective %.0f%%", 100*s[0], 100*s[1], 100*s[2])
}
