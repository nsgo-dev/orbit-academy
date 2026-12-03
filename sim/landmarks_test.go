package sim

import (
	"testing"
)

// landmarkData returns quietData with the default landmarks, so a test meets them without any other spawn.
func landmarkData(t testing.TB) *Data {
	t.Helper()
	d := quietData(t)
	d.Landmarks.ClearRadius = DefaultData().Landmarks.ClearRadius
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	return d
}

// findLandmark returns a landmark of kind near the origin of w, the nearest first.
func findLandmark(t testing.TB, w *World, kind LandmarkKind) LandmarkState {
	t.Helper()
	l, ok := w.nearestLandmark(Vec{}, 8000, kind, 0, MaxTiers)
	if !ok {
		t.Fatalf("no landmark of kind %d near the origin", kind)
	}
	return l
}

// invulnerable makes p unable to fall, so a test can stand it in a wave.
func invulnerable(p *player) { p.HP, p.MaxHP = 1e9, 1e9 }

// TestLandmarksAreDeterministic checks that chunk generation places the landmarks from the seed alone: the same seed gives the same landmarks whether their chunks are loaded or not and every time they load, another seed others; each cell holds one at most, none stands near the origin, both kinds come up and every tier has some.
func TestLandmarksAreDeterministic(t *testing.T) {
	d := DefaultData()
	a, b, c := newWorld(t, d, 7, false), newWorld(t, d, 7, false), newWorld(t, d, 8, false)
	la := a.View().LandmarksNear(Vec{}, 9000, nil)
	lb := b.View().LandmarksNear(Vec{}, 9000, nil)
	lc := c.View().LandmarksNear(Vec{}, 9000, nil)
	if len(la) == 0 || len(la) != len(lb) {
		t.Fatalf("%d and %d landmarks for the same seed", len(la), len(lb))
	}
	same := 0
	var kinds [3]int
	var tiers [3]int
	cells := map[ChunkKey]bool{}
	for i := range la {
		if la[i] != lb[i] {
			t.Fatalf("landmark %d differs for the same seed: %+v and %+v", i, la[i], lb[i])
		}
		l := la[i]
		if l.Pos.Len() < d.Landmarks.ClearRadius {
			t.Fatalf("landmark %+v stands within %v of the origin", l, d.Landmarks.ClearRadius)
		}
		if a.ChunkAt(l.Pos) != l.Key || l.Tier != a.TierAt(l.Pos) || l.Phase != LandmarkIdle {
			t.Fatalf("landmark %+v: its chunk, tier or phase is wrong", l)
		}
		if cell := a.cellOf(l.Key); cells[cell] {
			t.Fatalf("cell %v holds two landmarks", cell)
		} else {
			cells[cell] = true
		}
		kinds[l.Kind]++
		tiers[l.Tier]++
		for _, o := range lc {
			if o.Pos == l.Pos {
				same++
			}
		}
	}
	if kinds[LandmarkAltar] == 0 || kinds[LandmarkVault] == 0 {
		t.Fatalf("landmark kinds %v, want altars and vaults", kinds)
	}
	for i, n := range tiers {
		if n == 0 {
			t.Fatalf("tier %d has no landmark: %v", i, tiers)
		}
	}
	if same > len(la)/4 {
		t.Fatalf("%d of %d landmarks stand in the same place for another seed", same, len(la))
	}
	// Loading a landmark's chunk, unloading it and loading it again gives the same landmark.
	l := la[0]
	a.ensureChunk(l.Key)
	if a.View().LandmarkCount() != 1 || a.View().LandmarkAt(0) != l {
		t.Fatalf("loading its chunk gave %d landmarks, want %+v", a.View().LandmarkCount(), l)
	}
	a.unloadChunk(int(a.chunkIndex[l.Key]))
	if a.View().LandmarkCount() != 0 {
		t.Fatal("unloading its chunk kept the landmark")
	}
	a.ensureChunk(l.Key)
	if got, ok := a.LandmarkOf(l.Key); !ok || got != l {
		t.Fatalf("the landmark came back as %+v, want %+v", got, l)
	}
}

// TestAltarHoldGivesAnOffer checks the star altar: a player stepping into its circle holds it, a wave comes at them, and holding it to the end lights it for good, with an offer and a starlight for the holder.
func TestAltarHoldGivesAnOffer(t *testing.T) {
	d := landmarkData(t)
	w := newWorld(t, d, 3, false)
	l := findLandmark(t, w, LandmarkAltar)
	p := addAt(t, w, l.Pos, false)
	invulnerable(p)
	w.Step(nil)
	st, _ := w.LandmarkOf(l.Key)
	if st.Phase != LandmarkActive || st.Holder != p.ID {
		t.Fatalf("a player in the circle: altar %+v, want it held by %d", st, p.ID)
	}
	w.Step(nil)
	if n := len(w.monsters); n != d.Landmarks.Altar.WaveCount {
		t.Fatalf("%d monsters came with the altar's first wave, want %d", n, d.Landmarks.Altar.WaveCount)
	}
	for _, m := range w.monsters {
		if m.Owner != p.ID || m.Pos.Dist(l.Pos) < d.Landmarks.Altar.WaveRadius-1 {
			t.Fatalf("a wave monster %+v does not come for the holder from the ring", m.MonsterState)
		}
	}
	lit := 0
	for n := 0; n < w.altarTicks(0)+5 && lit == 0; n++ {
		w.playerByID(p.ID).Pos = l.Pos
		w.Step(nil)
		lit = countEvents(w, EventLandmark, func(e Event) bool { return e.Phase == LandmarkDone && e.Source == p.ID })
	}
	if lit != 1 {
		t.Fatal("the altar was never lit")
	}
	p = w.playerByID(p.ID)
	if p.NumOffers != 1 || p.Starlight != 1 {
		t.Fatalf("the holder has %d offers and %d starlight after lighting the altar, want 1 and 1", p.NumOffers, p.Starlight)
	}
	if st, _ = w.LandmarkOf(l.Key); st.Phase != LandmarkDone {
		t.Fatalf("a lit altar is %+v", st)
	}
	// A lit altar stays lit: standing in it again gives nothing, and so does coming back after its chunk was gone.
	w.unloadLandmark(l.Key)
	w.loadLandmark(l.Key)
	steps(w, w.altarTicks(0)+5)
	if st, _ = w.LandmarkOf(l.Key); st.Phase != LandmarkDone || w.playerByID(p.ID).NumOffers != 1 {
		t.Fatalf("the lit altar is %+v and the player holds %d offers", st, w.playerByID(p.ID).NumOffers)
	}
}

// TestAltarIsContested checks that another player in the circle stops the hold while they stay, and that a holder who stays out longer than the grace lets the altar go.
func TestAltarIsContested(t *testing.T) {
	d := landmarkData(t)
	d.Landmarks.Altar.WaveCount = 0
	w := newWorld(t, d, 3, false)
	l := findLandmark(t, w, LandmarkAltar)
	p := addAt(t, w, l.Pos, false)
	steps(w, 30)
	st, _ := w.LandmarkOf(l.Key)
	held := st.Held
	if held == 0 || st.Holder != p.ID {
		t.Fatalf("altar %+v, want it held by %d", st, p.ID)
	}
	rival := addAt(t, w, l.Pos.Add(Vec{X: 20}), true)
	steps(w, 60)
	if st, _ = w.LandmarkOf(l.Key); !st.Contested || st.Held != held || st.Holder != p.ID {
		t.Fatalf("with a rival in the circle the altar is %+v, want it contested at %d steps held", st, held)
	}
	w.RemovePlayer(rival.ID)
	steps(w, 30)
	if st, _ = w.LandmarkOf(l.Key); st.Contested || st.Held <= held {
		t.Fatalf("with the rival gone the altar is %+v, want the hold going on", st)
	}
	// The holder steps out: within the grace the hold waits; past it the altar goes back to waiting.
	w.playerByID(p.ID).Pos = l.Pos.Add(Vec{X: 3 * d.Landmarks.Altar.Radius})
	steps(w, 10)
	if st, _ = w.LandmarkOf(l.Key); st.Phase != LandmarkActive {
		t.Fatalf("a holder just out of the circle lost the altar: %+v", st)
	}
	steps(w, int(d.Landmarks.Altar.GraceSeconds*float64(d.World.TickRate)))
	if st, _ = w.LandmarkOf(l.Key); st.Phase != LandmarkIdle || st.Holder != 0 || st.Held != 0 {
		t.Fatalf("a holder out of the circle past the grace kept the altar: %+v", st)
	}
}

// TestVaultOpensWhenItsGuardFalls checks the sealed vault: a player coming near wakes its guard, an elite with the vault's health scale; the guard leaving lets the vault sleep again; its fall opens the vault for good, dropping its loot there.
func TestVaultOpensWhenItsGuardFalls(t *testing.T) {
	d := landmarkData(t)
	d.Landmarks.Vault.HPScale = 2
	w := newWorld(t, d, 3, false)
	l := findLandmark(t, w, LandmarkVault)
	p := addAt(t, w, l.Pos.Add(Vec{X: d.Landmarks.Vault.WakeRadius - 20}), false)
	invulnerable(p)
	w.Step(nil)
	st, _ := w.LandmarkOf(l.Key)
	g := monsterByID(w, st.Guard)
	if st.Phase != LandmarkActive || g == nil {
		t.Fatalf("a player near the vault: %+v, want its guard awake", st)
	}
	k, _ := d.MonsterKindByID(d.Landmarks.Vault.Guard)
	md := d.Monster(k)
	want := md.HP * d.Chapters[0].Tiers[l.Tier].HPScale * d.Events.Elite.HPScale * d.Landmarks.Vault.HPScale
	if !g.Elite || g.Kind != k || g.Owner != p.ID || !near(g.MaxHP, want, want*0.01) {
		t.Fatalf("the guard %+v, want an elite %s with %.0f HP going for the player", g.MonsterState, md.ID, want)
	}
	// A guard that leaves the world lets the vault sleep; the next visit wakes another.
	first := g.ID
	g.alive = false
	steps(w, 2)
	if st, _ = w.LandmarkOf(l.Key); st.Phase != LandmarkActive || st.Guard == first {
		t.Fatalf("after its guard left and the player still near, the vault is %+v, want a new guard", st)
	}
	pickups := len(w.pickups)
	gi := -1
	for i := range w.monsters {
		if w.monsters[i].ID == st.Guard {
			gi = i
		}
	}
	w.hitMonster(gi, 1e9, p, WeaponStar, 0, false, p.Pos)
	if st, _ = w.LandmarkOf(l.Key); st.Phase != LandmarkDone {
		t.Fatalf("the guard fell and the vault is %+v", st)
	}
	if n := countEvents(w, EventLandmark, func(e Event) bool { return e.Phase == LandmarkDone && e.Source == p.ID && e.Landmark == LandmarkVault }); n != 1 {
		t.Fatalf("%d vault-opened events", n)
	}
	candy := 0
	for _, pk := range w.pickups[pickups:] {
		if pk.Kind == PickupCandy && pk.Pos.Dist(l.Pos) < 40 {
			candy++
		}
	}
	if candy == 0 {
		t.Fatal("the opened vault dropped no rune shards at the vault")
	}
	w.unloadLandmark(l.Key)
	w.loadLandmark(l.Key)
	steps(w, 5)
	if st, _ = w.LandmarkOf(l.Key); st.Phase != LandmarkDone {
		t.Fatalf("an opened vault came back as %+v", st)
	}
}

// TestObjectivesWalkARun walks a run through every objective in order, as the HUD's arrow points: each is given at its time, points somewhere that completes it, completes in order with its reward at the hero's feet, and the last leaves the arrow on the landmarks not done yet.
func TestObjectivesWalkARun(t *testing.T) {
	d := landmarkData(t)
	w := newWorld(t, d, 5, false)
	h := addAt(t, w, Vec{}, false, WeaponState{Kind: WeaponStar, Level: MaxLevel})
	invulnerable(h)
	id := h.ID
	hero := func() *player { return w.playerByID(id) }
	done := 0
	for guard := 0; done < len(d.Chapters[0].Objectives) && guard < 200; guard++ {
		o := w.Objective()
		if o.Index != done || o.Count != len(d.Chapters[0].Objectives) {
			t.Fatalf("objective %d of %d shows, want %d of %d", o.Index, o.Count, done, len(d.Chapters[0].Objectives))
		}
		if o.Waiting {
			if w.Seconds() >= o.At {
				t.Fatalf("objective %d waits at %.1f s, past its time %.0f s", done, w.Seconds(), o.At)
			}
			// Wait for a reach at the origin, so it is walked to rather than completed where the last objective left the hero.
			if o.Kind == ObjectiveReach {
				hero().Pos = Vec{}
			}
			steps(w, int((o.At-w.Seconds())*float64(d.World.TickRate))+1)
			continue
		}
		if !o.HasTarget {
			t.Fatalf("objective %d (%s) has no target", done, o.Kind)
		}
		pickups := len(w.pickups)
		hero().Pos = o.Target
		completed := 0
		for n := 0; n < w.altarTicks(0)+120 && completed == 0; n++ {
			// Strike down any elite that woke for the hero, such as a vault's guard.
			for i := range w.monsters {
				if m := &w.monsters[i]; m.alive && m.Elite {
					w.hitMonster(i, 1e9, hero(), WeaponStar, 0, false, hero().Pos)
				}
			}
			hero().Pos = o.Target
			w.Step(nil)
			completed = countEvents(w, EventObjective, func(e Event) bool { return e.Source == id })
			if completed > 0 {
				for _, e := range w.Events() {
					if e.Kind == EventObjective && e.Level != done {
						t.Fatalf("objective %d completed while %d showed", e.Level, done)
					}
				}
			}
		}
		if completed != 1 {
			t.Fatalf("objective %d (%s, tier %d) at %v never completed", done, o.Kind, o.Tier, o.Target)
		}
		if len(w.pickups) <= pickups {
			t.Fatalf("objective %d dropped no reward", done)
		}
		done++
	}
	o := w.Objective()
	if !o.Done() || o.Index != len(d.Chapters[0].Objectives) {
		t.Fatalf("after every objective: %+v", o)
	}
	if o.HasTarget {
		if l, ok := w.LandmarkOf(w.ChunkAt(o.Target)); !ok || l.Phase == LandmarkDone {
			t.Fatalf("once every objective is done the arrow points at %v, want a landmark not done yet", o.Target)
		}
	}
}

// TestObjectiveCountsOnlyTheHumansDeeds checks that an altar a bot lights, or an altar lit before its objective is given, does not complete the human's objective.
func TestObjectiveCountsOnlyTheHumansDeeds(t *testing.T) {
	d := landmarkData(t)
	d.Landmarks.Altar.WaveCount = 0
	d.Chapters[0].Objectives = []ObjectiveData{{At: 0, Kind: ObjectiveAltar, Reward: "o_reward"}}
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	w := newWorld(t, d, 3, false)
	h := addAt(t, w, Vec{}, false)
	l := findLandmark(t, w, LandmarkAltar)
	addAt(t, w, l.Pos, true)
	steps(w, w.altarTicks(0)+5)
	if st, _ := w.LandmarkOf(l.Key); st.Phase != LandmarkDone {
		t.Fatalf("the bot did not light the altar: %+v", st)
	}
	if o := w.Objective(); o.Index != 0 {
		t.Fatalf("a bot's altar completed the human's objective: %+v", o)
	}
	if o := w.Objective(); o.HasTarget && o.Target == l.Pos {
		t.Fatal("the arrow still points at the lit altar")
	}
	_ = h
}

// TestStarlightCutsTheFinalBoss checks that the final boss takes more damage from a player with starlight, and that it is as strong in any danger tier.
func TestStarlightCutsTheFinalBoss(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 1, false)
	p := addAt(t, w, Vec{}, false)
	far := Vec{X: 4.5 * d.World.TierDistance}
	for _, at := range []Vec{{X: 100}, far} {
		if !w.spawnMonster(d.FinalBoss(0), at, rankBoss, p.ID) {
			t.Fatal("monsters full")
		}
	}
	near0, farOut := &w.monsters[0], &w.monsters[1]
	if farOut.Tier != d.Chapters[0].MaxTier() || farOut.MaxHP != near0.MaxHP || farOut.Damage != near0.Damage || farOut.Speed != near0.Speed {
		t.Fatalf("the final boss in tier %d has %v HP, %v damage and %v speed; in tier 0 %v, %v and %v", farOut.Tier, farOut.MaxHP, farOut.Damage, farOut.Speed, near0.MaxHP, near0.Damage, near0.Speed)
	}
	hp := near0.HP
	w.hitMonster(0, 10, p, WeaponStar, 0, false, p.Pos)
	plain := hp - w.monsters[0].HP
	p.Starlight = 3
	hp = w.monsters[0].HP
	w.hitMonster(0, 10, p, WeaponStar, 0, false, p.Pos)
	lit := hp - w.monsters[0].HP
	if !near(plain, 10, eps) || !near(lit, 10*d.StarlightScale(3), 1e-6) || lit <= plain {
		t.Fatalf("a hit of 10 took %v without starlight and %v with 3, want 10 and %v", plain, lit, 10*d.StarlightScale(3))
	}
	if d.StarlightScale(100) != d.StarlightScale(d.Landmarks.Altar.Starlight.Max) {
		t.Fatal("starlight past its most still adds")
	}
}
