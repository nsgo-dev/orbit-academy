package sim

// Score returns a player's score so far (Data.RunScore of the world's chapter, its survival time and furthest tier): the in-run standings rank by it, and the human's final one is the run's score.
func (w *World) Score(p *PlayerState) int {
	return w.data.RunScore(w.chapter, p.SurvivalTicks(w.tick), p.FurthestTier)
}

// Score returns a player's score so far, as World.Score does.
func (v View) Score(p PlayerState) int { return v.w.Score(&p) }

// RanksBefore reports whether a player a with score sa ranks above a player b with score sb in the standings: the higher score first, then more knockouts, then more monsters defeated, then the one who joined first.
func RanksBefore(a, b *PlayerState, sa, sb int) bool {
	if sa != sb {
		return sa > sb
	}
	if a.Knockouts != b.Knockouts {
		return a.Knockouts > b.Knockouts
	}
	if a.Kills != b.Kills {
		return a.Kills > b.Kills
	}
	return a.ID < b.ID
}

// standing returns player i's place in the standings (1 for the top) and how many players they hold: every player still standing, and player i.
func (w *World) standing(i int) (rank, of int) {
	p := &w.players[i].PlayerState
	sp := w.Score(p)
	rank, of = 1, 1
	for j := range w.players {
		q := &w.players[j].PlayerState
		if j == i || !q.Alive {
			continue
		}
		of++
		if RanksBefore(q, p, w.Score(q), sp) {
			rank++
		}
	}
	return rank, of
}

// recordRank fixes player i's final place in the standings as its run ends.
func (w *World) recordRank(i int) {
	p := &w.players[i]
	p.Rank, p.RankOf = w.standing(i)
}

// monsterKind returns the kind of the living monster id, or false when there is none.
func (w *World) monsterKind(id MonsterID) (MonsterKind, bool) {
	for i := range w.monsters {
		if m := &w.monsters[i]; m.ID == id && m.alive {
			return m.Kind, true
		}
	}
	return 0, false
}
