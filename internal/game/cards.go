package game

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/LaGrunge/hoaxial/balance"
)

// Kind is the kind of a playable card.
type Kind string

const (
	Fact         Kind = "fact"
	Complication Kind = "complication"
	Modifier     Kind = "modifier"
)

// Card is a playable card. Value is set for modifiers only.
type Card struct {
	Kind  Kind   `json:"kind"`
	Name  string `json:"name"`
	Text  string `json:"text"`
	Value string `json:"value,omitempty"`
}

// Role loves two values and hates their opposites.
type Role struct {
	Name  string    `json:"name"`
	Loves [2]string `json:"loves"`
	Hates [2]string `json:"hates"`
}

// Attitude is +1 for a loved value, -1 for a hated one and 0 otherwise.
func (r Role) Attitude(value string) int {
	switch {
	case slices.Contains(r.Loves[:], value):
		return 1
	case slices.Contains(r.Hates[:], value):
		return -1
	}
	return 0
}

// Thesis is a case turned one way: either for or against its hero.
type Thesis struct {
	Case    string    `json:"case"`
	Story   string    `json:"story"`
	Hero    string    `json:"hero"`
	Text    string    `json:"text"`
	Against string    `json:"against"` // what is resolved if the thesis fails
	Values  [2]string `json:"values"`  // indexed by Side
	Details string    `json:"details"` // the whole story, read before the debate
	Hooks   [2]string `json:"hooks"`   // a circumstance that helps each side, indexed by Side
	Art     string    `json:"art"`     // the name of the illustration
	outcome string
	court   *Side // the side that won in real life, nil if neither
	acquits bool  // the hero gains from the thesis
}

type caseCard struct {
	Name    string    `json:"name"`
	Hero    string    `json:"hero"`
	Acquit  [2]string `json:"acquit"`
	Condemn [2]string `json:"condemn"`
	Story   string    `json:"story"`
	Details string    `json:"details"`
	Hooks   [2]string `json:"hooks"` // for the hero, against the hero
	Art     string    `json:"art"`
	Outcome string    `json:"outcome"`
	Court   string    `json:"court"` // acquit, condemn or empty
}

func (c caseCard) thesis(condemn bool) Thesis {
	pro, con, hooks := c.Acquit, c.Condemn, c.Hooks
	if condemn {
		pro, con = con, pro
		hooks[Pro], hooks[Con] = hooks[Con], hooks[Pro]
	}
	t := Thesis{
		Case: c.Name, Story: c.Story, Hero: c.Hero, Text: pro[0], Against: con[0], Values: [2]string{pro[1], con[1]},
		Details: c.Details, Hooks: hooks, Art: c.Art, outcome: c.Outcome, acquits: !condemn,
	}
	if c.Court != "" {
		court := sideIf((c.Court == "condemn") == condemn)
		t.court = &court
	}
	return t
}

type cardSet struct {
	roles      []Role
	cases      []caseCard
	cards      map[Kind][]Card
	tricks     map[string]Trick
	trickNames []string
	opposite   map[string]string
}

var set = mustLoad(balance.Cards)

// Roles lists every role in the box.
func Roles() []Role { return slices.Clone(set.roles) }

// Known keeps the names of real cases, without repeats.
func Known(names []string) []string {
	var out []string
	for _, c := range names {
		if !slices.Contains(out, c) && slices.ContainsFunc(set.cases, func(k caseCard) bool { return k.Name == c }) {
			out = append(out, c)
		}
	}
	return out
}

// Trick explains a fallacy.
type Trick struct {
	Text    string `json:"text"`
	Example string `json:"example"`
}

// Tricks maps every fallacy to its explanation.
func Tricks() map[string]Trick { return maps.Clone(set.tricks) }

func mustLoad(data []byte) cardSet {
	var raw struct {
		Opposites     [][2]string          `json:"opposites"`
		Roles         map[string][2]string `json:"roles"`
		Cases         []caseCard           `json:"cases"`
		Facts         map[string][]string  `json:"facts"`
		Modifiers     [][3]string          `json:"modifiers"`
		Complications map[string][]string  `json:"complications"`
		Tricks        map[string]Trick     `json:"tricks"`
		Names         map[string]string    `json:"names"` // by the text of a card
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		panic(fmt.Errorf("card set: %w", err))
	}
	opposite := map[string]string{}
	for _, p := range raw.Opposites {
		opposite[p[0]], opposite[p[1]] = p[1], p[0]
	}
	s := cardSet{cases: raw.Cases, tricks: raw.Tricks, cards: map[Kind][]Card{}, opposite: opposite}
	// Map order is random: sort, so that a seed always deals the same game.
	for _, name := range slices.Sorted(maps.Keys(raw.Roles)) {
		l := raw.Roles[name]
		s.roles = append(s.roles, Role{name, l, [2]string{opposite[l[0]], opposite[l[1]]}})
	}
	for _, k := range slices.Sorted(maps.Keys(raw.Facts)) {
		for _, t := range raw.Facts[k] {
			s.cards[Fact] = append(s.cards[Fact], Card{Kind: Fact, Name: raw.Names[t], Text: t})
		}
	}
	for _, k := range slices.Sorted(maps.Keys(raw.Complications)) {
		for _, t := range raw.Complications[k] {
			s.cards[Complication] = append(s.cards[Complication], Card{Kind: Complication, Name: raw.Names[t], Text: t})
		}
	}
	for _, m := range raw.Modifiers {
		s.cards[Modifier] = append(s.cards[Modifier], Card{Modifier, raw.Names[m[0]], m[0], m[1]})
	}
	s.trickNames = slices.Sorted(maps.Keys(raw.Tricks))
	return s
}
