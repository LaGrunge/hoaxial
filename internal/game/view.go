package game

import "slices"

// TableView is what the television and every phone may show. It must never carry a
// secret: no roles, authors, unrevealed modifiers, personal votes or running scores.
type TableView struct {
	Phase      Phase       `json:"phase"`
	Round      int         `json:"round"` // from zero
	Rounds     int         `json:"rounds"`
	Players    []string    `json:"players"`
	Thesis     Thesis      `json:"thesis"`
	Debaters   [2]int      `json:"debaters"`
	Pending    []int       `json:"pending"`
	Cards      []TableCard `json:"cards,omitempty"`
	Step       int         `json:"step"`
	Speaker    *int        `json:"speaker,omitempty"`
	Result     *Result     `json:"result,omitempty"`
	CluesSpent int         `json:"cluesSpent"` // after the previous verdict
	Final      *Final      `json:"final,omitempty"`
}

// TableCard is a card everybody can see. ID is what moves refer to.
type TableCard struct {
	ID       int `json:"id"`
	Card     `tstype:",extends"`
	Side     Side `json:"side"`
	FromDeck bool `json:"fromDeck,omitempty"`
}

// Final reveals everything.
type Final struct {
	Roles      []Role           `json:"roles"`
	Scores     []Score          `json:"scores"`
	Thresholds Score            `json:"thresholds"`
	Guesses    []map[int]string `json:"guesses"`
	Winners    []int            `json:"winners"`
}

// Table returns the public view.
func (g *Game) Table() TableView {
	v := TableView{
		Phase:      g.phase.name,
		Round:      g.round,
		Rounds:     len(g.rounds),
		Players:    slices.Clone(g.names),
		Thesis:     g.slot().thesis,
		Debaters:   g.slot().debaters,
		Pending:    g.Pending(),
		Step:       g.step,
		Result:     g.result,
		CluesSpent: g.cluesSpent,
	}
	if g.phase.name == PhaseClues {
		v.CluesSpent = 0 // counted aloud only when everybody has decided
	}
	if g.phase.name != PhaseCards {
		for i, c := range g.table {
			if c.Kind != Modifier || g.revealed[c.side] {
				v.Cards = append(v.Cards, TableCard{i, c.Card, c.side, c.author == fromDeck})
			}
		}
	}
	if g.phase.name == PhaseSpeech {
		v.Speaker = &v.Debaters[speechOrder[g.step]]
	}
	if g.phase.name == PhaseOver {
		t := Thresholds(len(g.names))
		v.Final = &Final{slices.Clone(g.roles), slices.Clone(g.scores), t, slices.Clone(g.guesses), Winners(g.scores, t)}
	}
	return v
}

// PlayerView is what one phone gets on top of the table.
type PlayerView struct {
	Table    TableView `json:"table"`
	You      int       `json:"you"`
	Role     Role      `json:"role"`
	Hand     []Card    `json:"hand"`
	Returned []Card    `json:"returned,omitempty"` // played this round, but lost the lot
	Modifier *Card     `json:"modifier,omitempty"` // hidden modifier you have to voice
	Trick    string    `json:"trick,omitempty"`
	Wish     int       `json:"wish"` // 1: your role wants "pro" to win, -1: "con", 0: does not care
	Clues    int       `json:"clues"`
	Findings []Finding `json:"findings,omitempty"`
	Mine     *int      `json:"mine,omitempty"`   // table card this player has played
	Voters   []int     `json:"voters,omitempty"` // others whose votes a clue can show
}

// Player returns the private view of a player.
func (g *Game) Player(p int) PlayerView {
	v := PlayerView{
		Table:    g.Table(),
		You:      p,
		Role:     g.roles[p],
		Hand:     slices.Clone(g.hands[p]),
		Clues:    g.clues[p],
		Findings: slices.Clone(g.findings[p]),
	}
	var known [2][]string // what this player knows each verdict to raise
	for s := range known {
		known[s] = []string{g.slot().thesis.Values[s]}
	}
	side, debater := g.sideOf(p)
	if g.phase.name != PhaseCards {
		v.Returned = slices.Clone(g.returned[p])
		if debater {
			v.Trick = g.tricks[side]
			v.Modifier = g.find(Modifier, side)
		}
		for _, s := range []Side{Pro, Con} {
			if g.revealed[s] || debater && s == side {
				known[s] = g.raisedBy(s)
			}
		}
	}
	if i := slices.IndexFunc(g.table, func(c tableCard) bool { return c.author == p }); i >= 0 && g.phase.name != PhaseCards {
		v.Mine = &i
	}
	for q := range g.names {
		if q != p && len(g.votes[q]) > 0 {
			v.Voters = append(v.Voters, q)
		}
	}
	switch d := g.attitude(p, known[Pro]) - g.attitude(p, known[Con]); {
	case d > 0:
		v.Wish = 1
	case d < 0:
		v.Wish = -1
	}
	return v
}
