package game

import (
	"math/rand/v2"
	"slices"
)

// slot is one planned round.
type slot struct {
	debaters [2]int // indexed by Side
	thesis   Thesis
}

// seatOrder lists debating pairs so that nobody debates twice in a row where possible.
var seatOrder = map[int][]int{3: {0, 1, 2}, 4: {0, 2, 1, 3}, 5: {0, 2, 4, 1, 3}, 6: {0, 2, 4, 1, 3, 5}}

// circles is how many times everybody goes around the table.
func circles(players int) int {
	if players <= 4 {
		return 2
	}
	return 1
}

// deal picks roles and rounds. In every circle each player argues once for and once
// against, and exactly one of the two wins suits the role.
func deal(rng *rand.Rand, players int) ([]Role, []slot) {
	for {
		roles := pickRoles(rng, players)
		if roles == nil {
			continue
		}
		used := map[string]bool{}
		var rounds []slot
		for c := range circles(players) {
			circle := dealCircle(rng, roles, c%2 == 1, used)
			if circle == nil {
				break
			}
			rounds = append(rounds, circle...)
		}
		if len(rounds) == players*circles(players) {
			return roles, rounds
		}
	}
}

// pickRoles returns distinct roles; six players get every value loved exactly twice.
func pickRoles(rng *rand.Rand, players int) []Role {
	var roles []Role
	for _, i := range rng.Perm(len(set.roles))[:players] {
		roles = append(roles, set.roles[i])
	}
	if players < 6 {
		return roles
	}
	loved := map[string]int{}
	for _, r := range roles {
		loved[r.Loves[0]]++
		loved[r.Loves[1]]++
	}
	for _, n := range loved {
		if n != 2 {
			return nil
		}
	}
	return roles
}

func dealCircle(rng *rand.Rand, roles []Role, reversed bool, used map[string]bool) []slot {
	n := len(roles)
	var deck []Thesis
	if n == 6 {
		deck = ring(rng.IntN(2) == 1)
	} else {
		for _, c := range set.cases {
			if !used[c.Name] {
				deck = append(deck, c.thesis(false), c.thesis(true))
			}
		}
	}
	rng.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })

	circle := make([]slot, n)
	taken := map[string]bool{}
	gain := make([]int, n) // interest of each player in the debate already placed
	var place func(k int) bool
	place = func(k int) bool {
		if k == n {
			return true
		}
		seat := seatOrder[n][k]
		pair := [2]int{seat, (seat + 1) % n}
		if reversed {
			pair[0], pair[1] = pair[1], pair[0]
		}
		for _, t := range deck {
			if taken[t.Case] {
				continue
			}
			pro := roles[pair[Pro]].Attitude(t.Values[Pro]) - roles[pair[Pro]].Attitude(t.Values[Con])
			con := roles[pair[Con]].Attitude(t.Values[Con]) - roles[pair[Con]].Attitude(t.Values[Pro])
			if pro == 0 || con == 0 || gain[pair[Pro]]*pro > 0 || gain[pair[Con]]*con > 0 {
				continue
			}
			old := [2]int{gain[pair[Pro]], gain[pair[Con]]}
			gain[pair[Pro]], gain[pair[Con]] = pro, con
			taken[t.Case] = true
			circle[k] = slot{pair, t}
			if place(k + 1) {
				return true
			}
			taken[t.Case] = false
			gain[pair[Pro]], gain[pair[Con]] = old[Pro], old[Con]
		}
		return false
	}
	if !place(0) {
		return nil
	}
	for c := range taken {
		if taken[c] {
			used[c] = true
		}
	}
	return circle
}

// ring turns the six core cases so that each value stands once for and once against.
func ring(flip bool) []Thesis {
	var core []caseCard
	for _, c := range set.cases {
		if c.Core {
			core = append(core, c)
		}
	}
	out := []Thesis{core[0].thesis(flip)}
	for len(out) < len(core) {
		next := out[len(out)-1].Values[Con]
		i := slices.IndexFunc(core, func(c caseCard) bool {
			return !slices.ContainsFunc(out, func(t Thesis) bool { return t.Case == c.Name }) &&
				(c.Acquit[1] == next || c.Condemn[1] == next)
		})
		out = append(out, core[i].thesis(core[i].Condemn[1] == next))
	}
	return out
}

// deck never holds a card that is also in a hand or on the table.
type deck struct{ pile, discard []Card }

func (d *deck) draw(rng *rand.Rand) Card {
	if len(d.pile) == 0 {
		d.pile, d.discard = d.discard, nil
		rng.Shuffle(len(d.pile), func(i, j int) { d.pile[i], d.pile[j] = d.pile[j], d.pile[i] })
	}
	c := d.pile[len(d.pile)-1]
	d.pile = d.pile[:len(d.pile)-1]
	return c
}
