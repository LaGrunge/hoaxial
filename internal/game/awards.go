package game

// Award is a joke title of the finale. Everybody gets one, each title goes to one player.
type Award struct {
	Code  string `json:"code"`
	Count int    `json:"count,omitempty"` // how many times it was earned
	About *int   `json:"about,omitempty"` // the other player in the story
}

// tally counts what the score does not remember.
type tally struct {
	passes int // rounds without a card
	speech int // speech tokens
}

// awards looks at the whole match, so call it only when everything may be revealed.
// Titles are tried from the rarest to the most common. The player who earned one most
// often takes it, if still without a title.
func (g *Game) awards() []Award {
	n := len(g.names)
	out := make([]Award, n)
	give := func(code string, least int, count func(p int) (int, *int)) {
		best, top, about := -1, least-1, (*int)(nil)
		for p := range n {
			if c, a := count(p); out[p].Code == "" && c > top {
				best, top, about = p, c, a
			}
		}
		if best >= 0 {
			out[best] = Award{code, top, about}
		}
	}
	gains := func(ok func(Gain) bool) func(int) (int, *int) {
		return func(p int) (int, *int) {
			c := 0
			for _, x := range g.gains[p] {
				if ok(x) {
					c++
				}
			}
			return c, nil
		}
	}
	// debates counts the debates of a player that were won or lost, for the good or harm of the role.
	debates := func(won bool, sign int) func(int) (int, *int) {
		return func(p int) (int, *int) {
			c := 0
			for i, s := range g.stories {
				if side := sideIf(s.Debaters[Pro] == p); s.Debaters[side] != p || (side == s.winner) != won {
					continue
				}
				sum := 0
				for _, x := range g.gains[p] {
					if x.Round == i && x.Why == "debate" {
						sum += x.Points
					}
				}
				if sum*sign > 0 {
					c++
				}
			}
			return c, nil
		}
	}
	// thrown counts the cards a player threw at each player.
	thrown := func(p int) []int {
		to := make([]int, n)
		for _, s := range g.stories {
			for _, c := range s.Cards {
				if c.Author == p {
					to[s.Debaters[c.Side]]++
				}
			}
		}
		return to
	}
	ballots := func(ok func(Vote) bool) func(int) (int, *int) {
		return func(p int) (int, *int) {
			c := 0
			for _, v := range g.votes[p] {
				if ok(v) {
					c++
				}
			}
			return c, nil
		}
	}
	// guessed counts right and wrong guesses about the role of a player.
	guessed := func(p int) (right, wrong int) {
		for _, m := range g.guesses {
			if name, ok := m[p]; ok && name == g.roles[p].Name {
				right++
			} else if ok {
				wrong++
			}
		}
		return right, wrong
	}

	give("ownEnemy", 1, debates(true, -1))
	give("sweetDefeat", 1, debates(false, 1))
	give("postman", 3, func(p int) (int, *int) {
		best, who := 0, 0
		for q, c := range thrown(p) {
			if q != p && c > best {
				best, who = c, q
			}
		}
		return best, &who
	})
	give("ownLawyer", 2, func(p int) (int, *int) { return thrown(p)[p], nil })
	give("mask", 2, func(p int) (int, *int) {
		right, wrong := guessed(p)
		if right > 0 {
			return 0, nil
		}
		return wrong, nil
	})
	give("openBook", 2, func(p int) (int, *int) {
		right, wrong := guessed(p)
		if wrong > 0 {
			return 0, nil
		}
		return right, nil
	})
	give("nose", 2, gains(func(x Gain) bool { return x.Why == "call" && x.Points > 0 }))
	give("fox", 2, gains(func(x Gain) bool { return x.Why == "trick" }))
	give("rebel", 2, ballots(func(v Vote) bool {
		w := g.stories[v.Round].winner
		return v.Tokens[w] < v.Tokens[w.Other()]
	}))
	give("cat", 2, func(p int) (int, *int) { return g.tallies[p].passes, nil })
	give("falseAlarm", 2, gains(func(x Gain) bool { return x.Why == "call" && x.Points < 0 }))
	give("tongue", 1, func(p int) (int, *int) { return g.tallies[p].speech, nil })
	give("absolute", 2, ballots(func(v Vote) bool { return v.Tokens[Pro]%voteTokens == 0 }))
	give("diplomat", 2, ballots(func(v Vote) bool { return v.Tokens[Pro]%voteTokens != 0 }))
	give("snoop", 1, func(p int) (int, *int) { return len(g.findings[p]), nil })
	give("saver", 1, func(p int) (int, *int) { return g.clues[p], nil })
	for _, code := range []string{"soul", "neighbour", "witness", "bench", "plaster", "balcony", "bulb", "doormat"} {
		give(code, 0, func(int) (int, *int) { return 0, nil })
	}
	return out
}
