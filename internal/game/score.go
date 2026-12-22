package game

import "slices"

// SpeechMark is how a judge rated the speeches. Everybody sees it.
type SpeechMark struct {
	Judge  int    `json:"judge"`
	Tokens [2]int `json:"tokens"`
}

// TrickResult tells how the secret fallacy of a debater went.
type TrickResult struct {
	Name    string `json:"name,omitempty"` // empty if it was not used
	Text    string `json:"text,omitempty"` // what the fallacy means
	Hits    int    `json:"hits"`
	Success bool   `json:"success"`
}

// Result is the public outcome of a round.
type Result struct {
	Winner  Side           `json:"winner"`
	Tie     string         `json:"tie,omitempty"` // equal tokens: "facts", "speech" or "deck" decided
	Votes   [2]int         `json:"votes"`         // verdict tokens of the judges
	Bonus   [2]int         `json:"bonus"`         // verdict tokens of the table
	Speech  [2]int         `json:"speech"`
	Marks   []SpeechMark   `json:"marks"`
	Raised  []string       `json:"raised"`
	Tricks  [2]TrickResult `json:"tricks"`
	Broken  [2]bool        `json:"broken"`
	Outcome string         `json:"outcome"`
	Court   *Side          `json:"court,omitempty"` // the side that won in real life
}

// raisedBy lists the values a side raises if it wins.
func (g *Game) raisedBy(s Side) []string {
	values := []string{g.slot().thesis.Values[s]}
	if m := g.find(Modifier, s); m != nil {
		values = append(values, m.Value)
	}
	return values
}

func (g *Game) attitude(p int, values []string) int {
	sum := 0
	for _, v := range values {
		sum += g.roles[p].Attitude(v)
	}
	return sum
}

// wantsToLose reports whether the role of a debater prefers the opponent's verdict.
func (g *Game) wantsToLose(s Side) bool {
	p := g.slot().debaters[s]
	return g.attitude(p, g.raisedBy(s.Other())) > g.attitude(p, g.raisedBy(s))
}

// pay is the only way to change a score, so the finale can explain every point.
func (g *Game) pay(p int, gain Gain) {
	if gain.Points == 0 {
		return
	}
	switch gain.Path {
	case Orator:
		g.scores[p].Orator += gain.Points
	case Ideologue:
		g.scores[p].Ideologue += gain.Points
	case Detective:
		g.scores[p].Detective += gain.Points
	}
	g.gains[p] = append(g.gains[p], gain)
}

// answer pays for a guess about another player.
func (g *Game) answer(p, round int, why string, about int, right bool) {
	points := -1
	if right {
		points = 1
	}
	g.pay(p, Gain{Round: round, Path: Detective, Why: why, Points: points, About: &about})
}

// story retells the round. Cards of the deck have no author and are left out.
func (g *Game) story(winner Side) Story {
	t := g.slot().thesis
	s := Story{Resolved: t.Text, Debaters: g.slot().debaters, winner: winner}
	if winner == Con {
		s.Resolved = t.Against
	}
	for _, c := range g.table {
		if c.author != fromDeck {
			s.Cards = append(s.Cards, PlayedCard{c.Card, c.side, c.author})
		}
	}
	return s
}

func (g *Game) finishRound() {
	r := &Result{Outcome: g.slot().thesis.outcome, Court: g.slot().thesis.court}
	judges, broken := 0, [2]int{}
	for p, b := range g.ballots {
		if _, debater := g.sideOf(p); debater {
			continue
		}
		judges++
		if b.abstain {
			continue
		}
		verdict := [2]int{b.Verdict, voteTokens - b.Verdict}
		speech := [2]int{b.Speech, voteTokens - b.Speech}
		for s := range r.Votes {
			r.Votes[s] += verdict[s]
			r.Speech[s] += speech[s]
		}
		r.Marks = append(r.Marks, SpeechMark{p, speech})
		g.votes[p] = append(g.votes[p], Vote{g.round, g.slot().thesis.Values, verdict})
		for _, s := range b.Broken {
			broken[s]++
		}
		if b.Setup != nil {
			g.bets = append(g.bets, setupBet{p, g.round, g.slot().debaters[*b.Setup], g.wantsToLose(*b.Setup)})
		}
	}
	used, deckSide := [2]int{}, Pro
	for _, c := range g.table {
		if c.used {
			used[c.side]++
		}
		if c.author == fromDeck {
			deckSide = c.side
		}
	}
	for s := range r.Bonus {
		r.Bonus[s] += min(used[s], maxFactBonus)
		if 2*broken[s] > judges {
			r.Broken[s] = true
			r.Bonus[1-s]++
		}
	}
	r.Winner, r.Tie = deckSide, "deck"
	if d := r.Votes[Pro] + r.Bonus[Pro] - r.Votes[Con] - r.Bonus[Con]; d != 0 {
		r.Winner, r.Tie = sideIf(d > 0), ""
	} else if used[Pro] != used[Con] {
		r.Winner, r.Tie = sideIf(used[Pro] > used[Con]), "facts"
	} else if r.Speech[Pro] != r.Speech[Con] {
		r.Winner, r.Tie = sideIf(r.Speech[Pro] > r.Speech[Con]), "speech"
	}
	r.Raised = g.raisedBy(r.Winner)

	for p, b := range g.ballots {
		if b.Call == nil {
			continue
		}
		s := b.Call.Side
		right := g.trickUsed[s] && g.tricks[s] == b.Call.Trick
		if right {
			r.Tricks[s].Hits++
		}
		g.answer(p, g.round, "call", g.slot().debaters[s], right)
	}
	for p := range g.names {
		s, debater := g.sideOf(p)
		if !debater {
			for _, v := range r.Raised {
				g.pay(p, Gain{Round: g.round, Path: Ideologue, Why: "judge", Points: g.roles[p].Attitude(v), Value: v})
			}
			continue
		}
		total := r.Speech[Pro] + r.Speech[Con]
		g.tallies[p].speech += r.Speech[s]
		honest := 3*r.Speech[s] >= total
		if 2*r.Speech[s] > total {
			g.pay(p, Gain{Round: g.round, Path: Orator, Why: "speech", Points: 2})
		} else if honest {
			g.pay(p, Gain{Round: g.round, Path: Orator, Why: "speech", Points: 1})
		}
		if g.trickUsed[s] {
			r.Tricks[s].Name = g.tricks[s]
			r.Tricks[s].Text = set.tricks[g.tricks[s]].Text
			if 2*r.Tricks[s].Hits < len(g.names)-1 {
				r.Tricks[s].Success = true
				g.pay(p, Gain{Round: g.round, Path: Orator, Why: "trick", Points: 1})
			}
		}
		for _, v := range r.Raised {
			if a := g.roles[p].Attitude(v); a < 0 || honest {
				g.pay(p, Gain{Round: g.round, Path: Ideologue, Why: "debate", Points: 2 * a, Value: v})
			}
		}
	}
	if r.Court != nil {
		g.compared++
		if *r.Court == r.Winner {
			g.agreed++
		}
	}
	g.result, g.cluesSpent = r, 0
	s := g.story(r.Winner)
	g.stories = append(g.stories, s)
	g.history = append(g.history, Past{s.Resolved, s.Debaters, r.Winner, r.Raised})
	g.enter(PhaseClues, g.everybody()...)
}

func sideIf(pro bool) Side {
	if pro {
		return Pro
	}
	return Con
}

// finish pays for bets and guesses.
func (g *Game) finish() {
	for _, b := range g.bets {
		g.answer(b.player, b.round, "setup", b.about, b.right)
	}
	for p, guesses := range g.guesses {
		for q := range g.names {
			if name, ok := guesses[q]; ok {
				g.answer(p, g.round, "guess", q, g.roles[q].Name == name)
			}
		}
	}
	g.enter(PhaseOver)
}

// margins returns how far each path is above its threshold, best path first.
func margins(s, threshold Score) []int {
	m := []int{s.Orator - threshold.Orator, s.Ideologue - threshold.Ideologue, s.Detective - threshold.Detective}
	slices.SortFunc(m, func(a, b int) int { return b - a })
	return m
}

// Winners compares the best path of every player, then the second best.
func Winners(scores []Score, threshold Score) []int {
	var best []int
	var out []int
	for p, s := range scores {
		m := margins(s, threshold)[:2]
		switch c := slices.Compare(m, best); {
		case best == nil || c > 0:
			best, out = m, []int{p}
		case c == 0:
			out = append(out, p)
		}
	}
	return out
}
