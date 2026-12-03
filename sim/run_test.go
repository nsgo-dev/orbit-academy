package sim

import "testing"

// shortRun returns data whose run ends after seconds, with the spawns of the default data.
func shortRun(t testing.TB, d *Data, seconds float64) *Data {
	t.Helper()
	d.Run.LengthSeconds = seconds
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	return d
}

// finalBoss returns the final boss in the world, or nil.
func finalBoss(w *World) *monster {
	for i := range w.monsters {
		if m := &w.monsters[i]; m.alive && m.Kind == w.FinalBoss() {
			return m
		}
	}
	return nil
}

// TestSpawnsStopAndTheFinalBossComes checks that when the run's length has passed every spawn stops, the timeline's included and a boss still on its way called off, and the final boss appears once, for the human, outside its camera, as a boss with its banner event.
func TestSpawnsStopAndTheFinalBossComes(t *testing.T) {
	d := DefaultData()
	d.Chapters[0].Timeline = []TimedEvent{
		{At: 20, Kind: EventBoss, Monster: "bigblob"},
		{At: 24, Kind: EventHorde, Monster: "jelly", Count: 6},
		{At: 26, Kind: EventElite, Monster: "shroom", Count: 1},
		// Warned at 29 s, due after the run's end: it must never come.
		{At: 32, Kind: EventBoss, Monster: "phantom"},
	}
	d = shortRun(t, d, 30)
	w := newWorld(t, d, 3, true)
	h := w.AddPlayer(HumanSpec("me"))
	w.playerByID(h).MaxHP, w.playerByID(h).HP = 1e9, 1e9
	before, after, finals, warned := 0, 0, 0, 0
	for n := 0; n < 50*d.World.TickRate; n++ {
		w.Step(nil)
		for _, e := range w.Events() {
			if e.Kind == EventWarning {
				warned++
			}
			if e.Kind != EventSpawn || e.Target.Kind != RefMonster {
				continue
			}
			if e.Monster == d.FinalBoss(0) {
				finals++
				if !e.Boss || w.Tick() != w.RunTicks() {
					t.Fatalf("the final boss spawned at tick %d as boss %v, want at %d as a boss", w.Tick(), e.Boss, w.RunTicks())
				}
				m := monsterByID(w, MonsterID(e.Target.ID))
				if m.Owner != h {
					t.Fatalf("the final boss belongs to %d, want the human %d", m.Owner, h)
				}
				hp := w.playerByID(h)
				if dist := m.Pos.Dist(hp.Pos); dist < d.World.CameraHeight/2 {
					t.Fatalf("the final boss appeared %.0f units from the human, inside its camera", dist)
				}
				continue
			}
			if w.Tick() < w.RunTicks() {
				before++
			} else {
				after++
			}
		}
	}
	if before == 0 || after != 0 || finals != 1 {
		t.Fatalf("%d spawns before the run's end, %d after it and %d final bosses, want some, none and one", before, after, finals)
	}
	if warned != 2 || w.View().WarningCount() != 0 {
		t.Fatalf("%d boss warnings and %d still on their way after the run's end, want 2 and none", warned, w.View().WarningCount())
	}
}

// TestFinalBossHuntsAndStays checks that the final boss goes for the human from any distance and never despawns, that only the danger tier scales it, not match time, and that it ends no run while it lives.
func TestFinalBossHuntsAndStays(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 1, false)
	p := addAt(t, w, Vec{}, false)
	p.NumWeapons = 0
	p.HP, p.MaxHP = 1e9, 1e9
	far := Vec{d.Combat.DespawnDistance + 600, 0}
	if !w.spawnMonster(d.FinalBoss(0), far, rankBoss, p.ID) {
		t.Fatal("monsters full")
	}
	w.rebuildMonsterHash()
	early := finalBoss(w).MaxHP
	steps(w, 3*d.World.TickRate)
	m := finalBoss(w)
	if m == nil {
		t.Fatal("the final boss despawned far from every player")
	}
	if m.Target != p.ID || m.Pos.X >= far.X {
		t.Fatalf("the final boss at %v targets %d, want it coming for the human %d", m.Pos, m.Target, p.ID)
	}
	w.tick += 10 * int64(w.t.ticksPerMinute)
	if !w.spawnMonster(d.FinalBoss(0), Vec{X: -far.X}, rankBoss, p.ID) {
		t.Fatal("monsters full")
	}
	if late := w.monsters[len(w.monsters)-1].MaxHP; late != early {
		t.Fatalf("a final boss spawned ten minutes later has %v HP, want the same %v", late, early)
	}
	if w.Won() || w.Over() {
		t.Fatal("the run ended while the final boss lives")
	}
}

// TestFinalBossFallWinsTheRun checks that the final boss's fall wins the run: one EventVictory, Won without Over, every other monster dispelled with a kill no one is credited for, and nothing hurts the human afterwards.
func TestFinalBossFallWinsTheRun(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 1, false)
	p := addAt(t, w, Vec{}, false, WeaponState{Kind: WeaponStar, Level: MaxLevel})
	if !w.spawnMonster(d.FinalBoss(0), Vec{X: 60}, rankBoss, p.ID) {
		t.Fatal("monsters full")
	}
	boss := w.monsters[len(w.monsters)-1].ID
	others := []MonsterID{spawnAt(t, w, "blob", Vec{X: -300}).ID, spawnAt(t, w, "shroom", Vec{Y: 300}).ID}
	monsterByID(w, boss).HP = 1
	victories, dispelled := 0, 0
	for n := 0; n < 5*d.World.TickRate && !w.Won(); n++ {
		w.Step(nil)
	}
	if !w.Won() || w.Over() {
		t.Fatalf("won %v, over %v after the final boss was struck down", w.Won(), w.Over())
	}
	for _, e := range w.Events() {
		switch {
		case e.Kind == EventVictory:
			victories++
			if e.Target != PlayerRef(p.ID) || e.Source != p.ID || e.Monster != d.FinalBoss(0) {
				t.Fatalf("victory event %+v", e)
			}
		case e.Kind == EventKill && e.Source == 0:
			dispelled++
		}
	}
	if victories != 1 || dispelled != len(others) {
		t.Fatalf("%d victories and %d dispelled monsters, want 1 and %d", victories, dispelled, len(others))
	}
	if kills := w.playerByID(p.ID).Kills; kills != 1 {
		t.Fatalf("the human has %d kills, want only the final boss credited", kills)
	}
	if hp := w.playerByID(p.ID); hp.Rank != 1 || hp.RankOf != 1 || hp.KilledBy != (Killer{}) {
		t.Fatalf("the winner finished #%d of %d, killed by %+v; want #1 of 1 and no killer", hp.Rank, hp.RankOf, hp.KilledBy)
	}
	steps(w, 1)
	if len(w.monsters) != 0 {
		t.Fatalf("%d monsters left after the victory", len(w.monsters))
	}
	// Nothing hurts a hero who has won, not even another student's weapons.
	p = w.playerByID(p.ID)
	hp := p.HP
	addAt(t, w, p.Pos.Add(Vec{X: 30}), true, WeaponState{Kind: WeaponLolly, Level: MaxLevel})
	steps(w, 2*d.World.TickRate)
	if p = w.playerByID(p.ID); p.HP != hp || !p.Alive {
		t.Fatalf("the hero went from %v to %v HP after winning", hp, p.HP)
	}
	if !w.Won() {
		t.Fatal("a won run stopped being won")
	}
}

// TestFinalBossFallAfterTheHeroDoesNotWin checks that a run whose hero has fallen stays lost when the final boss falls afterwards.
func TestFinalBossFallAfterTheHeroDoesNotWin(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 1, false)
	p := addAt(t, w, Vec{}, false)
	if !w.spawnMonster(d.FinalBoss(0), Vec{X: 500}, rankBoss, p.ID) {
		t.Fatal("monsters full")
	}
	w.rebuildMonsterHash()
	w.killPlayer(w.playerIndex(p.ID), nil, 0)
	w.killMonster(len(w.monsters)-1, nil)
	if w.Won() || !w.Over() {
		t.Fatalf("won %v, over %v: a fallen hero's run must stay lost", w.Won(), w.Over())
	}
}
