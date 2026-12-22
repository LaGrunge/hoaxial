package game

import "slices"

// TableView is what the television and every phone may show. It must never carry a
// secret: no roles, authors, unrevealed modifiers, personal votes or running scores.
type TableView struct {
	Phase     Phase       `json:"phase"`
	Round     int         `json:"round"` // from zero
	Rounds    int         `json:"rounds"`
	Players   []string    `json:"players"`
	Thesis    Thesis      `json:"thesis"`
	Debaters  [2]int      `json:"debaters"`
	Pending   []int       `json:"pending"`
	Cards     []TableCard `json:"cards,omitempty"`
	Step      int         `json:"step"`
	Speaker   *int        `json:"speaker,omitempty"`
	Result    *Result     `json:"result,omitempty"`
	Goals     Score       `json:"goals"`     // what each path takes, the same for everybody
	CluesLeft bool        `json:"cluesLeft"` // somebody could spend a clue after this verdict
	History   []Past      `json:"history"`   // verdicts so far, everybody has seen them
	Agreed    int         `json:"agreed"`    // verdicts that match the real ones
	Compared  int         `json:"compared"`  // out of so many
	Final     *Final      `json:"final,omitempty"`
}

// Past is a finished round as the table remembers it.
type Past struct {
	Resolved string   `json:"resolved"`
	Debaters [2]int   `json:"debaters"`
	Winner   Side     `json:"winner"`
	Raised   []string `json:"raised"`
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
	Gains      [][]Gain         `json:"gains"` // by player
	Stories    []Story          `json:"stories"`
	Awards     []Award          `json:"awards"` // by player
}

// Table returns the public view.
func (g *Game) Table() TableView {
	v := TableView{
		Phase:     g.phase.name,
		Round:     g.round,
		Rounds:    len(g.rounds),
		Players:   slices.Clone(g.names),
		Thesis:    g.slot().thesis,
		Debaters:  g.slot().debaters,
		Pending:   g.Pending(),
		Step:      g.step,
		Result:    g.result,
		Goals:     Thresholds(len(g.names)),
		CluesLeft: g.phase.name == PhaseClues && g.cluesSpent+sum(g.clues) > 0,
		History:   slices.Clone(g.history),
		Agreed:    g.agreed,
		Compared:  g.compared,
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
		v.Final = &Final{
			Roles:      slices.Clone(g.roles),
			Scores:     slices.Clone(g.scores),
			Thresholds: t,
			Guesses:    slices.Clone(g.guesses),
			Winners:    Winners(g.scores, t),
			Gains:      slices.Clone(g.gains),
			Stories:    slices.Clone(g.stories),
			Awards:     g.awards(),
		}
	}
	return v
}

func sum(list []int) int {
	n := 0
	for _, x := range list {
		n += x
	}
	return n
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
	Mine     *int      `json:"mine,omitempty"`    // table card this player has played
	Counted  []int     `json:"counted,omitempty"` // own facts already used in this debate
	Tricked  bool      `json:"tricked,omitempty"` // the fallacy has already been used
	Called   *bool     `json:"called,omitempty"`  // after the verdict: was the named fallacy right
	Voters   []int     `json:"voters,omitempty"`  // others whose votes a clue can show
	Heard    *bool     `json:"heard,omitempty"`   // after the verdict: did the debater use the fact you gave them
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
			v.Tricked = g.trickUsed[side]
			for i, c := range g.table {
				if c.used && c.side == side {
					v.Counted = append(v.Counted, i)
				}
			}
		}
		for _, s := range []Side{Pro, Con} {
			if g.revealed[s] || debater && s == side {
				known[s] = g.raisedBy(s)
			}
		}
	}
	if i := slices.IndexFunc(g.table, func(c tableCard) bool { return c.author == p }); i >= 0 && g.phase.name != PhaseCards {
		v.Mine = &i
		if c := g.table[i]; g.phase.name == PhaseClues && c.Kind == Fact && g.slot().debaters[c.side] != p {
			v.Heard = &c.used
		}
	}
	if b := g.ballots[p]; g.phase.name == PhaseClues && b != nil && b.Call != nil {
		right := g.trickUsed[b.Call.Side] && g.tricks[b.Call.Side] == b.Call.Trick
		v.Called = &right
	}
	for q := range g.names {
		if q != p && !g.openVotes() && len(g.votes[q]) > 0 {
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
