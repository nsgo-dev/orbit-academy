package sim

import "testing"

// TestRunScore checks a run's score: whole seconds survived times the points per second times the chapter's multiplier for the furthest tier, the time capped at the run's length, the tier at the chapter's tiers and the chapter at the chapters there are; later chapters pay more and the best a run can make is the last chapter's last tier.
func TestRunScore(t *testing.T) {
	d := quietData(t)
	rate := int64(d.World.TickRate)
	pps := d.Score.PointsPerSecond
	length := int64(d.Run.LengthSeconds)
	for ch := range d.Chapters {
		mul := d.Chapters[ch].ScoreMultipliers
		for _, c := range []struct {
			name  string
			ticks int64
			tier  int
			want  int
		}{
			{"nothing survived", 0, 0, 0},
			{"a part second counts nothing", rate - 1, 0, 0},
			{"two minutes at tier 0", 120 * rate, 0, int(120 * float64(pps) * mul[0])},
			{"two minutes at tier 1", 120*rate + rate/2, 1, int(120 * float64(pps) * mul[1])},
			{"time past the run's length adds nothing", (length + 90) * rate, 2, int(float64(length) * float64(pps) * mul[2])},
			{"a tier past the last counts as the last", 10 * rate, 99, int(10 * float64(pps) * mul[len(mul)-1])},
			{"a negative time scores nothing", -5 * rate, 2, 0},
		} {
			if got := d.RunScore(ch, c.ticks, c.tier); got != c.want {
				t.Errorf("chapter %d, %s: RunScore(%d, %d) = %d, want %d", ch, c.name, c.ticks, c.tier, got, c.want)
			}
		}
		for i := 1; i < len(mul); i++ {
			if mul[i] <= mul[i-1] {
				t.Errorf("chapter %d: tier %d's multiplier %v does not reward going further than tier %d's %v", ch, i, mul[i], i-1, mul[i-1])
			}
		}
		if ch > 0 && mul[0] <= d.Chapters[ch-1].ScoreMultipliers[0] {
			t.Errorf("chapter %d does not pay more than chapter %d", ch, ch-1)
		}
	}
	last := len(d.Chapters) - 1
	mul := d.Chapters[last].ScoreMultipliers
	if got, want := d.MaxRunScore(), int(float64(length)*float64(pps)*mul[len(mul)-1]); got != want {
		t.Errorf("MaxRunScore() = %d, want %d", got, want)
	}
	if d.RunScore(-1, 60*rate, 0) != d.RunScore(0, 60*rate, 0) || d.RunScore(9, 60*rate, 0) != d.RunScore(last, 60*rate, 0) {
		t.Error("a chapter outside the list does not count as the nearest one")
	}
}

// TestKnockoutsAreCountedApartFromKills checks that defeating a student counts as a knockout, not a kill, and that the fallen student records who it was.
func TestKnockoutsAreCountedApartFromKills(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 3, false)
	killer := addAt(t, w, Vec{}, false)
	killer.Name, killer.Skin = "凯恩", "cat"
	vid := addAt(t, w, Vec{X: 400}, true).ID
	w.hitPlayer(w.playerIndex(vid), 1e6, killer, WeaponStar, 0, false, Vec{}, 0)
	if killer.Knockouts != 1 || killer.Kills != 0 {
		t.Fatalf("the killer has %d knockouts and %d kills, want 1 and 0", killer.Knockouts, killer.Kills)
	}
	v := w.playerByID(vid)
	want := Killer{Kind: RefPlayer, Player: killer.ID, Name: "凯恩", Skin: "cat"}
	if v.KilledBy != want {
		t.Fatalf("the victim was killed by %+v, want %+v", v.KilledBy, want)
	}
	blob := spawnAt(t, w, "blob", Vec{X: -400})
	blob.HP = 1
	w.hitMonster(len(w.monsters)-1, 10, killer, WeaponStar, 0, false, Vec{})
	if killer.Kills != 1 || killer.Knockouts != 1 {
		t.Fatalf("after a slime the killer has %d kills and %d knockouts, want 1 and 1", killer.Kills, killer.Knockouts)
	}
}

// TestMonsterKillerIsRecorded lets a slime wear an unarmed hero down and checks that the hero records the slime's kind as what defeated them.
func TestMonsterKillerIsRecorded(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 4, false)
	h := addAt(t, w, Vec{}, false)
	h.NumWeapons = 0
	h.HP = 1
	blob := spawnAt(t, w, "blob", Vec{X: 20})
	kind := blob.Kind
	for n := 0; n < 5*d.World.TickRate && !w.Over(); n++ {
		w.Step(nil)
	}
	ps, _ := w.View().Player(h.ID)
	if ps.Alive {
		t.Fatal("the slime never felled the hero")
	}
	if want := (Killer{Kind: RefMonster, Monster: kind}); ps.KilledBy != want {
		t.Fatalf("the hero was killed by %+v, want %+v", ps.KilledBy, want)
	}
	if ps.Rank != 1 || ps.RankOf != 1 {
		t.Fatalf("the lone hero finished #%d of %d, want #1 of 1", ps.Rank, ps.RankOf)
	}
}

// TestFinalRankFollowsTheStandings checks the place a fallen hero records: behind a student who has gone further, ahead of one who joined later, out of everyone still standing and the hero.
func TestFinalRankFollowsTheStandings(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 5, false)
	h := addAt(t, w, Vec{}, false)
	hid := h.ID
	far := addAt(t, w, Vec{X: 2.1 * d.World.TierDistance}, true)
	if far.FurthestTier != 2 {
		t.Fatalf("the far student is in tier %d, want 2", far.FurthestTier)
	}
	steps(w, 5*d.World.TickRate)
	late := addAt(t, w, Vec{Y: 600}, true)
	lid := late.ID
	steps(w, 5*d.World.TickRate)
	v := w.View()
	hs, _ := v.Player(hid)
	ls, _ := v.Player(lid)
	if v.Score(hs) <= v.Score(ls) {
		t.Fatalf("the hero's score %d is not above the late student's %d", v.Score(hs), v.Score(ls))
	}
	w.hitPlayer(w.playerIndex(hid), 1e9, nil, 0, 0, false, Vec{}, 0)
	hs, _ = v.Player(hid)
	if hs.Rank != 2 || hs.RankOf != 3 {
		t.Fatalf("the hero finished #%d of %d, want #2 of 3", hs.Rank, hs.RankOf)
	}
	if hs.KilledBy != (Killer{}) {
		t.Fatalf("a fall nothing caused records %+v", hs.KilledBy)
	}
	// The score stops with the fall.
	at := v.Score(hs)
	steps(w, d.World.TickRate)
	if hs, _ = v.Player(hid); v.Score(hs) != at {
		t.Fatalf("a fallen hero's score went from %d to %d", at, v.Score(hs))
	}
}

// TestRanksBefore checks the standings' order: score, then knockouts, then kills, then who joined first.
func TestRanksBefore(t *testing.T) {
	a := PlayerState{ID: 2, Knockouts: 1, Kills: 3}
	b := PlayerState{ID: 1, Knockouts: 1, Kills: 3}
	if !RanksBefore(&a, &b, 20, 10) || RanksBefore(&b, &a, 10, 20) {
		t.Error("the higher score does not rank first")
	}
	if !RanksBefore(&b, &a, 10, 10) || RanksBefore(&a, &b, 10, 10) {
		t.Error("a full tie does not go to the one who joined first")
	}
	a.Kills = 4
	if !RanksBefore(&a, &b, 10, 10) {
		t.Error("more kills do not break a tie")
	}
	b.Knockouts = 2
	if !RanksBefore(&b, &a, 10, 10) {
		t.Error("knockouts do not come before kills")
	}
}
