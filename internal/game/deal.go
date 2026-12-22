package game

import (
	"maps"
	"math/rand/v2"
	"slices"
)

// slot is one planned round.
type slot struct {
	debaters [2]int // indexed by Side
	thesis   Thesis
}

// seatOrder lists debating pairs so that nobody debates twice in a row where possible.
var seatOrder = map[int][]int{3: {0, 1, 2}, 4: {0, 2, 1, 3}, 5: {0, 2, 4, 1, 3}, 6: {0, 2, 4, 1, 3, 5},
	7: {0, 2, 4, 6, 1, 3, 5}, 8: {0, 2, 4, 6, 1, 3, 5, 7}}

// circles is how many times everybody goes around the table.
func circles(players int) int {
	if players <= 4 {
		return 2
	}
	return 1
}

// deal picks roles and rounds. In every circle each player argues once for and once
// against, and exactly one of the two wins suits the role. Cases in seen, oldest
// first, come back only when fresh ones do not make a match.
func deal(rng *rand.Rand, players int, seen []string) ([]Role, []slot) {
	for try := 1; ; {
		roles := pickRoles(rng, players)
		if roles == nil {
			continue
		}
		if try%500 == 0 {
			seen = seen[(len(seen)+2)/3:]
		}
		try++
		used := map[string]bool{}
		for _, c := range seen {
			used[c] = true
		}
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

// pickRoles returns distinct roles. From six players on, values are loved as evenly as
// possible: exactly twice at six, two or three times at seven and eight.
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
	for value := range set.opposite {
		if n := loved[value]; n < 2 || n > 3 {
			return nil
		}
	}
	return roles
}

func dealCircle(rng *rand.Rand, roles []Role, reversed bool, used map[string]bool) []slot {
	n := len(roles)
	var deck []Thesis
	if n >= 6 {
		deck = ring(rng, n, used)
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

// ring picks a case for each of the six or more players. In the first six each value
// stands once for and once against, the rest repeat no value among themselves. The hero
// gains from the thesis in half of the cases. It returns nil when the draw fails.
func ring(rng *rand.Rand, players int, used map[string]bool) []Thesis {
	values := slices.Sorted(maps.Keys(set.opposite))
	rng.Shuffle(len(values), func(i, j int) { values[i], values[j] = values[j], values[i] })
	var pairs [][2]string
	for i, pro := range values {
		pairs = append(pairs, [2]string{pro, values[(i+1)%len(values)]})
	}
	rest := rng.Perm(len(values))
	for i := range players - len(values) {
		pairs = append(pairs, [2]string{values[rest[2*i]], values[rest[2*i+1]]})
	}
	var out []Thesis
	taken := map[string]bool{}
	acquits := 0
	for _, pair := range pairs {
		var fit []Thesis
		for _, c := range set.cases {
			for _, condemn := range []bool{false, true} {
				if t := c.thesis(condemn); !used[c.Name] && !taken[c.Name] && t.Values == pair {
					fit = append(fit, t)
				}
			}
		}
		if len(fit) == 0 {
			return nil
		}
		t := fit[rng.IntN(len(fit))]
		taken[t.Case] = true
		if t.acquits {
			acquits++
		}
		out = append(out, t)
	}
	if acquits != len(out)/2 && acquits != (len(out)+1)/2 {
		return nil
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
